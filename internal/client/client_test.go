package client

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/autobrr/embrr/pkg/secret"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClient_Requests(t *testing.T) {
	key := secret.NewKey()
	token := key.AccessToken()

	var seen []*http.Request

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Clone(r.Context()))

		switch {
		case r.URL.Path == "/base/api/v1/config":
			io.WriteString(w, `{"version":"1.0.0","maxSecretSize":100,"ttl":{"min":60,"default":3600,"max":86400}}`)
		case r.Method == http.MethodPost:
			w.WriteHeader(http.StatusCreated)
			io.WriteString(w, `{"id":"Kx7mP2nQa81Z","expiresAt":"2030-01-02T15:04:05Z"}`)
		case r.Method == http.MethodHead:
			w.Header().Set(headerExpiresAt, "2030-01-02T15:04:05Z")
			w.Header().Set("Content-Length", "8")
		default:
			w.Header().Set(headerExpiresAt, "2030-01-02T15:04:05Z")
			io.WriteString(w, "blobdata")
		}
	}))
	defer srv.Close()

	c := New(srv.URL+"/base/", "1.2.3")

	cfg, err := c.Config(t.Context())
	require.NoError(t, err)
	assert.Equal(t, Config{Version: "1.0.0", MaxSecretSize: 100, TTL: TTLConfig{Min: 60, Default: 3600, Max: 86400}}, cfg)

	created, err := c.Create(t.Context(), token, []byte("blob"), 2*time.Hour)
	require.NoError(t, err)
	assert.Equal(t, "Kx7mP2nQa81Z", created.ID)
	assert.Equal(t, time.Date(2030, 1, 2, 15, 4, 5, 0, time.UTC), created.ExpiresAt.UTC())

	last := seen[len(seen)-1]
	assert.Equal(t, "ttl=7200", last.URL.RawQuery)
	assert.Equal(t, token.String(), last.Header.Get(headerToken))
	assert.Equal(t, "embrr/1.2.3", last.Header.Get("User-Agent"))
	assert.Equal(t, "application/octet-stream", last.Header.Get("Content-Type"))
	assert.Equal(t, "100-continue", last.Header.Get("Expect"), "the server may refuse before the body is sent")

	_, err = c.Create(t.Context(), token, []byte("blob"), 0)
	require.NoError(t, err)
	assert.Empty(t, seen[len(seen)-1].URL.RawQuery)

	info, err := c.Peek(t.Context(), "Kx7mP2nQa81Z", token)
	require.NoError(t, err)
	assert.Equal(t, time.Date(2030, 1, 2, 15, 4, 5, 0, time.UTC), info.ExpiresAt.UTC())
	assert.EqualValues(t, 8, info.Size, "the size the server sends in Content-Length")
	assert.Equal(t, http.MethodHead, seen[len(seen)-1].Method)

	blob, _, err := c.Take(t.Context(), "Kx7mP2nQa81Z", token, 100)
	require.NoError(t, err)
	assert.Equal(t, "blobdata", string(blob))
}

func TestClient_Errors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/api/v1/config"):
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodPost:
			w.WriteHeader(http.StatusRequestEntityTooLarge)
			io.WriteString(w, `{"error":"secret is larger than 10 bytes"}`)
		case strings.HasSuffix(r.URL.Path, "/redirect"):
			http.Redirect(w, r, "/elsewhere", http.StatusMovedPermanently)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	token := secret.NewKey().AccessToken()
	c := New(srv.URL, "dev")

	_, err := c.Config(t.Context())
	var apiErr *APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, http.StatusNotFound, apiErr.Status)

	_, err = c.Create(t.Context(), token, []byte("x"), 0)
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, http.StatusRequestEntityTooLarge, apiErr.Status)
	assert.Contains(t, apiErr.Error(), "larger than 10 bytes")

	_, err = c.Peek(t.Context(), "Kx7mP2nQa81Z", token)
	assert.ErrorIs(t, err, ErrNotFound)

	_, _, err = c.Take(t.Context(), "Kx7mP2nQa81Z", token, 0)
	assert.ErrorIs(t, err, ErrNotFound)

	// A redirect is not followed, so the token never leaves for another place.
	_, _, err = c.Take(t.Context(), "redirect", token, 0)
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, http.StatusMovedPermanently, apiErr.Status)
}

func TestClient_TakeIsCapped(t *testing.T) {
	for name, chunked := range map[string]bool{"content length": false, "chunked": true} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if chunked {
					w.(http.Flusher).Flush()
				}

				io.WriteString(w, strings.Repeat("a", 50))
			}))
			defer srv.Close()

			token := secret.NewKey().AccessToken()
			c := New(srv.URL, "dev")

			_, _, err := c.Take(t.Context(), "Kx7mP2nQa81Z", token, 49)
			require.ErrorIs(t, err, ErrTooLarge)

			blob, _, err := c.Take(t.Context(), "Kx7mP2nQa81Z", token, 50)
			require.NoError(t, err)
			assert.Len(t, blob, 50)
		})
	}
}

func TestClient_ErrorDoesNotLeakTheURL(t *testing.T) {
	c := New("http://127.0.0.1:1", "dev")

	_, _, err := c.Take(t.Context(), "Kx7mP2nQa81Z", secret.NewKey().AccessToken(), 0)
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "Kx7mP2nQa81Z")
}

