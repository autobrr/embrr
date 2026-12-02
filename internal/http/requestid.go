package http

import (
	"context"
	"net/http"
	"regexp"
	"uuid"

	"github.com/rs/zerolog"
)

const headerRequestID = "X-Request-Id"

// rxpRequestID matches an inbound request id the server takes on: short, and of characters that
// read the same in a log line and a header. A proxy may pass on what the client sent, so it is
// checked like any other client input.
var rxpRequestID = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

type requestIDKey struct{}

// assignRequestID gives each request an id, in the X-Request-Id response header and in a logger in
// the request context, which zerolog.Ctx returns. It keeps the X-Request-Id of a trusted proxy, so a
// line in the proxy's log and one in embrr's share the id, and makes a new one otherwise.
func assignRequestID(log zerolog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := r.Header.Get(headerRequestID)
			if !fromTrustedProxy(r) || !rxpRequestID.MatchString(id) {
				// Version 7 starts with the time, so ids sort in the order the requests came in.
				id = uuid.NewV7().String()
			}

			w.Header().Set(headerRequestID, id)

			l := log.With().Str("request_id", id).Logger()
			ctx := context.WithValue(l.WithContext(r.Context()), requestIDKey{}, id)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// requestID returns the id assignRequestID gave r, or "" outside it.
func requestID(r *http.Request) string {
	id, _ := r.Context().Value(requestIDKey{}).(string)

	return id
}
