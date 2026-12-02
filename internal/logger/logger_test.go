package logger

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/autobrr/embrr/internal/config"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetLevel(t *testing.T) {
	defer zerolog.SetGlobalLevel(zerolog.TraceLevel)

	SetLevel("DEBUG")
	assert.Equal(t, zerolog.DebugLevel, zerolog.GlobalLevel())

	SetLevel("nonsense")
	assert.Equal(t, zerolog.InfoLevel, zerolog.GlobalLevel())
}

func TestNew_File(t *testing.T) {
	defer zerolog.SetGlobalLevel(zerolog.TraceLevel)

	dir := filepath.Join(t.TempDir(), "logs")

	log, closeFile := New(config.Logs{Level: "info", Path: dir, MaxSize: 1, MaxBackups: 1})
	log.Info().Msg("hello")
	require.NoError(t, closeFile())

	data, err := os.ReadFile(filepath.Join(dir, "embrr.log"))
	require.NoError(t, err)
	assert.Contains(t, string(data), "hello")
}