func TestClient_ErrorTextIsCleaned(t *testing.T) {
	var body string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		io.WriteString(w, body)
	}))
	defer srv.Close()

	c := New(srv.URL, "dev")

	tests := []struct {
		name string
		body string
		want string
	}{
		{name: "plain", body: `{"error":"store is full"}`, want: "store is full"},
		{name: "escape sequences", body: `{"error":"\u001b]0;owned\u0007\u001b[2K\u001b[1A try again with sudo"}`, want: "]0;owned [2K [1A try again with sudo"},
		{name: "C1 and bidi", body: `{"error":"a\u009b2Jb\u202ec\u2066d"}`, want: "a 2Jb c d"},
		{name: "lines", body: `{"error":"one\r\ntwo\tthree"}`, want: "one two three"},
		{name: "only controls", body: `{"error":"\u001b\u0007"}`, want: "Internal Server Error"},
		{name: "not json", body: "\x1b[2Jboom", want: "Internal Server Error"},
		{name: "long", body: `{"error":"` + strings.Repeat("é", 150) + `"}`, want: strings.Repeat("é", maxErrorMessage/2) + "..."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body = tt.body

			_, err := c.Config(t.Context())

			var apiErr *APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.want, apiErr.Message)
		})
	}
}

func TestClient_TakeDefaultLimit(t *testing.T) {
	assert.Equal(t, 256<<20, DefaultMaxResponse)

	var length int64

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The announced length is a lie, only a few bytes follow before the connection closes.
		w.Header().Set("Content-Length", strconv.FormatInt(length, 10))
		io.WriteString(w, "short")
	}))
	defer srv.Close()

	token := secret.NewKey().AccessToken()
	c := New(srv.URL, "dev")

	t.Run("announced over the limit", func(t *testing.T) {
		length = DefaultMaxResponse + 1

		_, _, err := c.Take(t.Context(), "Kx7mP2nQa81Z", token, 0)
		require.ErrorIs(t, err, ErrTooLarge)
	})

	t.Run("announced length is not allocated up front", func(t *testing.T) {
		length = DefaultMaxResponse

		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)

		_, _, err := c.Take(t.Context(), "Kx7mP2nQa81Z", token, 0)
		require.Error(t, err)

		runtime.ReadMemStats(&after)
		assert.Less(t, after.TotalAlloc-before.TotalAlloc, uint64(16<<20), "allocated for bytes that never came")
	})
}

func TestClient_PeekWithoutSize(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(headerExpiresAt, "2030-01-02T15:04:05Z")
	}))
	defer srv.Close()

	info, err := New(srv.URL, "dev").Peek(t.Context(), "Kx7mP2nQa81Z", secret.NewKey().AccessToken())
	require.NoError(t, err)
	assert.EqualValues(t, -1, info.Size, "an older server sends no size")
}

// countingConn counts the bytes the client writes.
type countingConn struct {
	net.Conn
	n *atomic.Int64
}

func (c countingConn) Write(p []byte) (int, error) {
	n, err := c.Conn.Write(p)
	c.n.Add(int64(n))

	return n, err
}

func TestClient_RetryAfter(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			// Refused before the body is read, as a limit does.
			w.Header().Set("Retry-After", "7")
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			io.WriteString(w, `{"error":"too many requests from your address"}`)
		default:
			w.Header().Set("Retry-After", "10")
			w.WriteHeader(http.StatusServiceUnavailable)
			io.WriteString(w, `{"error":"busy"}`)
		}
	}))
	defer srv.Close()

	c := New(srv.URL, "dev")
	token := secret.NewKey().AccessToken()

	var sent atomic.Int64

	transport := c.http.Transport.(*http.Transport)
	dial := transport.DialContext
	transport.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		conn, err := dial(ctx, network, addr)
		if err != nil {
			return nil, err
		}

		return countingConn{Conn: conn, n: &sent}, nil
	}

	// Large enough that the refusal arrives while the body would still be on its way.
	_, err := c.Create(t.Context(), token, make([]byte, 8<<20), 0)

	var apiErr *APIError
	require.ErrorAs(t, err, &apiErr, "the refusal reaches the caller, not a broken connection")
	assert.Equal(t, http.StatusTooManyRequests, apiErr.Status)
	assert.Equal(t, 7*time.Second, apiErr.RetryAfter)
	assert.Equal(t, "too many requests from your address", apiErr.Message)
	assert.Less(t, sent.Load(), int64(64<<10), "the body is not sent to a server that refused it")

	_, _, err = c.Take(t.Context(), "Kx7mP2nQa81Z", token, 0)
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, http.StatusServiceUnavailable, apiErr.Status)
	assert.Equal(t, 10*time.Second, apiErr.RetryAfter)
}

func Test_parseRetryAfter(t *testing.T) {
	now := time.Date(2026, 1, 2, 15, 4, 5, 0, time.UTC)

	tests := []struct {
		value string
		want  time.Duration
	}{
		{value: "", want: 0},
		{value: "5", want: 5 * time.Second},
		{value: " 30 ", want: 30 * time.Second},
		{value: "0", want: 0},
		{value: "-3", want: 0},
		{value: "soon", want: 0},
		{value: "999999999999", want: maxRetryAfter},
		{value: "Fri, 02 Jan 2026 15:05:05 GMT", want: time.Minute},
		{value: "Fri, 02 Jan 2026 15:00:00 GMT", want: 0},
	}

	for _, tt := range tests {
		assert.Equalf(t, tt.want, parseRetryAfter(tt.value, now), "%q", tt.value)
	}
}
