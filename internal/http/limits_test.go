package http

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/autobrr/embrr/pkg/secret"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testClient is the address httptest.NewRequest gives every request.
const testClient = "192.0.2.1"

func TestByteBudget(t *testing.T) {
	b := newByteBudget(100)

	assert.True(t, b.reserve(60))
	assert.True(t, b.fits(40))
	assert.False(t, b.fits(41))
	assert.Equal(t, int64(60), b.used, "asking reserves nothing")

	assert.True(t, b.reserve(40), "up to the budget")
	assert.False(t, b.reserve(1), "one byte over")

	b.release(40)
	assert.False(t, b.reserve(41))
	assert.True(t, b.reserve(40))
}

func TestReservation(t *testing.T) {
	b := newByteBudget(100)
	r := b.reservation()

	assert.True(t, r.grow(30))
	assert.True(t, r.grow(60))
	assert.False(t, r.grow(11), "past the budget")
	assert.Equal(t, int64(90), b.used, "a refused step reserves nothing")

	r.shrinkTo(50)
	assert.Equal(t, int64(50), b.used)

	r.shrinkTo(70)
	assert.Equal(t, int64(50), b.used, "shrinking never grows")

	r.release()
	r.release()
	assert.Zero(t, b.used, "released once")
}

func TestTransferLimiter(t *testing.T) {
	l := newTransferLimiter(2)

	assert.True(t, l.acquire("a"))
	assert.True(t, l.acquire("a"))
	assert.False(t, l.acquire("a"), "a third at once")
	assert.True(t, l.acquire("b"), "another client")

	l.release("a")
	assert.True(t, l.acquire("a"))

	l.release("a")
	l.release("a")
	l.release("b")
	assert.Empty(t, l.active, "a client without transfers leaves no entry")

	var off *transferLimiter = newTransferLimiter(0)
	for range 10 {
		assert.True(t, off.acquire("a"), "0 turns it off")
	}
}

// storeTestSecret uploads a secret and returns its path and token.
func storeTestSecret(t *testing.T, ts *testServer, text string) (string, string, []byte) {
	t.Helper()

	key := secret.NewKey()
	token := key.AccessToken().String()
	blob := newBlob(t, key, text)

	w := ts.do(t, http.MethodPost, "api/v1/secrets", token, bytes.NewReader(blob))
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

	return "api/v1/secrets/" + decodeJSON[storeResponse](t, w).ID, token, blob
}

func TestSecretHandler_Budget(t *testing.T) {
	ts := newTestServer(t, testConfig(t, "/"), nil, nil)
	path, token, blob := storeTestSecret(t, ts, "hello")

	// Everything but the size of this secret less one byte is taken.
	require.True(t, ts.secrets.budget.reserve(ts.secrets.budget.max-int64(len(blob))+1))

	w := ts.do(t, http.MethodGet, path, token, nil)
	assertAPIError(t, w, http.StatusServiceUnavailable)
	assert.Equal(t, "10", w.Header().Get("Retry-After"))

	w = ts.do(t, http.MethodHead, path, token, nil)
	assert.Equal(t, http.StatusOK, w.Code, "a refused download leaves the secret in place")

	key := secret.NewKey()
	w = ts.do(t, http.MethodPost, "api/v1/secrets", key.AccessToken().String(), bytes.NewReader(newBlob(t, key, "hello")))
	assertAPIError(t, w, http.StatusServiceUnavailable)
	assert.Equal(t, "10", w.Header().Get("Retry-After"))

	ts.secrets.budget.release(1)

	w = ts.do(t, http.MethodGet, path, token, nil)
	require.Equal(t, http.StatusOK, w.Code, "a later request gets the secret")
	assert.Equal(t, blob, w.Body.Bytes())
}

// An upload that does not fit when it arrives is refused before the server reads its body.
func TestSecretHandler_UploadRefusedBeforeReading(t *testing.T) {
	cfg := testConfig(t, "/")
	cfg.Limits.MaxInFlight = 100
	ts := newTestServer(t, cfg, nil, nil)

	key := secret.NewKey()
	body := &countingBody{ReadCloser: http.NoBody}

	r := httptest.NewRequest(http.MethodPost, "/api/v1/secrets", body)
	r.ContentLength = 101
	r.Header.Set(headerToken, key.AccessToken().String())

	w := httptest.NewRecorder()
	ts.handler.ServeHTTP(w, r)

	assertAPIError(t, w, http.StatusServiceUnavailable)
	assert.Zero(t, body.n, "the body is not read")

	// Without a Content-Length an upload may be as large as the limit, and that has to fit.
	r = httptest.NewRequest(http.MethodPost, "/api/v1/secrets", strings.NewReader("short"))
	r.ContentLength = -1
	r.Header.Set(headerToken, key.AccessToken().String())

	w = httptest.NewRecorder()
	ts.handler.ServeHTTP(w, r)

	assertAPIError(t, w, http.StatusServiceUnavailable)
}

