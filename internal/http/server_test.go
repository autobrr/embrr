package http

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/autobrr/embrr/internal/config"
	"github.com/autobrr/embrr/internal/store"
	"github.com/autobrr/embrr/internal/store/memory"
	"github.com/autobrr/embrr/pkg/secret"

	"github.com/pkg/errors"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testMaxSecretSize = 1024

func testConfig(t *testing.T, baseURL string) *config.Config {
	t.Helper()

	cfg := config.DefaultConfig()
	cfg.Http.BaseURL = baseURL
	cfg.Limits.MaxSecretSize = testMaxSecretSize

	return cfg
}

type testServer struct {
	handler http.Handler
	base    string
	secrets *secretHandler
}

func newTestServer(t *testing.T, cfg *config.Config, st serverStore, build fstest.MapFS) *testServer {
	t.Helper()

	if st == nil {
		mem := memory.New(zerolog.Nop(), 1<<20)
		t.Cleanup(func() { _ = mem.Close() })
		st = mem
	}

	if build == nil {
		build = fstest.MapFS{}
	}

	s, err := newServer(zerolog.Nop(), cfg, st, build)
	require.NoError(t, err)

	return &testServer{handler: s.Handler(), base: cfg.Http.BaseURL, secrets: s.secretHandler}
}

func (ts *testServer) do(t *testing.T, method, path string, token string, body io.Reader) *httptest.ResponseRecorder {
	t.Helper()

	r := httptest.NewRequest(method, ts.base+strings.TrimPrefix(path, "/"), body)
	if token != "" {
		r.Header.Set(headerToken, token)
	}

	w := httptest.NewRecorder()
	ts.handler.ServeHTTP(w, r)

	return w
}

func newBlob(t *testing.T, key secret.Key, text string) []byte {
	t.Helper()

	envelope, err := secret.Envelope{Text: text}.Encode()
	require.NoError(t, err)

	blob, err := secret.Seal(key, envelope)
	require.NoError(t, err)

	return blob
}

func decodeJSON[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()

	var v T
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &v), w.Body.String())

	return v
}

func assertAPIError(t *testing.T, w *httptest.ResponseRecorder, status int) {
	t.Helper()

	assert.Equal(t, status, w.Code, w.Body.String())
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))
	assert.Equal(t, "no-store", w.Header().Get("Cache-Control"))
	assert.NotEmpty(t, decodeJSON[errorResponse](t, w).Error)
}

func TestSecretHandler_Lifecycle(t *testing.T) {
	for _, baseURL := range []string{"/", "/embrr/"} {
		t.Run(baseURL, func(t *testing.T) {
			ts := newTestServer(t, testConfig(t, baseURL), nil, nil)

			key := secret.NewKey()
			token := key.AccessToken().String()
			blob := newBlob(t, key, "hello")

			w := ts.do(t, http.MethodGet, "api/v1/config", "", nil)
			require.Equal(t, http.StatusOK, w.Code)
			assert.Equal(t, "no-store", w.Header().Get("Cache-Control"))
			assert.Equal(t, clientConfig{
				Version:       "dev",
				MaxSecretSize: testMaxSecretSize,
				TTL:           ttlConfig{Min: 60, Default: 86400, Max: 604800},
			}, decodeJSON[clientConfig](t, w))

			before := time.Now().UTC().Truncate(time.Second)

			w = ts.do(t, http.MethodPost, "api/v1/secrets?ttl=3600", token, bytes.NewReader(blob))
			require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
			assert.Equal(t, "no-store", w.Header().Get("Cache-Control"))

			created := decodeJSON[storeResponse](t, w)
			assert.True(t, secret.ValidID(created.ID), created.ID)

			expiresAt, err := time.Parse(time.RFC3339, created.ExpiresAt)
			require.NoError(t, err)
			assert.WithinDuration(t, before.Add(time.Hour), expiresAt, 2*time.Second)

			path := "api/v1/secrets/" + created.ID

			w = ts.do(t, http.MethodHead, path, token, nil)
			assert.Equal(t, http.StatusOK, w.Code)
			assert.Equal(t, created.ExpiresAt, w.Header().Get(headerExpiresAt))
			assert.Equal(t, strconv.Itoa(len(blob)), w.Header().Get("Content-Length"), "HEAD reports the size")

			wrong := secret.NewKey().AccessToken().String()

			w = ts.do(t, http.MethodHead, path, wrong, nil)
			assert.Equal(t, http.StatusNotFound, w.Code)

			w = ts.do(t, http.MethodGet, path, wrong, nil)
			assertAPIError(t, w, http.StatusNotFound)

			w = ts.do(t, http.MethodGet, path, token, nil)
			require.Equal(t, http.StatusOK, w.Code, "a wrong token does not consume")
			assert.Equal(t, "application/octet-stream", w.Header().Get("Content-Type"))
			assert.Equal(t, "no-store", w.Header().Get("Cache-Control"))
			assert.Equal(t, created.ExpiresAt, w.Header().Get(headerExpiresAt))
			assert.Equal(t, blob, w.Body.Bytes())

			plain, err := secret.Open(key, w.Body.Bytes())
			require.NoError(t, err)
			envelope, err := secret.DecodeEnvelope(plain)
			require.NoError(t, err)
			assert.Equal(t, "hello", envelope.Text)

			w = ts.do(t, http.MethodGet, path, token, nil)
			assertAPIError(t, w, http.StatusNotFound)

			w = ts.do(t, http.MethodHead, path, token, nil)
			assert.Equal(t, http.StatusNotFound, w.Code)
		})
	}
}

