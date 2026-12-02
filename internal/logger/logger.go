// Package logger builds the server logger.
package logger

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/autobrr/embrr/internal/config"

	"github.com/DeRuina/timberjack"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/pkgerrors"
	"golang.org/x/term"
)

// New builds the server logger. It writes to stderr, and to embrr.log in cfg.Path when that is
// set. A log file that cannot be opened is logged and left out. closeFile releases the log file.
func New(cfg config.Logs) (log zerolog.Logger, closeFile func() error) {
	zerolog.TimeFieldFormat = time.RFC3339
	zerolog.ErrorStackMarshaler = pkgerrors.MarshalStack

	SetLevel(cfg.Level)

	writers := []io.Writer{consoleWriter()}

	closeFile = func() error { return nil }

	var fileErr error
	if cfg.Path != "" {
		file, err := openLogFile(cfg)
		if err != nil {
			fileErr = err
		} else {
			writers = append(writers, file)
			closeFile = file.Close
		}
	}

	// zerolog's fan-out keeps writing past a failed writer, io.MultiWriter stops at the first.
	log = zerolog.New(zerolog.MultiLevelWriter(writers...)).With().Timestamp().Logger()

	if fileErr != nil {
		log.Error().Err(fileErr).Str("path", cfg.Path).Msg("could not open log file")
	}

	return log, closeFile
}

// SetLevel sets zerolog's global level, which every logger derived from the server logger shares.
// An unknown level means info.
func SetLevel(level string) {
	lvl, err := zerolog.ParseLevel(strings.ToLower(level))
	if err != nil || lvl == zerolog.NoLevel {
		lvl = zerolog.InfoLevel
	}

	zerolog.SetGlobalLevel(lvl)
}

// openLogFile returns the rotating log file. timberjack opens the file on the first write, so it
// is opened once here to report a path that cannot be written at startup instead of on every line.
func openLogFile(cfg config.Logs) (*timberjack.Logger, error) {
	path := filepath.Join(cfg.Path, "embrr.log")

	if err := os.MkdirAll(cfg.Path, 0o755); err != nil {
		return nil, err
	}

	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o640)
	if err != nil {
		return nil, err
	}

	if err := f.Close(); err != nil {
		return nil, err
	}

	return &timberjack.Logger{
		Filename:    path,
		MaxSize:     cfg.MaxSize,
		MaxBackups:  cfg.MaxBackups,
		Compression: "gzip",
	}, nil
}

func consoleWriter() io.Writer {
	if term.IsTerminal(int(os.Stderr.Fd())) {
		return zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339}
	}

	return os.Stderr
}
