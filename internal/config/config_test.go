package config

import (
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeConfig(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "config.toml")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	return path
}

func TestNew_Defaults(t *testing.T) {
	cfg, err := New("")
	require.NoError(t, err)

	assert.Equal(t, DefaultConfig(), cfg)
	assert.EqualValues(t, 26<<20, cfg.Limits.MaxSecretSize)
	assert.EqualValues(t, 27262976, cfg.Limits.MaxSecretSize, "the size docs/protocol.md shows")
	assert.EqualValues(t, 512<<20, cfg.Storage.Memory.MaxSize)
}

func TestNew_File(t *testing.T) {
	path := writeConfig(t, `
[http]
host = "0.0.0.0"
port = 8080
baseUrl = "embrr"

[logs]
level = "debug"
path = "logs"

[storage]
type = "redis"

[storage.memory]
maxSize = 1073741824

[storage.redis]
url = "redis://localhost:6379/0"
keyPrefix = "x:"

[limits]
maxSecretSize = "10MB"
defaultTTL = "1h"
maxTTL = "48h"
`)

	cfg, err := New(path)
	require.NoError(t, err)

	assert.Equal(t, &Config{
		Http: Http{Host: "0.0.0.0", Port: 8080, BaseURL: "/embrr/"},
		Logs: Logs{Level: "debug", Path: filepath.Join(filepath.Dir(path), "logs"), MaxSize: 50, MaxBackups: 3},
		Storage: Storage{
			Type:   StorageTypeRedis,
			Memory: StorageMemory{MaxSize: 1 << 30},
			Redis:  StorageRedis{URL: "redis://localhost:6379/0", KeyPrefix: "x:"},
		},
		Limits: Limits{MaxSecretSize: 10_000_000, DefaultTTL: time.Hour, MaxTTL: 48 * time.Hour},
	}, cfg)
}

func TestNew_Directory(t *testing.T) {
	dir := t.TempDir()

	cfg, err := New(dir)
	require.NoError(t, err, "a directory without config.toml means defaults")
	assert.Equal(t, 7478, cfg.Http.Port)

	require.NoError(t, os.WriteFile(filepath.Join(dir, "config.toml"), []byte("[http]\nport = 9000\n"), 0o600))

	cfg, err = New(dir)
	require.NoError(t, err)
	assert.Equal(t, 9000, cfg.Http.Port)
}

func TestNew_Env(t *testing.T) {
	path := writeConfig(t, "[http]\nport = 9000\n")

	secretFile := filepath.Join(t.TempDir(), "redis-url")
	require.NoError(t, os.WriteFile(secretFile, []byte("rediss://:pw@redis:6380/1\n"), 0o600))

	t.Setenv("EMBRR__HTTP_PORT", "9100")
	t.Setenv("EMBRR__HTTP_BASE_URL", "/a/b")
	t.Setenv("EMBRR__STORAGE_TYPE", "redis")
	t.Setenv("EMBRR__STORAGE_REDIS_URL_FILE", secretFile)
	t.Setenv("EMBRR__LIMITS_MAX_SECRET_SIZE", "1MiB")
	t.Setenv("EMBRR__LIMITS_DEFAULT_TTL", "30m")
	t.Setenv("EMBRR__STORAGE_MEMORY_MAX_SIZE", "2048")

	cfg, err := New(path)
	require.NoError(t, err)

	assert.Equal(t, 9100, cfg.Http.Port, "env wins over the file")
	assert.Equal(t, "/a/b/", cfg.Http.BaseURL)
	assert.Equal(t, StorageTypeRedis, cfg.Storage.Type)
	assert.Equal(t, "rediss://:pw@redis:6380/1", cfg.Storage.Redis.URL)
	assert.EqualValues(t, 1<<20, cfg.Limits.MaxSecretSize)
	assert.Equal(t, 30*time.Minute, cfg.Limits.DefaultTTL)
	assert.EqualValues(t, 2048, cfg.Storage.Memory.MaxSize)
}

