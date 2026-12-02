package http

import (
	"encoding/json/v2"
	"net/http"
	"runtime/debug"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog"
)

// webCSP is the policy of the web client. Scripts and styles come from the build only, which
// rules out inline ones; the config block in the index page is application/json, which is data
// and not a script to CSP. blob: is for showing a decrypted file in the page: images, media and
// a PDF in a frame, which Chromium's viewer loads as a plugin, hence object-src too.
const webCSP = "default-src 'self'; " +
	"script-src 'self'; " +
	"style-src 'self'; " +
	"img-src 'self' blob: data:; " +
	"media-src 'self' blob:; " +
	"frame-src blob:; " +
	"object-src blob:; " +
	"connect-src 'self'; " +
	"base-uri 'self'; " +
	"form-action 'self'; " +
	"frame-ancestors 'none'"

// apiCSP keeps a browser from doing anything with an API response it is pointed at, like a blob
// opened directly.
const apiCSP = "default-src 'none'; frame-ancestors 'none'; sandbox"

// permissionsPolicy turns off the browser features the web client does not use. It writes to the
// clipboard and opens the share sheet, and a video it shows may go full screen.
const permissionsPolicy = "accelerometer=(), " +
	"autoplay=(), " +
	"browsing-topics=(), " +
	"camera=(), " +
	"clipboard-read=(), " +
	"clipboard-write=(self), " +
	"display-capture=(), " +
	"encrypted-media=(), " +
	"fullscreen=(self), " +
	"geolocation=(), " +
	"gyroscope=(), " +
	"hid=(), " +
	"idle-detection=(), " +
	"magnetometer=(), " +
	"microphone=(), " +
	"midi=(), " +
	"payment=(), " +
	"picture-in-picture=(), " +
	"publickey-credentials-get=(), " +
	"screen-wake-lock=(), " +
	"serial=(), " +
	"usb=(), " +
	"web-share=(self), " +
	"xr-spatial-tracking=()"

// hsts has no includeSubDomains, since embrr may share its host name with apps it knows nothing of.
const hsts = "max-age=31536000"

// securityHeaders applies to every response. no-referrer keeps the path of a share link from
// leaking to other sites. The cross-origin policies keep other sites from holding a window on embrr
// or loading its responses. Strict-Transport-Security goes out only over HTTPS, where a browser
// takes it, so a server tried out on plain HTTP does not lock its host name to HTTPS.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Content-Security-Policy", webCSP)
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Permissions-Policy", permissionsPolicy)

		if isHTTPS(r) {
			h.Set("Strict-Transport-Security", hsts)
		}

		next.ServeHTTP(w, r)
	})
}

// apiHeaders keeps API responses, a blob above all, out of every cache and every search index.
func apiHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("Content-Security-Policy", apiCSP)
		h.Set("X-Robots-Tag", "noindex")

		next.ServeHTTP(w, r)
	})
}

func recoverer(log zerolog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				rec := recover()
				if rec == nil {
					return
				}

				// The server aborts the response on this value, which is not a crash.
				if rec == http.ErrAbortHandler {
					panic(rec)
				}

				// The route pattern, as in the access log, since the path of a secret holds its id.
				log.Error().
					Interface("panic", rec).
					Bytes("stack", debug.Stack()).
					Str("request_id", requestID(r)).
					Str("route", chi.RouteContext(r.Context()).RoutePattern()).
					Msg("http handler panicked")

				writeError(w, http.StatusInternalServerError, "internal server error")
			}()

			next.ServeHTTP(w, r)
		})
	}
}

type errorResponse struct {
	Error string `json:"error"`
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(append(data, '\n'))
}
