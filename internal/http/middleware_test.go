package http

import (
	"bytes"
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRecoverer(t *testing.T) {
	var buf bytes.Buffer
	log := zerolog.New(&buf)

	r := chi.NewRouter()
	r.Use(assignRequestID(log))
	r.Use(recoverer(log))
	r.Get("/api/v1/secrets/{secretID}", func(http.ResponseWriter, *http.Request) {
		panic("boom")
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/secrets/AAAAAAAAAAAA?x=1", nil))

	assert.Equal(t, http.StatusInternalServerError, w.Code)

	var line struct {
		Panic     string `json:"panic"`
		RequestID string `json:"request_id"`
		Route     string `json:"route"`
		Message   string `json:"message"`
	}
	require.NoError(t, json.Unmarshal(buf.Bytes(), &line), buf.String())
	assert.Equal(t, "boom", line.Panic)
	assert.Equal(t, w.Header().Get(headerRequestID), line.RequestID)
	assert.Equal(t, "/api/v1/secrets/{secretID}", line.Route)
	assert.Equal(t, "http handler panicked", line.Message)
	assert.NotContains(t, buf.String(), "AAAAAAAAAAAA")
}

func TestRecoverer_AbortHandler(t *testing.T) {
	var buf bytes.Buffer
	log := zerolog.New(&buf)

	handler := recoverer(log)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic(http.ErrAbortHandler)
	}))

	assert.PanicsWithValue(t, http.ErrAbortHandler, func() {
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	}, "net/http aborts the response on this value")
	assert.Empty(t, buf.String())
}