func TestNew_Invalid(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{name: "default_over_max", content: "[limits]\ndefaultTTL = \"200h\"\n"},
		{name: "ttl_below_min", content: "[limits]\ndefaultTTL = \"30s\"\n"},
		{name: "max_below_min", content: "[limits]\nmaxTTL = \"30s\"\ndefaultTTL = \"30s\"\n"},
		{name: "fractional_ttl", content: "[limits]\ndefaultTTL = \"90.5s\"\n"},
		{name: "zero_size", content: "[limits]\nmaxSecretSize = 0\n"},
		{name: "bad_size", content: "[limits]\nmaxSecretSize = \"lots\"\n"},
		{name: "memory_below_secret", content: "[storage.memory]\nmaxSize = \"1MiB\"\n"},
		{name: "redis_without_url", content: "[storage]\ntype = \"redis\"\n"},
		{name: "unknown_storage", content: "[storage]\ntype = \"disk\"\n"},
		{name: "bad_base_url", content: "[http]\nbaseUrl = \"/a b/\"\n"},
		{name: "dotdot_base_url", content: "[http]\nbaseUrl = \"/../\"\n"},
		{name: "bad_port", content: "[http]\nport = 0\n"},
		{name: "bad_toml", content: "[http\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := New(writeConfig(t, tt.content))
			assert.Error(t, err)
		})
	}

	_, err := New(filepath.Join(t.TempDir(), "missing.toml"))
	assert.Error(t, err, "missing file")

	yaml := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(yaml, []byte("http:\n"), 0o600))
	_, err = New(yaml)
	assert.Error(t, err, "only toml")
}

func Test_normalizeBaseURL(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{in: "", want: "/"},
		{in: "/", want: "/"},
		{in: "embrr", want: "/embrr/"},
		{in: "/embrr", want: "/embrr/"},
		{in: "/embrr/", want: "/embrr/"},
		{in: " /a/b.c~d-e_f/ ", want: "/a/b.c~d-e_f/"},
	}
	for _, tt := range tests {
		got, err := normalizeBaseURL(tt.in)
		require.NoError(t, err)
		assert.Equalf(t, tt.want, got, "normalizeBaseURL(%q)", tt.in)
	}
}

// configKeys returns the dotted koanf key of every leaf field below typ.
func configKeys(prefix string, typ reflect.Type) []string {
	var keys []string

	for field := range typ.Fields() {
		name, ok := field.Tag.Lookup("koanf")
		if !ok {
			continue
		}

		key := name
		if prefix != "" {
			key = prefix + "." + name
		}

		if field.Type.Kind() == reflect.Struct && field.Type != reflect.TypeFor[time.Duration]() {
			keys = append(keys, configKeys(key, field.Type)...)
			continue
		}

		keys = append(keys, key)
	}

	return keys
}

func Test_envVars(t *testing.T) {
	keys := configKeys("", reflect.TypeFor[Config]())
	assert.ElementsMatch(t, keys, slices.Collect(maps.Keys(envVars)), "every config key has an env var")

	names := make(map[string]string)
	for key, list := range envVars {
		assert.NotEmptyf(t, list, "%s has no env var", key)

		for _, name := range list {
			other, ok := names[name]
			assert.Falsef(t, ok, "%s is set for %s and %s", name, key, other)
			names[name] = key
		}
	}

	for name, key := range names {
		other, ok := names[name+"_FILE"]
		assert.Falsef(t, ok, "%s_FILE would read %s from a file and also set %s", name, key, other)
	}
}

func TestNew_ExampleConfig(t *testing.T) {
	cfg, err := New("../../config.toml")
	require.NoError(t, err)

	assert.Equal(t, DefaultConfig().Storage, cfg.Storage, "config.toml shows the defaults")
	assert.Equal(t, DefaultConfig().Limits, cfg.Limits, "config.toml shows the defaults")
	assert.Equal(t, DefaultConfig().Http, cfg.Http, "config.toml shows the defaults")
	assert.Equal(t, 50, cfg.Logs.MaxSize)
}
