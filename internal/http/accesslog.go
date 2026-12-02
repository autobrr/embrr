package http

import (
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/rs/zerolog"
)

// accessLog logs each request once, when it is done, at info, and a health check at debug so a
// probe every few seconds does not bury the rest. It logs the route pattern in place of the path,
// since the path of a secret holds its id, and never the query, a header or a body: the access
// token travels in a header.
func accessLog(log zerolog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := chimw.NewWrapResponseWriter(w, r.ProtoMajor)

			// Content-Length is what the client claims; this is what the server read.
			body := &countingBody{ReadCloser: r.Body}
			if r.Body != nil && r.Body != http.NoBody {
				r.Body = body
			}

			// Deferred, so a request the server aborts with http.ErrAbortHandler is logged too.
			defer func() {
				route := chi.RouteContext(r.Context()).RoutePattern()

				event := log.Info()
				if isHealthCheck(route) {
					event = log.Debug()
				}

				// A handler that writes nothing answers 200.
				status := ww.Status()
				if status == 0 {
					status = http.StatusOK
				}

				event.
					Str("request_id", requestID(r)).
					Str("method", r.Method).
					Str("route", route).
					Int("status", status).
					Int64("bytes_in", body.n).
					Int("bytes_out", ww.BytesWritten()).
					Dur("duration", time.Since(start)).
					Str("client", clientAddr(r).String()).
					Msg("http request")
			}()

			next.ServeHTTP(ww, r)
		})
	}
}

func isHealthCheck(route string) bool {
	return strings.Contains(route, "/api/healthz/")
}

type countingBody struct {
	io.ReadCloser
	n int64
}

func (b *countingBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	b.n += int64(n)

	return n, err
}