func TestSecretHandler_DefaultTTL(t *testing.T) {
	ts := newTestServer(t, testConfig(t, "/"), nil, nil)
	key := secret.NewKey()

	w := ts.do(t, http.MethodPost, "api/v1/secrets", key.AccessToken().String(), bytes.NewReader(newBlob(t, key, "x")))
	require.Equal(t, http.StatusCreated, w.Code)

	expiresAt, err := time.Parse(time.RFC3339, decodeJSON[storeResponse](t, w).ExpiresAt)
	require.NoError(t, err)
	assert.WithinDuration(t, time.Now().Add(24*time.Hour), expiresAt, 2*time.Second)
}

func TestSecretHandler_StoreBadRequest(t *testing.T) {
	ts := newTestServer(t, testConfig(t, "/"), nil, nil)

	key := secret.NewKey()
	token := key.AccessToken().String()
	blob := newBlob(t, key, "x")

	badVersion := bytes.Clone(blob)
	badVersion[0] = 0x02

	tests := []struct {
		name  string
		query string
		token string
		body  []byte
	}{
		{name: "no_token", token: "", body: blob},
		{name: "malformed_token", token: token[:42], body: blob},
		{name: "padded_token", token: token + "=", body: blob},
		{name: "empty_body", token: token, body: nil},
		{name: "wrong_version", token: token, body: badVersion},
		{name: "too_short", token: token, body: blob[:secret.MinBlobSize-1]},
		{name: "ttl_not_integer", query: "?ttl=1h", token: token, body: blob},
		{name: "ttl_fraction", query: "?ttl=60.5", token: token, body: blob},
		{name: "ttl_below_min", query: "?ttl=59", token: token, body: blob},
		{name: "ttl_above_max", query: "?ttl=604801", token: token, body: blob},
		{name: "ttl_negative", query: "?ttl=-60", token: token, body: blob},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := ts.do(t, http.MethodPost, "api/v1/secrets"+tt.query, tt.token, bytes.NewReader(tt.body))
			assertAPIError(t, w, http.StatusBadRequest)
		})
	}

	for _, ttl := range []string{"60", "604800"} {
		w := ts.do(t, http.MethodPost, "api/v1/secrets?ttl="+ttl, token, bytes.NewReader(blob))
		assert.Equalf(t, http.StatusCreated, w.Code, "ttl=%s", ttl)
	}
}

// onlyReader hides the length of the body from the request, as a chunked upload does.
type onlyReader struct {
	io.Reader
}