func TestSecretHandler_Transfers(t *testing.T) {
	cfg := testConfig(t, "/")
	cfg.Limits.Client.MaxTransfers = 2
	ts := newTestServer(t, cfg, nil, nil)

	path, token, blob := storeTestSecret(t, ts, "hello")

	require.True(t, ts.secrets.transfers.acquire(testClient))
	require.True(t, ts.secrets.transfers.acquire(testClient))

	w := ts.do(t, http.MethodGet, path, token, nil)
	assertAPIError(t, w, http.StatusTooManyRequests)
	assert.Equal(t, "5", w.Header().Get("Retry-After"))

	key := secret.NewKey()
	w = ts.do(t, http.MethodPost, "api/v1/secrets", key.AccessToken().String(), bytes.NewReader(newBlob(t, key, "x")))
	assertAPIError(t, w, http.StatusTooManyRequests)

	w = ts.do(t, http.MethodHead, path, token, nil)
	assert.Equal(t, http.StatusOK, w.Code, "a HEAD is not a transfer, and the secret is still there")

	ts.secrets.transfers.release(testClient)

	w = ts.do(t, http.MethodGet, path, token, nil)
	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, blob, w.Body.Bytes())
}

// A wrong token gets the answer a missing secret gets, whatever the limits are doing. A request that
// tells the two apart needs the right token.
func TestSecretHandler_WrongTokenUnderLimits(t *testing.T) {
	cfg := testConfig(t, "/")
	cfg.Limits.Client.MaxTransfers = 1
	ts := newTestServer(t, cfg, nil, nil)

	path, token, _ := storeTestSecret(t, ts, "hello")
	wrong := secret.NewKey().AccessToken().String()
	missing := "api/v1/secrets/AAAAAAAAAAAA"

	answer := func(method, path, token string) (int, string) {
		w := ts.do(t, method, path, token, nil)
		return w.Code, w.Body.String()
	}

	tests := []struct {
		name  string
		setup func() func()
		want  int
	}{
		{name: "no limit reached", setup: func() func() { return func() {} }, want: http.StatusNotFound},
		{
			name: "budget used up",
			setup: func() func() {
				ts.secrets.budget.reserve(ts.secrets.budget.max)
				return func() { ts.secrets.budget.release(ts.secrets.budget.max) }
			},
			want: http.StatusNotFound,
		},
		{
			name: "transfers used up",
			setup: func() func() {
				ts.secrets.transfers.acquire(testClient)
				return func() { ts.secrets.transfers.release(testClient) }
			},
			want: http.StatusTooManyRequests,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			undo := tt.setup()
			defer undo()

			for _, method := range []string{http.MethodGet, http.MethodHead} {
				wrongCode, wrongBody := answer(method, path, wrong)
				missingCode, missingBody := answer(method, missing, token)

				if method == http.MethodHead {
					assert.Equal(t, http.StatusNotFound, wrongCode, "HEAD is not limited by transfers or budget")
				} else {
					assert.Equal(t, tt.want, wrongCode, method)
				}

				assert.Equal(t, missingCode, wrongCode, "%s: a wrong token and a missing id answer the same", method)
				assert.Equal(t, missingBody, wrongBody, method)
			}
		})
	}

	code, _ := answer(http.MethodGet, path, token)
	assert.Equal(t, http.StatusOK, code, "the wrong tokens left the secret in place")
}

func TestSecretHandler_ReleasesOnEveryPath(t *testing.T) {
	ts := newTestServer(t, testConfig(t, "/"), nil, nil)
	path, token, _ := storeTestSecret(t, ts, "hello")

	key := secret.NewKey()
	good := key.AccessToken().String()

	ts.do(t, http.MethodPost, "api/v1/secrets", good, bytes.NewReader([]byte("not a blob")))
	ts.do(t, http.MethodPost, "api/v1/secrets", good, bytes.NewReader(make([]byte, testMaxSecretSize+1)))
	ts.do(t, http.MethodPost, "api/v1/secrets", good, http.NoBody)
	ts.do(t, http.MethodPost, "api/v1/secrets?ttl=1", good, bytes.NewReader(newBlob(t, key, "x")))
	ts.do(t, http.MethodGet, path, secret.NewKey().AccessToken().String(), nil)
	ts.do(t, http.MethodGet, "api/v1/secrets/AAAAAAAAAAAA", token, nil)
	ts.do(t, http.MethodGet, path, token, nil)
	ts.do(t, http.MethodGet, path, token, nil)

	assert.Zero(t, ts.secrets.budget.used, "every reservation is released")
	assert.Empty(t, ts.secrets.transfers.active, "every transfer is released")
}
