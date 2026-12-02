package http

import (
	"bytes"
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"uuid"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAssignRequestID(t *testing.T) {
	tests := []struct {
		name       string
		remoteAddr string
		inbound    string
		wantKept   bool
	}{
		{name: "trusted proxy", remoteAddr: "10.0.0.2:4711", inbound: "4f1c2a9e-0b7d-4c55-9e0e-1a2b3c4d5e6f", wantKept: true},
		{name: "trusted proxy, nginx style", remoteAddr: "10.0.0.2:4711", inbound: "0123456789abcdef0123456789abcdef", wantKept: true},
		{name: "trusted proxy, longest", remoteAddr: "10.0.0.2:4711", inbound: strings.Repeat("a", 64), wantKept: true},
		{name: "trusted proxy, too long", remoteAddr: "10.0.0.2:4711", inbound: strings.Repeat("a", 65)},
		{name: "trusted proxy, newline", remoteAddr: "10.0.0.2:4711", inbound: "abc\ndef"},
		{name: "trusted proxy, space", remoteAddr: "10.0.0.2:4711", inbound: "abc def"},
		{name: "trusted proxy, quote", remoteAddr: "10.0.0.2:4711", inbound: `abc"def`},
		{name: "trusted proxy, none", remoteAddr: "10.0.0.2:4711"},
		{name: "untrusted peer", remoteAddr: "203.0.113.9:4711", inbound: "4f1c2a9e-0b7d-4c55-9e0e-1a2b3c4d5e6f"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			log := zerolog.New(&buf)

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.RemoteAddr = tt.remoteAddr
			if tt.inbound != "" {
				req.Header.Set(headerRequestID, tt.inbound)
			}

			var got string
			handler := resolveClient(testTrustedProxies)(assignRequestID(log)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				got = requestID(r)
				zerolog.Ctx(r.Context()).Info().Msg("in handler")
			})))

			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)

			require.NotEmpty(t, got)
			assert.Equal(t, got, w.Header().Get(headerRequestID))

			if tt.wantKept {
				assert.Equal(t, tt.inbound, got)
			} else {
				assert.NotEqual(t, tt.inbound, got)
				_, err := uuid.Parse(got)
				assert.NoError(t, err, "a generated id is a UUID")
			}

			var line struct {
				RequestID string `json:"request_id"`
			}
			require.NoError(t, json.Unmarshal(buf.Bytes(), &line), buf.String())
			assert.Equal(t, got, line.RequestID, "the logger in the context carries the id")
		})
	}
}

func TestAssignRequestID_Unique(t *testing.T) {
	ts := newTestServer(t, testConfig(t, "/"), nil, nil)

	ids := make(map[string]struct{})
	for range 50 {
		w := ts.do(t, http.MethodGet, "api/v1/config", "", nil)

		id := w.Header().Get(headerRequestID)
		require.NotEmpty(t, id)
		ids[id] = struct{}{}
	}

	assert.Len(t, ids, 50)
}

func TestRequestID_WithoutMiddleware(t *testing.T) {
	assert.Empty(t, requestID(httptest.NewRequest(http.MethodGet, "/", nil)))
}
