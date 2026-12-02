package http

import (
	"context"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/go-chi/chi/v5"
)

const readinessTimeout = 3 * time.Second

type storePinger interface {
	Ping(ctx context.Context) error
}

type healthHandler struct {
	store storePinger

	// stopping fails readiness from the stop signal on, while the server still serves.
	stopping atomic.Bool
}

func newHealthHandler(store storePinger) *healthHandler {
	return &healthHandler{store: store}
}

func (h *healthHandler) Routes(r chi.Router) {
	r.Get("/liveness", h.liveness)
	r.Get("/readiness", h.readiness)
}

func (h *healthHandler) liveness(w http.ResponseWriter, r *http.Request) {
	writePlainText(w, http.StatusOK, "OK")
}

func (h *healthHandler) readiness(w http.ResponseWriter, r *http.Request) {
	if h.stopping.Load() {
		writePlainText(w, http.StatusServiceUnavailable, "shutting down")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), readinessTimeout)
	defer cancel()

	if err := h.store.Ping(ctx); err != nil {
		writePlainText(w, http.StatusServiceUnavailable, "store unavailable")
		return
	}

	writePlainText(w, http.StatusOK, "OK")
}

func writePlainText(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}