func TestSecretHandler_BodyLimit(t *testing.T) {
	ts := newTestServer(t, testConfig(t, "/"), nil, nil)
	token := secret.NewKey().AccessToken().String()

	atLimit := append([]byte{secret.Version}, make([]byte, testMaxSecretSize-1)...)
	overLimit := append(bytes.Clone(atLimit), 0)

	w := ts.do(t, http.MethodPost, "api/v1/secrets", token, bytes.NewReader(atLimit))
	assert.Equal(t, http.StatusCreated, w.Code, "a blob of exactly maxSecretSize is taken")

	w = ts.do(t, http.MethodPost, "api/v1/secrets", token, bytes.NewReader(overLimit))
	assertAPIError(t, w, http.StatusRequestEntityTooLarge)

	w = ts.do(t, http.MethodPost, "api/v1/secrets", token, onlyReader{bytes.NewReader(overLimit)})
	assertAPIError(t, w, http.StatusRequestEntityTooLarge)

	w = ts.do(t, http.MethodPost, "api/v1/secrets", token, onlyReader{bytes.NewReader(atLimit)})
	assert.Equal(t, http.StatusCreated, w.Code, "without a Content-Length")

	// A Content-Length that understates the body does not get past the limit either.
	r := httptest.NewRequest(http.MethodPost, "/api/v1/secrets", bytes.NewReader(bytes.Repeat(overLimit, 4)))
	r.Header.Set(headerToken, token)
	r.ContentLength = 100
	rec := httptest.NewRecorder()
	ts.handler.ServeHTTP(rec, r)
	assert.NotEqual(t, http.StatusCreated, rec.Code)
}

func TestSecretHandler_StoreFull(t *testing.T) {
	mem := memory.New(zerolog.Nop(), testMaxSecretSize)
	defer mem.Close()

	ts := newTestServer(t, testConfig(t, "/"), mem, nil)
	key := secret.NewKey()
	token := key.AccessToken().String()
	blob := append([]byte{secret.Version}, make([]byte, testMaxSecretSize-1)...)

	w := ts.do(t, http.MethodPost, "api/v1/secrets", token, bytes.NewReader(blob))
	require.Equal(t, http.StatusCreated, w.Code)

	w = ts.do(t, http.MethodPost, "api/v1/secrets", token, bytes.NewReader(newBlob(t, key, "x")))
	assertAPIError(t, w, http.StatusInsufficientStorage)
}

func TestSecretHandler_IDCollision(t *testing.T) {
	ts := newTestServer(t, testConfig(t, "/"), nil, nil)
	key := secret.NewKey()
	token := key.AccessToken().String()

	ids := []string{"AAAAAAAAAAAA", "AAAAAAAAAAAA", "BBBBBBBBBBBB"}
	ts.secrets.newID = func() string {
		id := ids[0]
		if len(ids) > 1 {
			ids = ids[1:]
		}

		return id
	}

	w := ts.do(t, http.MethodPost, "api/v1/secrets", token, bytes.NewReader(newBlob(t, key, "1")))
	require.Equal(t, http.StatusCreated, w.Code)
	assert.Equal(t, "AAAAAAAAAAAA", decodeJSON[storeResponse](t, w).ID)

	w = ts.do(t, http.MethodPost, "api/v1/secrets", token, bytes.NewReader(newBlob(t, key, "2")))
	require.Equal(t, http.StatusCreated, w.Code)
	assert.Equal(t, "BBBBBBBBBBBB", decodeJSON[storeResponse](t, w).ID, "a taken id is retried")

	w = ts.do(t, http.MethodPost, "api/v1/secrets", token, bytes.NewReader(newBlob(t, key, "3")))
	assertAPIError(t, w, http.StatusInternalServerError)
}

type failingStore struct {
	serverStore
}

func (failingStore) Peek(context.Context, string, store.TokenHash) (store.Info, error) {
	return store.Info{}, errors.New("connection refused")
}

func (failingStore) Take(context.Context, string, store.TokenHash) (*store.Secret, error) {
	return nil, errors.New("connection refused")
}

func (failingStore) Store(context.Context, string, store.Secret) error {
	return errors.New("connection refused")
}

func (failingStore) Ping(context.Context) error {
	return errors.New("connection refused")
}

