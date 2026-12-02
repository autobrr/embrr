// Package http is the HTTP API of docs/protocol.md and the server of the web client.
package http

import (
	"context"
	"io/fs"
	stdlog "log"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/autobrr/embrr/internal/buildinfo"
	"github.com/autobrr/embrr/internal/config"
	"github.com/autobrr/embrr/web"

	"github.com/go-chi/chi/v5"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

const maxHeaderBytes = 16 << 10

// serverStore is the part of a store the server uses.
type serverStore interface {
	secretStore
	storePinger
}

type Server struct {
	log zerolog.Logger
	cfg *config.Config

	httpServer *http.Server
	listener   net.Listener

	trustedProxies []netip.Prefix

	healthHandler *healthHandler
	secretHandler *secretHandler
	rateLimiter   *rateLimiter
	webHandler    *webHandler
	clientConfig  clientConfig
}

func NewServer(log zerolog.Logger, cfg *config.Config, store serverStore) (*Server, error) {
	return newServer(log, cfg, store, web.DistDirFS)
}

func newServer(log zerolog.Logger, cfg *config.Config, store serverStore, build fs.FS) (*Server, error) {
	clientCfg := newClientConfig(cfg)

	trustedProxies, err := cfg.Http.ParseTrustedProxies()
	if err != nil {
		return nil, err
	}

	webHandler, err := newWebHandler(log, cfg.Http.BaseURL, build, clientCfg)
	if err != nil {
		return nil, err
	}

	s := &Server{
		log:            log.With().Str("module", "http").Logger(),
		cfg:            cfg,
		trustedProxies: trustedProxies,
		healthHandler:  newHealthHandler(store),
		secretHandler:  newSecretHandler(log, cfg, store),
		webHandler:     webHandler,
		clientConfig:   clientCfg,
	}

	if perMinute := cfg.Limits.Client.RequestsPerMinute; perMinute > 0 {
		s.rateLimiter = newRateLimiter(perMinute, time.Now)
	}

	s.httpServer = &http.Server{
		Handler:           s.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		// These cover a request without a blob. An upload and a download move the deadlines of their
		// connection as their bytes move, see pace.
		ReadTimeout:    30 * time.Second,
		WriteTimeout:   time.Minute,
		IdleTimeout:    2 * time.Minute,
		MaxHeaderBytes: maxHeaderBytes,
		ErrorLog:       stdlog.New(serverErrorWriter{log: s.log}, "", 0),
	}

	return s, nil
}

// Listen binds the configured address. It returns before serving, so a taken port fails startup.
func (s *Server) Listen() error {
	addr := net.JoinHostPort(s.cfg.Http.Host, strconv.Itoa(s.cfg.Http.Port))

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return errors.Wrapf(err, "could not listen on %s", addr)
	}

	s.listener = newLimitListener(listener, s.cfg.Http.MaxConnections)

	s.log.Info().Str("url", "http://"+listener.Addr().String()+s.cfg.Http.BaseURL).Msg("http server listening")

	return nil
}

// Serve blocks until Shutdown. It requires a prior Listen.
func (s *Server) Serve() error {
	if err := s.httpServer.Serve(s.listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}

// FailReadiness makes readiness answer 503 from now on, so a load balancer stops sending requests.
// The server goes on serving the requests that still come in.
func (s *Server) FailReadiness() {
	s.healthHandler.stopping.Store(true)
}

// Shutdown fails readiness, waits for requests in flight until ctx ends, then closes the
// connections still open. A download cut off here is a lost secret, since the store has already
// deleted it.
func (s *Server) Shutdown(ctx context.Context) error {
	s.FailReadiness()

	if err := s.httpServer.Shutdown(ctx); err != nil {
		_ = s.httpServer.Close()

		return errors.Wrap(err, "could not shut down http server gracefully")
	}

	return nil
}

func (s *Server) Handler() http.Handler {
	r := chi.NewRouter()

	r.Use(resolveClient(s.trustedProxies))
	r.Use(assignRequestID(s.log))
	r.Use(accessLog(s.log))
	r.Use(recoverer(s.log))
	r.Use(securityHeaders)

	apiRouter := chi.NewRouter()
	apiRouter.Use(apiHeaders)
	apiRouter.NotFound(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "not found")
	})
	apiRouter.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	})

	apiRouter.Route("/healthz", s.healthHandler.Routes)
	apiRouter.Route("/v1", func(r chi.Router) {
		if s.rateLimiter != nil {
			r.Use(s.rateLimiter.limitRate)
		}

		r.Get("/config", s.getConfig)
		r.Route("/secrets", s.secretHandler.Routes)
	})

	baseURL := s.cfg.Http.BaseURL

	r.Route(baseURL, func(r chi.Router) {
		r.Mount("/api", apiRouter)
		s.webHandler.Routes(r)
	})

	if baseURL != "/" {
		// The base URL ends with a slash, and chi mounts such a pattern on the paths below it only.
		withoutSlash := strings.TrimSuffix(baseURL, "/")
		r.Get(withoutSlash, redirectToBaseURL(baseURL))
		r.Head(withoutSlash, redirectToBaseURL(baseURL))
	}

	return r
}

func (s *Server) getConfig(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.clientConfig)
}

// clientConfig is what a client needs before it uploads. GET /api/v1/config answers with it, and
// the index page carries the same JSON, so the web client needs no request to start.
type clientConfig struct {
	Version       string    `json:"version"`
	MaxSecretSize int64     `json:"maxSecretSize"`
	TTL           ttlConfig `json:"ttl"`
}

// ttlConfig is in seconds.
type ttlConfig struct {
	Min     int64 `json:"min"`
	Default int64 `json:"default"`
	Max     int64 `json:"max"`
}

func newClientConfig(cfg *config.Config) clientConfig {
	return clientConfig{
		Version:       buildinfo.Version,
		MaxSecretSize: int64(cfg.Limits.MaxSecretSize),
		TTL: ttlConfig{
			Min:     int64(config.MinTTL / time.Second),
			Default: int64(cfg.Limits.DefaultTTL / time.Second),
			Max:     int64(cfg.Limits.MaxTTL / time.Second),
		},
	}
}

// serverErrorWriter takes the lines net/http logs on its own, like a failed accept or a superfluous
// WriteHeader, which would otherwise go to the standard logger: unstructured and past the log file.
// None of them holds a request's path, headers or body.
type serverErrorWriter struct {
	log zerolog.Logger
}

func (w serverErrorWriter) Write(p []byte) (int, error) {
	w.log.Error().Str("error", strings.TrimSpace(string(p))).Msg("http server error")

	return len(p), nil
}

// redirectToBaseURL sends a request for the base URL without its trailing slash to the base URL.
func redirectToBaseURL(baseURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		target := url.URL{Path: baseURL, RawQuery: r.URL.RawQuery}

		http.Redirect(w, r, target.String(), http.StatusMovedPermanently)
	}
}
