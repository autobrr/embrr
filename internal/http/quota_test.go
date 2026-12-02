package http

import (
	"bytes"
	"fmt"
	"hash/maphash"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/autobrr/embrr/pkg/secret"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testQuota is room for five secrets of the least cost.
const testQuota = 5 * quotaMinCost

func TestStoredQuota_Boundary(t *testing.T) {
	clock := newFakeClock()
	q := newStoredQuota(testQuota, testQuota, clock.now)

	claim, err := q.reserve("a", testQuota)
	require.NoError(t, err, "one secret of the whole quota")

	_, err = q.reserve("a", 0)
	assert.ErrorIs(t, err, errOverQuota, "even an empty one is over, each secret counts at least quotaMinCost")

	other, err := q.reserve("b", testQuota)
	require.NoError(t, err, "another client has its own quota")
	q.release(other)

	// The upload sent less than it reserved: only what it stored counts.
	q.store(claim, "AAAAAAAAAAAA", 10_000, clock.now().Add(time.Hour))
	q.release(claim)
	assert.EqualValues(t, 10_000, q.owners[ownerOf(q, "a")])

	_, err = q.reserve("a", testQuota-10_000)
	require.NoError(t, err, "up to the quota")
	assert.EqualValues(t, testQuota, q.owners[ownerOf(q, "a")])

	_, err = q.reserve("a", 1)
	assert.ErrorIs(t, err, errOverQuota, "over it")

	assert.Len(t, q.owners, 1, "a released claim leaves nothing")
}

func TestStoredQuota_TinySecrets(t *testing.T) {
	q := newStoredQuota(testQuota, testQuota, time.Now)

	for i := range 5 {
		claim, err := q.reserve("a", 30)
		require.NoError(t, err)
		q.store(claim, fmt.Sprintf("AAAAAAAAAAA%d", i), 30, time.Now().Add(time.Hour))
	}

	_, err := q.reserve("a", 30)
	assert.ErrorIs(t, err, errOverQuota, "a tiny secret counts quotaMinCost")

	// A server whose largest secret is smaller counts that instead, so a quota of a few secrets of
	// the largest size holds as many.
	q = newStoredQuota(4*1024, 1024, time.Now)

	for i := range 4 {
		claim, err := q.reserve("a", 30)
		require.NoErrorf(t, err, "secret %d", i+1)
		q.store(claim, fmt.Sprintf("AAAAAAAAAAA%d", i), 30, time.Now().Add(time.Hour))
	}

	_, err = q.reserve("a", 30)
	assert.ErrorIs(t, err, errOverQuota)
}

func TestStoredQuota_TakenAndExpired(t *testing.T) {
	clock := newFakeClock()
	q := newStoredQuota(testQuota, testQuota, clock.now)

	for i, ttl := range []time.Duration{time.Hour, 2 * time.Hour} {
		claim, err := q.reserve("a", 5000)
		require.NoError(t, err)
		q.store(claim, fmt.Sprintf("AAAAAAAAAAA%d", i), 5000, clock.now().Add(ttl))
		q.release(claim)
	}

	owner := ownerOf(q, "a")
	assert.EqualValues(t, 10_000, q.owners[owner])

	q.taken("AAAAAAAAAAA0")
	assert.EqualValues(t, 5000, q.owners[owner], "a taken secret stops counting")

	q.taken("AAAAAAAAAAA0")
	assert.EqualValues(t, 5000, q.owners[owner], "taken twice counts once")

	sweep := func() {
		claim, err := q.reserve("b", 0)
		require.NoError(t, err)
		q.release(claim)
	}

	clock.advance(2*time.Hour - time.Second)
	sweep()
	assert.EqualValues(t, 5000, q.owners[owner], "not expired yet")

	// Expired secrets go at the next sweep, within quotaSweepInterval.
	clock.advance(quotaSweepInterval)
	sweep()

	assert.Empty(t, q.owners, "an expired secret stops counting")
	assert.Empty(t, q.secrets)
}

func TestStoredQuota_Bounded(t *testing.T) {
	clock := newFakeClock()
	q := newStoredQuota(1<<20, 1<<20, clock.now)
	q.maxSecrets = 3

	for i := range 3 {
		claim, err := q.reserve(fmt.Sprintf("client%d", i), 10)
		require.NoError(t, err)
		q.store(claim, fmt.Sprintf("AAAAAAAAAAA%d", i), 10, clock.now().Add(time.Minute))
	}

	_, err := q.reserve("client9", 10)
	assert.ErrorIs(t, err, errQuotaFull, "at the cap nobody stores more")

	q.taken("AAAAAAAAAAA0")
	_, err = q.reserve("client9", 10)
	require.NoError(t, err, "a taken secret frees a place")

	clock.advance(time.Minute)
	_, err = q.reserve("client8", 10)
	require.NoError(t, err)
	assert.Empty(t, q.secrets, "expired secrets are swept")
}

func TestStoredQuota_KeepsNoAddress(t *testing.T) {
	q := newStoredQuota(testQuota, testQuota, time.Now)

	claim, err := q.reserve("2001:db8::/64", 10)
	require.NoError(t, err)
	q.store(claim, "AAAAAAAAAAAA", 10, time.Now().Add(time.Hour))

	assert.NotContains(t, fmt.Sprintf("%#v", q.owners), "2001")
	assert.NotContains(t, fmt.Sprintf("%#v", q.secrets), "2001")
}

func TestStoredQuota_Off(t *testing.T) {
	var q *storedQuota = newStoredQuota(0, 1024, time.Now)

	claim, err := q.reserve("a", 1<<40)
	require.NoError(t, err)
	q.store(claim, "AAAAAAAAAAAA", 1<<40, time.Now())
	q.release(claim)
	q.taken("AAAAAAAAAAAA")
}

func ownerOf(q *storedQuota, key string) uint64 {
	return maphash.String(q.seed, key)
}

func TestSecretHandler_Quota(t *testing.T) {
	cfg := testConfig(t, "/")
	cfg.Limits.Client.MaxStored = 3 * testMaxSecretSize
	ts := newTestServer(t, cfg, nil, nil)

	// upload sends a blob of size bytes from remoteAddr and returns the answer and the token.
	upload := func(remoteAddr string, size int) (*httptest.ResponseRecorder, string) {
		key := secret.NewKey()
		blob := newBlob(t, key, strings.Repeat("x", size-secret.MinBlobSize))
		require.Len(t, blob, size)

		r := httptest.NewRequest(http.MethodPost, "/api/v1/secrets", bytes.NewReader(blob))
		r.RemoteAddr = remoteAddr
		r.Header.Set(headerToken, key.AccessToken().String())

		w := httptest.NewRecorder()
		ts.handler.ServeHTTP(w, r)

		return w, key.AccessToken().String()
	}

	var firstID, firstToken string

	// testMaxSecretSize is below quotaMinCost, so each secret counts that much, however small.
	for i := range 3 {
		w, token := upload("192.0.2.1:1", secret.MinBlobSize+1)
		require.Equal(t, http.StatusCreated, w.Code, "upload %d: %s", i+1, w.Body.String())

		if i == 0 {
			firstID, firstToken = decodeJSON[storeResponse](t, w).ID, token
		}
	}

	w, _ := upload("192.0.2.1:1", secret.MinBlobSize+1)
	assertAPIError(t, w, http.StatusTooManyRequests)
	assert.Contains(t, decodeJSON[errorResponse](t, w).Error, "3.0 KiB", "the answer says what the limit is")
	assert.Empty(t, w.Header().Get("Retry-After"), "nobody knows when a secret is viewed")

	w, _ = upload("192.0.2.2:1", testMaxSecretSize)
	assert.Equal(t, http.StatusCreated, w.Code, "another address has its own quota")

	// Viewing a secret frees its share, whoever views it.
	r := httptest.NewRequest(http.MethodGet, "/api/v1/secrets/"+firstID, nil)
	r.RemoteAddr = "198.51.100.1:1"
	r.Header.Set(headerToken, firstToken)

	view := httptest.NewRecorder()
	ts.handler.ServeHTTP(view, r)
	require.Equal(t, http.StatusOK, view.Code)

	w, _ = upload("192.0.2.1:1", testMaxSecretSize)
	assert.Equal(t, http.StatusCreated, w.Code, w.Body.String())

	cfg.Limits.Client.MaxStored = 0
	ts = newTestServer(t, cfg, nil, nil)

	for range 5 {
		w, _ := upload("192.0.2.1:1", testMaxSecretSize)
		require.Equal(t, http.StatusCreated, w.Code, "0 turns it off")
	}
}