func TestSecretHandler_StoreError(t *testing.T) {
	ts := newTestServer(t, testConfig(t, "/"), failingStore{}, nil)
	key := secret.NewKey()
	token := key.AccessToken().String()

	w := ts.do(t, http.MethodPost, "api/v1/secrets", token, bytes.NewReader(newBlob(t, key, "x")))
	assertAPIError(t, w, http.StatusInternalServerError)

	w = ts.do(t, http.MethodGet, "api/v1/secrets/AAAAAAAAAAAA", token, nil)
	assertAPIError(t, w, http.StatusInternalServerError)

	w = ts.do(t, http.MethodHead, "api/v1/secrets/AAAAAAAAAAAA", token, nil)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestSecretHandler_ReadBadRequest(t *testing.T) {
	ts := newTestServer(t, testConfig(t, "/"), nil, nil)
	token := secret.NewKey().AccessToken().String()

	for _, method := range []string{http.MethodGet, http.MethodHead} {
		w := ts.do(t, method, "api/v1/secrets/AAAAAAAAAAAA", "", nil)
		assert.Equalf(t, http.StatusBadRequest, w.Code, "%s without token", method)

		w = ts.do(t, method, "api/v1/secrets/AAAAAAAAAAAA", "not-a-token", nil)
		assert.Equalf(t, http.StatusBadRequest, w.Code, "%s with a malformed token", method)

		w = ts.do(t, method, "api/v1/secrets/short", token, nil)
		assert.Equalf(t, http.StatusNotFound, w.Code, "%s with an id that cannot exist", method)

		w = ts.do(t, method, "api/v1/secrets/AAAAAAAAAAAA", token, nil)
		assert.Equalf(t, http.StatusNotFound, w.Code, "%s of a missing secret", method)
	}
}

func TestServer_APIRouting(t *testing.T) {
	ts := newTestServer(t, testConfig(t, "/"), nil, nil)

	w := ts.do(t, http.MethodGet, "api/v1/nothing", "", nil)
	assertAPIError(t, w, http.StatusNotFound)

	w = ts.do(t, http.MethodDelete, "api/v1/secrets/AAAAAAAAAAAA", "", nil)
	assertAPIError(t, w, http.StatusMethodNotAllowed)

	w = ts.do(t, http.MethodPut, "api/v1/config", "", nil)
	assertAPIError(t, w, http.StatusMethodNotAllowed)
}

func TestServer_SecurityHeaders(t *testing.T) {
	ts := newTestServer(t, testConfig(t, "/"), nil, nil)

	for _, path := range []string{"api/v1/config", "api/v1/nothing", "", "s/AAAAAAAAAAAA"} {
		w := ts.do(t, http.MethodGet, path, "", nil)

		assert.Equalf(t, "no-referrer", w.Header().Get("Referrer-Policy"), path)
		assert.Equalf(t, "nosniff", w.Header().Get("X-Content-Type-Options"), path)
		assert.Equalf(t, "DENY", w.Header().Get("X-Frame-Options"), path)
		assert.NotEmptyf(t, w.Header().Get("Content-Security-Policy"), path)
		assert.Equalf(t, "same-origin", w.Header().Get("Cross-Origin-Opener-Policy"), path)
		assert.Equalf(t, "same-origin", w.Header().Get("Cross-Origin-Resource-Policy"), path)
		assert.Equalf(t, permissionsPolicy, w.Header().Get("Permissions-Policy"), path)
		assert.Emptyf(t, w.Header().Get("Strict-Transport-Security"), "%s over plain HTTP", path)
	}

	assert.Contains(t, permissionsPolicy, "camera=()")
	assert.Contains(t, permissionsPolicy, "clipboard-write=(self)")
	assert.Contains(t, permissionsPolicy, "web-share=(self)")

	w := ts.do(t, http.MethodGet, "api/v1/config", "", nil)
	assert.Equal(t, apiCSP, w.Header().Get("Content-Security-Policy"))
	assert.Equal(t, "noindex", w.Header().Get("X-Robots-Tag"))

	w = ts.do(t, http.MethodGet, "api/v1/nothing", "", nil)
	assert.Equal(t, "noindex", w.Header().Get("X-Robots-Tag"), "an API 404 too")

	w = ts.do(t, http.MethodGet, "", "", nil)
	assert.Equal(t, webCSP, w.Header().Get("Content-Security-Policy"))
	assert.NotContains(t, webCSP, "unsafe-inline")
	assert.Empty(t, w.Header().Get("X-Robots-Tag"), "the start page may be indexed")
}

func TestServer_StrictTransportSecurity(t *testing.T) {
	ts := newTestServer(t, testConfig(t, "/"), nil, nil)

	tests := []struct {
		name       string
		remoteAddr string
		proto      string
		tls        bool
		want       string
	}{
		{name: "plain http", remoteAddr: "203.0.113.9:4711"},
		{name: "tls", remoteAddr: "203.0.113.9:4711", tls: true, want: hsts},
		{name: "https from a trusted proxy", remoteAddr: "127.0.0.1:4711", proto: "https", want: hsts},
		{name: "http from a trusted proxy", remoteAddr: "127.0.0.1:4711", proto: "http"},
		{name: "https from an untrusted peer", remoteAddr: "203.0.113.9:4711", proto: "https"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, path := range []string{"/", "/api/v1/config"} {
				r := httptest.NewRequest(http.MethodGet, path, nil)
				r.RemoteAddr = tt.remoteAddr
				if tt.proto != "" {
					r.Header.Set("X-Forwarded-Proto", tt.proto)
				}
				if tt.tls {
					r.TLS = &tls.ConnectionState{}
				}

				w := httptest.NewRecorder()
				ts.handler.ServeHTTP(w, r)

				assert.Equal(t, tt.want, w.Header().Get("Strict-Transport-Security"), path)
			}
		})
	}
}

