package config

import (
	"fmt"
	"maps"
	"net/netip"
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
shutdownDelay = "5s"
shutdownTimeout = "2m"
maxConnections = 100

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

[limits.client]
requestsPerMinute = 30
maxTransfers = 2
`)

	cfg, err := New(path)
	require.NoError(t, err)

	assert.Equal(t, &Config{
		Http: Http{
			Host:            "0.0.0.0",
			Port:            8080,
			BaseURL:         "/embrr/",
			TrustedProxies:  DefaultConfig().Http.TrustedProxies,
			ShutdownDelay:   5 * time.Second,
			ShutdownTimeout: 2 * time.Minute,
			MaxConnections:  100,
		},
		Logs: Logs{Level: "debug", Path: filepath.Join(filepath.Dir(path), "logs"), MaxSize: 50, MaxBackups: 3},
		Storage: Storage{
			Type:   StorageTypeRedis,
			Memory: StorageMemory{MaxSize: 1 << 30},
			Redis:  StorageRedis{URL: "redis://localhost:6379/0", KeyPrefix: "x:"},
		},
		Limits: Limits{
			MaxSecretSize: 10_000_000,
			DefaultTTL:    time.Hour,
			MaxTTL:        48 * time.Hour,
			MaxInFlight:   80_000_000,
			Client:        ClientLimits{RequestsPerMinute: 30, MaxStored: 40_000_000, MaxTransfers: 2},
		},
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
	t.Setenv("EMBRR__HTTP_TRUSTED_PROXIES", "10.0.0.1, 192.168.0.0/16")
	t.Setenv("EMBRR__HTTP_SHUTDOWN_DELAY", "10s")
	t.Setenv("EMBRR__HTTP_SHUTDOWN_TIMEOUT", "1m")
	t.Setenv("EMBRR__LIMITS_CLIENT_REQUESTS_PER_MINUTE", "0")
	t.Setenv("EMBRR__LIMITS_CLIENT_MAX_TRANSFERS", "0")
	t.Setenv("EMBRR__LIMITS_MAX_IN_FLIGHT", "3MiB")
	t.Setenv("EMBRR__LIMITS_CLIENT_MAX_STORED", "0")
	t.Setenv("EMBRR__HTTP_MAX_CONNECTIONS", "0")

	cfg, err := New(path)
	require.NoError(t, err)

	assert.Equal(t, 9100, cfg.Http.Port, "env wins over the file")
	assert.Equal(t, "/a/b/", cfg.Http.BaseURL)
	assert.Equal(t, StorageTypeRedis, cfg.Storage.Type)
	assert.Equal(t, "rediss://:pw@redis:6380/1", cfg.Storage.Redis.URL)
	assert.EqualValues(t, 1<<20, cfg.Limits.MaxSecretSize)
	assert.Equal(t, 30*time.Minute, cfg.Limits.DefaultTTL)
	assert.EqualValues(t, 2048, cfg.Storage.Memory.MaxSize)
	assert.Equal(t, []string{"10.0.0.1", " 192.168.0.0/16"}, cfg.Http.TrustedProxies, "a list replaces the default")
	assert.Equal(t, 10*time.Second, cfg.Http.ShutdownDelay)
	assert.Equal(t, time.Minute, cfg.Http.ShutdownTimeout)
	assert.Equal(t, 0, cfg.Limits.Client.RequestsPerMinute, "0 turns a client limit off")
	assert.Equal(t, 0, cfg.Limits.Client.MaxTransfers)
	assert.EqualValues(t, 3<<20, cfg.Limits.MaxInFlight)
	assert.EqualValues(t, 0, cfg.Limits.Client.MaxStored, "0 turns it off, and is not replaced by the default")
	assert.Equal(t, 0, cfg.Http.MaxConnections)
}

func TestNew_LimitsFollowMaxSecretSize(t *testing.T) {
	cfg, err := New("")
	require.NoError(t, err)
	assert.EqualValues(t, 8*26<<20, cfg.Limits.MaxInFlight)
	assert.EqualValues(t, 4*26<<20, cfg.Limits.Client.MaxStored)

	cfg, err = New(writeConfig(t, "[storage.memory]\nmaxSize = \"2GiB\"\n[limits]\nmaxSecretSize = \"1GiB\"\n"))
	require.NoError(t, err, "changing only maxSecretSize leaves a valid config")
	assert.EqualValues(t, 8<<30, cfg.Limits.MaxInFlight)
	assert.EqualValues(t, 4<<30, cfg.Limits.Client.MaxStored)

	t.Setenv("EMBRR__LIMITS_MAX_SECRET_SIZE", "100MiB")
	t.Setenv("EMBRR__STORAGE_MEMORY_MAX_SIZE", "1GiB")

	cfg, err = New("../../config.toml")
	require.NoError(t, err, "the example config with only maxSecretSize changed is valid")
	assert.EqualValues(t, 400<<20, cfg.Limits.Client.MaxStored)

	t.Setenv("EMBRR__LIMITS_MAX_SECRET_SIZE", "1MiB")
	t.Setenv("EMBRR__STORAGE_MEMORY_MAX_SIZE", "")

	cfg, err = New(writeConfig(t, "[limits]\nmaxInFlight = \"5MiB\"\n[limits.client]\nmaxStored = \"3MiB\"\n"))
	require.NoError(t, err)
	assert.EqualValues(t, 5<<20, cfg.Limits.MaxInFlight, "a value that is set stays")
	assert.EqualValues(t, 3<<20, cfg.Limits.Client.MaxStored)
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
		{name: "bad_trusted_proxy", content: "[http]\ntrustedProxies = [\"proxy.local\"]\n"},
		{name: "trust_everyone", content: "[http]\ntrustedProxies = [\"0.0.0.0/0\"]\n"},
		{name: "negative_max_connections", content: "[http]\nmaxConnections = -1\n"},
		{name: "negative_shutdown_delay", content: "[http]\nshutdownDelay = \"-1s\"\n"},
		{name: "short_shutdown_timeout", content: "[http]\nshutdownTimeout = \"500ms\"\n"},
		{name: "zero_shutdown_timeout", content: "[http]\nshutdownTimeout = \"0s\"\n"},
		{name: "bad_shutdown_timeout", content: "[http]\nshutdownTimeout = \"soon\"\n"},
		{name: "bad_toml", content: "[http\n"},
		{name: "unknown_log_level", content: "[logs]\nlevel = \"verbose\"\n"},
		{name: "in_flight_below_secret", content: "[limits]\nmaxInFlight = \"1MiB\"\n"},
		{name: "zero_in_flight", content: "[limits]\nmaxInFlight = 0\n"},
		{name: "stored_below_secret", content: "[limits.client]\nmaxStored = \"1MiB\"\n"},
		{name: "negative_stored", content: "[limits.client]\nmaxStored = -1\n"},
		{name: "negative_in_flight", content: "[limits]\nmaxInFlight = -1\n"},
		{name: "negative_max_transfers", content: "[limits.client]\nmaxTransfers = -1\n"},
		{name: "negative_requests_per_minute", content: "[limits.client]\nrequestsPerMinute = -1\n"},
		{name: "secret_below_min_blob", content: "[limits]\nmaxSecretSize = 29\n"},
		{name: "secret_above_redis_string", content: "[storage]\ntype = \"redis\"\n[storage.redis]\nurl = \"redis://localhost\"\n[limits]\nmaxSecretSize = \"512MiB\"\n"},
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

func TestNew_RedisSecretSize(t *testing.T) {
	cfg, err := New(writeConfig(t, fmt.Sprintf("[storage]\ntype = \"redis\"\n[storage.redis]\nurl = \"redis://localhost\"\n[limits]\nmaxSecretSize = %d\n", MaxRedisSecretSize)))
	require.NoError(t, err)
	assert.EqualValues(t, MaxRedisSecretSize, cfg.Limits.MaxSecretSize)
}

func TestConfig_SetLogLevel(t *testing.T) {
	cfg := DefaultConfig()

	require.NoError(t, cfg.SetLogLevel("DEBUG"))
	assert.Equal(t, "DEBUG", cfg.Logs.Level)

	assert.Error(t, cfg.SetLogLevel("verbose"))
	assert.Equal(t, "DEBUG", cfg.Logs.Level, "an unknown level changes nothing")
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

func TestNew_TrustedProxies(t *testing.T) {
	t.Run("default", func(t *testing.T) {
		cfg, err := New("")
		require.NoError(t, err)

		prefixes, err := cfg.Http.ParseTrustedProxies()
		require.NoError(t, err)

		trusted := func(addr string) bool {
			return slices.ContainsFunc(prefixes, func(p netip.Prefix) bool { return p.Contains(netip.MustParseAddr(addr)) })
		}

		for _, addr := range []string{"127.0.0.1", "::1", "10.1.2.3", "172.18.0.2", "192.168.1.10", "fd7a:115c:a1e0::1"} {
			assert.Truef(t, trusted(addr), "%s is trusted", addr)
		}

		for _, addr := range []string{"203.0.113.7", "100.64.0.1", "2001:db8::1"} {
			assert.Falsef(t, trusted(addr), "%s is not trusted", addr)
		}
	})

	t.Run("a list in the file replaces the default", func(t *testing.T) {
		cfg, err := New(writeConfig(t, "[http]\ntrustedProxies = [\"172.18.0.2\"]\n"))
		require.NoError(t, err)

		assert.Equal(t, []string{"172.18.0.2"}, cfg.Http.TrustedProxies)
	})

	t.Run("an empty list in the file trusts no proxy", func(t *testing.T) {
		cfg, err := New(writeConfig(t, "[http]\ntrustedProxies = []\n"))
		require.NoError(t, err)

		assert.Empty(t, cfg.Http.TrustedProxies)
	})
}

func TestHttp_ParseTrustedProxies(t *testing.T) {
	tests := []struct {
		name    string
		entries []string
		want    []netip.Prefix
		wantErr string
	}{
		{name: "addresses", entries: []string{"10.0.0.1", "::1"}, want: []netip.Prefix{netip.MustParsePrefix("10.0.0.1/32"), netip.MustParsePrefix("::1/128")}},
		{name: "ranges", entries: []string{" 172.16.0.0/12 ", "fc00::/7", ""}, want: []netip.Prefix{netip.MustParsePrefix("172.16.0.0/12"), netip.MustParsePrefix("fc00::/7")}},
		{name: "ipv4-mapped", entries: []string{"::ffff:10.0.0.1", "::ffff:10.0.0.0/104"}, want: []netip.Prefix{netip.MustParsePrefix("10.0.0.1/32"), netip.MustParsePrefix("10.0.0.0/8")}},
		{name: "ipv4-mapped wider than ipv4", entries: []string{"::ffff:0.0.0.0/64"}, wantErr: "wider than the IPv4 space"},
		{name: "host bits", entries: []string{"192.168.1.5/24"}, wantErr: "did you mean 192.168.1.0/24"},
		{name: "every ipv4 address", entries: []string{"0.0.0.0/0"}, wantErr: "any client"},
		{name: "every ipv6 address", entries: []string{"::/0"}, wantErr: "any client"},
		{name: "zone", entries: []string{"fe80::1%eth0"}, wantErr: "zones"},
		{name: "hostname", entries: []string{"proxy.local"}, wantErr: "proxy.local"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Http{TrustedProxies: tt.entries}.ParseTrustedProxies()
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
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
