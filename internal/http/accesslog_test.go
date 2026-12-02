package http

import (
	"bytes"
	"encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/autobrr/embrr/internal/store/memory"
	"github.com/autobrr/embrr/pkg/secret"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type accessLine struct {
	Level     string  `json:"level"`
	Message   string  `json:"message"`
	RequestID string  `json:"request_id"`
	Method    string  `json:"method"`
	Route     string  `json:"route"`
	Status    int     `json:"status"`
	BytesIn   int64   `json:"bytes_in"`
	BytesOut  int     `json:"bytes_out"`
	Duration  float64 `json:"duration"`
	Client    string  `json:"client"`
}

// loggedServer is a server that logs to a buffer, at every level.
type loggedServer struct {
	handler http.Handler
	log     *bytes.Buffer
}

func newLoggedServer(t *testing.T, baseURL string) *loggedServer {
	t.Helper()

	mem := memory.New(zerolog.Nop(), 1<<20)
	t.Cleanup(func() { _ = mem.Close() })

	var buf bytes.Buffer
	s, err := newServer(zerolog.New(&buf).Level(zerolog.TraceLevel), testConfig(t, baseURL), mem, fstest.MapFS{})
	require.NoError(t, err)

	return &loggedServer{handler: s.Handler(), log: &buf}
}

func (ls *loggedServer) serve(r *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	ls.handler.ServeHTTP(w, r)

	return w
}

// lines returns the access log lines logged since the last call.
func (ls *loggedServer) lines(t *testing.T) []accessLine {
	t.Helper()

	var lines []accessLine
	for raw := range strings.SplitSeq(strings.TrimSpace(ls.log.String()), "\n") {
		if raw == "" {
			continue
		}

		var line accessLine
		require.NoError(t, json.Unmarshal([]byte(raw), &line), raw)

		if line.Message == "http request" {
			lines = append(lines, line)
		}
	}

	ls.log.Reset()

	return lines
}

func TestAccessLog(t *testing.T) {
	for _, baseURL := range []string{"/", "/embrr/"} {
		t.Run(baseURL, func(t *testing.T) {
			ls := newLoggedServer(t, baseURL)

			key := secret.NewKey()
			token := key.AccessToken().String()
			blob := newBlob(t, key, "hello")

			r := httptest.NewRequest(http.MethodPost, baseURL+"api/v1/secrets?ttl=3600", bytes.NewReader(blob))
			r.Header.Set(headerToken, token)
			r.RemoteAddr = "10.0.0.2:4711"
			r.Header.Set("X-Forwarded-For", "203.0.113.7")

			w := ls.serve(r)
			require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

			id := decodeJSON[storeResponse](t, w).ID

			lines := ls.lines(t)
			require.Len(t, lines, 1)
			assert.Equal(t, accessLine{
				Level:     "info",
				Message:   "http request",
				RequestID: w.Header().Get(headerRequestID),
				Method:    http.MethodPost,
				Route:     baseURL + "api/v1/secrets",
				Status:    http.StatusCreated,
				BytesIn:   int64(len(blob)),
				BytesOut:  w.Body.Len(),
				Duration:  lines[0].Duration,
				Client:    "203.0.113.7",
			}, lines[0])

			r = httptest.NewRequest(http.MethodGet, baseURL+"api/v1/secrets/"+id+"?probe="+id, nil)
			r.Header.Set(headerToken, token)

			ls.log.Reset()
			w = ls.serve(r)
			require.Equal(t, http.StatusOK, w.Code)

			logged := ls.log.String()
			assert.NotContains(t, logged, id, "the secret id never reaches the log")
			assert.NotContains(t, logged, token, "the token never reaches the log")
			assert.NotContains(t, logged, "probe", "the query never reaches the log")

			lines = ls.lines(t)
			require.Len(t, lines, 1)
			assert.Equal(t, baseURL+"api/v1/secrets/{secretID}", lines[0].Route)
			assert.Equal(t, len(blob), lines[0].BytesOut)
			assert.Equal(t, "192.0.2.1", lines[0].Client, "httptest's peer, no proxy")
		})
	}
}

func TestAccessLog_Levels(t *testing.T) {
	ls := newLoggedServer(t, "/")

	for _, path := range []string{"/api/healthz/liveness", "/api/healthz/readiness"} {
		ls.serve(httptest.NewRequest(http.MethodGet, path, nil))

		lines := ls.lines(t)
		require.Len(t, lines, 1)
		assert.Equal(t, "debug", lines[0].Level, path)
		assert.Equal(t, path, lines[0].Route)
	}

	for _, path := range []string{"/", "/s/AAAAAAAAAAAA", "/api/v1/nothing/AAAAAAAAAAAA"} {
		ls.serve(httptest.NewRequest(http.MethodGet, path, nil))

		lines := ls.lines(t)
		require.Len(t, lines, 1)
		assert.Equal(t, "info", lines[0].Level, path)
		assert.NotContains(t, lines[0].Route, "AAAAAAAAAAAA", path)
	}
}

func TestAccessLog_Panic(t *testing.T) {
	var buf bytes.Buffer
	log := zerolog.New(&buf)

	handler := assignRequestID(log)(accessLog(log)(recoverer(log)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("boom")
	}))))

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/", io.NopCloser(strings.NewReader("abc"))))

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, buf.String(), `"status":500`, "the access log sees what the recoverer answered")
}