func TestHealthHandler(t *testing.T) {
	for _, baseURL := range []string{"/", "/embrr/"} {
		ts := newTestServer(t, testConfig(t, baseURL), nil, nil)

		w := ts.do(t, http.MethodGet, "api/healthz/liveness", "", nil)
		assert.Equal(t, http.StatusOK, w.Code)

		w = ts.do(t, http.MethodGet, "api/healthz/readiness", "", nil)
		assert.Equal(t, http.StatusOK, w.Code)
	}

	ts := newTestServer(t, testConfig(t, "/"), failingStore{}, nil)

	w := ts.do(t, http.MethodGet, "api/healthz/liveness", "", nil)
	assert.Equal(t, http.StatusOK, w.Code)

	w = ts.do(t, http.MethodGet, "api/healthz/readiness", "", nil)
	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
}

func TestServer_FailReadiness(t *testing.T) {
	mem := memory.New(zerolog.Nop(), 1<<20)
	t.Cleanup(func() { _ = mem.Close() })

	s, err := newServer(zerolog.Nop(), testConfig(t, "/"), mem, fstest.MapFS{})
	require.NoError(t, err)

	ts := &testServer{handler: s.Handler(), base: "/"}

	w := ts.do(t, http.MethodGet, "api/healthz/readiness", "", nil)
	assert.Equal(t, http.StatusOK, w.Code)

	s.FailReadiness()

	w = ts.do(t, http.MethodGet, "api/healthz/readiness", "", nil)
	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
	assert.Equal(t, "shutting down", w.Body.String())

	w = ts.do(t, http.MethodGet, "api/healthz/liveness", "", nil)
	assert.Equal(t, http.StatusOK, w.Code, "the process is alive while it drains")

	w = ts.do(t, http.MethodGet, "api/v1/config", "", nil)
	assert.Equal(t, http.StatusOK, w.Code, "requests are still served")
}

func TestServer_BaseURL(t *testing.T) {
	ts := newTestServer(t, testConfig(t, "/embrr/"), nil, nil)

	do := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		ts.handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))

		return w
	}

	w := do("/embrr?lng=de")
	assert.Equal(t, http.StatusMovedPermanently, w.Code)
	assert.Equal(t, "/embrr/?lng=de", w.Header().Get("Location"))

	assert.Equal(t, http.StatusNotFound, do("/").Code)
	assert.Equal(t, http.StatusNotFound, do("/api/v1/config").Code, "the API is below the base URL only")
	assert.Equal(t, http.StatusOK, do("/embrr/api/v1/config").Code)
	assert.Equal(t, http.StatusOK, do("/embrr/").Code)
}

