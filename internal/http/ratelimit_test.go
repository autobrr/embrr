package http

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeClock only moves when advance is called.
type fakeClock struct {
	m sync.Mutex
	t time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{t: time.Date(2026, 1, 2, 15, 4, 5, 0, time.UTC)}
}

func (c *fakeClock) now() time.Time {
	c.m.Lock()
	defer c.m.Unlock()

	return c.t
}

func (c *fakeClock) advance(d time.Duration) {
	c.m.Lock()
	defer c.m.Unlock()

	c.t = c.t.Add(d)
}

func TestRateLimiter_Boundary(t *testing.T) {
	clock := newFakeClock()
	l := newRateLimiter(120, clock.now)

	for i := range 120 {
		require.Zerof(t, l.take("192.0.2.1"), "request %d of the burst", i+1)
	}

	assert.Equal(t, 500*time.Millisecond, l.take("192.0.2.1"), "the 121st waits for the next token, at 2 a second")
	assert.Zero(t, l.take("192.0.2.2"), "another client has its own bucket")

	clock.advance(499 * time.Millisecond)
	assert.Positive(t, l.take("192.0.2.1"), "not quite a token yet")

	clock.advance(time.Millisecond)
	assert.Zero(t, l.take("192.0.2.1"), "a token after half a second")
	assert.Positive(t, l.take("192.0.2.1"))

	clock.advance(time.Hour)
	for range 120 {
		require.Zero(t, l.take("192.0.2.1"), "a bucket refills to its burst and no further")
	}
	assert.Positive(t, l.take("192.0.2.1"))
}

func TestRateLimiter_Bounded(t *testing.T) {
	clock := newFakeClock()
	l := newRateLimiter(60, clock.now)
	l.maxClients = 4

	for i := range 4 {
		require.Zero(t, l.take("192.0.2."+strconv.Itoa(i)))
	}

	// Past the cap, new clients share one bucket and the map does not grow.
	for i := range 60 {
		require.Zerof(t, l.take("198.51.100."+strconv.Itoa(i)), "request %d into the shared bucket", i+1)
	}

	assert.Positive(t, l.take("203.0.113.1"), "the shared bucket is empty for every new client")
	assert.Len(t, l.buckets, 4)
	assert.Zero(t, l.take("192.0.2.0"), "a known client keeps its own bucket")

	// A bucket that has refilled is dropped, and a new client gets one of its own again.
	clock.advance(time.Minute)
	assert.Zero(t, l.take("203.0.113.1"))
	assert.Len(t, l.buckets, 1, "the idle buckets are gone, the new client has one")
}

func TestRateLimiter_ManyKeys(t *testing.T) {
	clock := newFakeClock()
	l := newRateLimiter(120, clock.now)

	// An IPv6 /48 holds 65536 /64 networks, each a key of its own. Twice that stays at the cap.
	for i := range 2 * maxRateClients {
		l.take("2001:db8:" + strconv.Itoa(i) + "::/64")
		clock.advance(time.Millisecond)
	}

	assert.LessOrEqual(t, len(l.buckets), maxRateClients)
}

func TestServer_RateLimit(t *testing.T) {
	cfg := testConfig(t, "/")
	cfg.Limits.Client.RequestsPerMinute = 2

	ts := newTestServer(t, cfg, nil, nil)

	get := func(path, remoteAddr string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, path, nil)
		r.RemoteAddr = remoteAddr

		w := httptest.NewRecorder()
		ts.handler.ServeHTTP(w, r)

		return w
	}

	for range 2 {
		assert.Equal(t, http.StatusOK, get("/api/v1/config", "192.0.2.1:1234").Code)
	}

	w := get("/api/v1/config", "192.0.2.1:1234")
	assertAPIError(t, w, http.StatusTooManyRequests)
	assert.Equal(t, "30", w.Header().Get("Retry-After"), "a token every 30 seconds at 2 a minute")

	assertAPIError(t, get("/api/v1/secrets/AAAAAAAAAAAA", "192.0.2.1:1234"), http.StatusTooManyRequests)

	assert.Equal(t, http.StatusOK, get("/api/healthz/liveness", "192.0.2.1:1234").Code, "health checks are not limited")
	assert.NotEqual(t, http.StatusTooManyRequests, get("/", "192.0.2.1:1234").Code, "the web client is not limited")
	assert.Equal(t, http.StatusOK, get("/api/v1/config", "192.0.2.2:1234").Code, "another address has its own limit")

	// IPv6 counts by /64.
	assert.Equal(t, http.StatusOK, get("/api/v1/config", "[2001:db8::1]:1234").Code)
	assert.Equal(t, http.StatusOK, get("/api/v1/config", "[2001:db8::2]:1234").Code)
	assert.Equal(t, http.StatusTooManyRequests, get("/api/v1/config", "[2001:db8::3]:1234").Code)
	assert.Equal(t, http.StatusOK, get("/api/v1/config", "[2001:db8:0:1::1]:1234").Code)

	cfg.Limits.Client.RequestsPerMinute = 0
	ts = newTestServer(t, cfg, nil, nil)

	for range 10 {
		require.Equal(t, http.StatusOK, get("/api/v1/config", "192.0.2.1:1234").Code, "0 turns the limit off")
	}
}
