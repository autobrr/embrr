// Package application wires the server together and runs it until it is told to stop.
package application

import (
	"context"
	"time"

	"github.com/autobrr/embrr/internal/buildinfo"
	"github.com/autobrr/embrr/internal/config"
	"github.com/autobrr/embrr/internal/http"
	"github.com/autobrr/embrr/internal/logger"
	"github.com/autobrr/embrr/internal/store"
	"github.com/autobrr/embrr/internal/store/memory"
	"github.com/autobrr/embrr/internal/store/redis"

	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

type App struct {
	log      zerolog.Logger
	cfg      *config.Config
	closeLog func() error
}

func New(cfg *config.Config) *App {
	log, closeLog := logger.New(cfg.Logs)

	return &App{
		log:      log,
		cfg:      cfg,
		closeLog: closeLog,
	}
}

// Run starts the server and blocks until ctx ends or the server fails, then shuts it down.
// Cancelling ctx is a clean shutdown and returns nil.
func (app *App) Run(ctx context.Context) error {
	defer func() {
		if err := app.closeLog(); err != nil {
			app.log.Error().Err(err).Msg("could not close log file")
		}
	}()

	app.log.Info().
		Str("version", buildinfo.Version).
		Str("commit", buildinfo.Commit).
		Str("build_date", buildinfo.Date).
		Str("storage", string(app.cfg.Storage.Type)).
		Msg("starting embrr")

	st, err := openStore(ctx, app.log, app.cfg.Storage, int64(app.cfg.Limits.MaxSecretSize))
	if err != nil {
		return err
	}

	defer func() {
		if err := st.Close(); err != nil {
			app.log.Error().Err(err).Msg("could not close store")
		}
	}()

	srv, err := http.NewServer(app.log, app.cfg, st)
	if err != nil {
		return errors.Wrap(err, "could not create http server")
	}

	if err := srv.Listen(); err != nil {
		return err
	}

	serveErr := make(chan error, 1)
	go func() {
		serveErr <- srv.Serve()
	}()

	select {
	case <-ctx.Done():
	case err := <-serveErr:
		if err != nil {
			return errors.Wrap(err, "http server stopped")
		}
	}

	app.log.Info().Msg("shutting down")

	srv.FailReadiness()

	// The server keeps serving while a load balancer sees readiness fail. A second stop signal ends
	// the process, wait or not.
	if delay := app.cfg.Http.ShutdownDelay; delay > 0 {
		app.log.Info().Dur("delay", delay).Msg("failing readiness before shutdown")
		time.Sleep(delay)
	}

	// An upload or a download that takes longer than this is cut off. A cut download is a lost
	// secret, since the store deletes a secret before the server sends it.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), app.cfg.Http.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		app.log.Error().Err(err).Msg("could not shut down http server")
	}

	return nil
}

func openStore(ctx context.Context, log zerolog.Logger, cfg config.Storage, maxSecretSize int64) (store.Store, error) {
	switch cfg.Type {
	case config.StorageTypeMemory:
		return memory.New(log, int64(cfg.Memory.MaxSize)), nil

	case config.StorageTypeRedis:
		connectCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()

		st, err := redis.New(connectCtx, log, cfg.Redis.URL, cfg.Redis.KeyPrefix, maxSecretSize)
		if err != nil {
			return nil, errors.Wrap(err, "could not open redis store")
		}

		return st, nil
	}

	return nil, errors.Errorf("unknown storage type: %s", cfg.Type)
}