func TestWebHandler(t *testing.T) {
	build := fstest.MapFS{
		"index.html":         {Data: []byte(`<base href="{{.BaseUrl}}"><script id="config" type="application/json">{{.Config}}</script>`)},
		"assets/app-1a2b.js": {Data: []byte("console.log(1)")},
		"favicon.svg":        {Data: []byte("<svg/>")},
		".gitkeep":           {Data: nil},
	}

	for _, baseURL := range []string{"/", "/embrr/"} {
		t.Run(baseURL, func(t *testing.T) {
			ts := newTestServer(t, testConfig(t, baseURL), nil, build)

			w := ts.do(t, http.MethodGet, "", "", nil)
			require.Equal(t, http.StatusOK, w.Code)
			assert.Equal(t, "text/html; charset=utf-8", w.Header().Get("Content-Type"))
			assert.Contains(t, w.Body.String(), `<base href="`+baseURL+`">`)

			_, rest, ok := strings.Cut(w.Body.String(), `type="application/json">`)
			require.True(t, ok)
			configJSON, _, ok := strings.Cut(rest, "</script>")
			require.True(t, ok)

			var cfg clientConfig
			require.NoError(t, json.Unmarshal([]byte(strings.TrimSpace(configJSON)), &cfg), configJSON)
			assert.Equal(t, newClientConfig(testConfig(t, baseURL)), cfg, "the index page carries GET /config")

			w = ts.do(t, http.MethodGet, "s/Kx7mP2nQa81Z", "", nil)
			assert.Equal(t, http.StatusOK, w.Code)
			assert.Contains(t, w.Header().Get("X-Robots-Tag"), "noindex")
			assert.Contains(t, w.Body.String(), "<base href")

			w = ts.do(t, http.MethodGet, "about", "", nil)
			assert.Equal(t, http.StatusOK, w.Code, "an unknown page gets the index")
			assert.Empty(t, w.Header().Get("X-Robots-Tag"))

			w = ts.do(t, http.MethodGet, "assets/app-1a2b.js", "", nil)
			assert.Equal(t, http.StatusOK, w.Code)
			assert.Equal(t, cacheControlImmutable, w.Header().Get("Cache-Control"))
			assert.Equal(t, "console.log(1)", w.Body.String())

			w = ts.do(t, http.MethodGet, "favicon.svg", "", nil)
			assert.Equal(t, http.StatusOK, w.Code)
			assert.Equal(t, cacheControlRevalidate, w.Header().Get("Cache-Control"))

			assert.Equal(t, http.StatusNotFound, ts.do(t, http.MethodGet, "assets/missing.js", "", nil).Code)
			assert.Equal(t, http.StatusNotFound, ts.do(t, http.MethodGet, ".gitkeep", "", nil).Code)
			assert.Equal(t, http.StatusNotFound, ts.do(t, http.MethodGet, ".env", "", nil).Code)
			assert.Equal(t, http.StatusNotFound, ts.do(t, http.MethodGet, "index.html/.git", "", nil).Code)
		})
	}
}

func TestWebHandler_Placeholder(t *testing.T) {
	ts := newTestServer(t, testConfig(t, "/"), nil, fstest.MapFS{".gitkeep": {}})

	w := ts.do(t, http.MethodGet, "", "", nil)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "web UI is not built")

	w = ts.do(t, http.MethodGet, "s/Kx7mP2nQa81Z", "", nil)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "web UI is not built")

	w = ts.do(t, http.MethodGet, "api/v1/config", "", nil)
	assert.Equal(t, http.StatusOK, w.Code, "the API works without the web client")
}

func TestNewSecretID(t *testing.T) {
	seen := map[string]struct{}{}
	counts := map[byte]int{}

	for range 2000 {
		id := newSecretID()
		require.True(t, secret.ValidID(id), id)

		_, dup := seen[id]
		require.False(t, dup)
		seen[id] = struct{}{}

		for i := range len(id) {
			counts[id[i]]++
		}
	}

	assert.Len(t, counts, len(secret.IDAlphabet), "every character shows up")
}

func TestServer_ErrorLog(t *testing.T) {
	var buf bytes.Buffer

	mem := memory.New(zerolog.Nop(), 1<<20)
	t.Cleanup(func() { _ = mem.Close() })

	s, err := newServer(zerolog.New(&buf), testConfig(t, "/"), mem, fstest.MapFS{})
	require.NoError(t, err)

	buf.Reset()
	s.httpServer.ErrorLog.Printf("http: Accept error: %v; retrying in %v", errors.New("too many open files"), 5*time.Millisecond)

	var line struct {
		Level   string `json:"level"`
		Module  string `json:"module"`
		Error   string `json:"error"`
		Message string `json:"message"`
	}
	require.NoError(t, json.Unmarshal(buf.Bytes(), &line), buf.String())
	assert.Equal(t, "error", line.Level)
	assert.Equal(t, "http", line.Module)
	assert.Equal(t, "http server error", line.Message)
	assert.Equal(t, "http: Accept error: too many open files; retrying in 5ms", line.Error)
}
