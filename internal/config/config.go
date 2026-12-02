package config

import (
	"io/fs"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/autobrr/embrr/pkg/secret"

	"github.com/dustin/go-humanize"
	"github.com/knadh/koanf"
	"github.com/knadh/koanf/parsers/toml"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/providers/rawbytes"
	"github.com/pkg/errors"
	"github.com/rs/zerolog/log"
)

// EnvVarPrefix starts every env var in envVars.
const EnvVarPrefix = "EMBRR__"

// MaxRedisSecretSize is the largest limits.maxSecretSize the redis store holds: a Redis string
// takes 512 MiB, less the 56 byte header the store keeps in front of the blob.
const MaxRedisSecretSize = 512<<20 - 56

// MinTTL is the shortest lifetime a secret can be given. It is fixed, since a shorter one would
// expire before a person could open the link.
const MinTTL = time.Minute

// envVars lists the env vars for each config key, without EnvVarPrefix. When more than one is set,
// the first in the list wins, so aliases go after the main name.
var envVars = map[string][]string{
	"http.host":    {"HTTP_HOST"},
	"http.port":    {"HTTP_PORT"},
	"http.baseUrl": {"HTTP_BASE_URL"},

	"http.trustedProxies":  {"HTTP_TRUSTED_PROXIES"},
	"http.shutdownDelay":   {"HTTP_SHUTDOWN_DELAY"},
	"http.shutdownTimeout": {"HTTP_SHUTDOWN_TIMEOUT"},
	"http.maxConnections":  {"HTTP_MAX_CONNECTIONS"},

	"logs.level":      {"LOGS_LEVEL"},
	"logs.path":       {"LOGS_PATH"},
	"logs.maxSize":    {"LOGS_MAX_SIZE"},
	"logs.maxBackups": {"LOGS_MAX_BACKUPS"},

	"storage.type":            {"STORAGE_TYPE"},
	"storage.memory.maxSize":  {"STORAGE_MEMORY_MAX_SIZE"},
	"storage.redis.url":       {"STORAGE_REDIS_URL"},
	"storage.redis.keyPrefix": {"STORAGE_REDIS_KEY_PREFIX"},

	"limits.maxSecretSize": {"LIMITS_MAX_SECRET_SIZE"},
	"limits.defaultTTL":    {"LIMITS_DEFAULT_TTL"},
	"limits.maxTTL":        {"LIMITS_MAX_TTL"},

	"limits.maxInFlight": {"LIMITS_MAX_IN_FLIGHT"},

	"limits.client.requestsPerMinute": {"LIMITS_CLIENT_REQUESTS_PER_MINUTE"},
	"limits.client.maxStored":         {"LIMITS_CLIENT_MAX_STORED"},
	"limits.client.maxTransfers":      {"LIMITS_CLIENT_MAX_TRANSFERS"},
}

// These defaults follow limits.maxSecretSize when the config does not set them, so a config that
// changes only that one stays valid.
const (
	// defaultInFlightSecrets is limits.maxInFlight in secrets of the largest size. It is twice
	// defaultMaxTransfers, so one client holds at most half of it.
	defaultInFlightSecrets = 8

	// defaultStoredSecrets is limits.client.maxStored in secrets of the largest size.
	defaultStoredSecrets = 4

	defaultMaxTransfers = 4
)

type Config struct {
	Http    Http    `koanf:"http"`
	Logs    Logs    `koanf:"logs"`
	Storage Storage `koanf:"storage"`
	Limits  Limits  `koanf:"limits"`
}

type Http struct {
	Host string `koanf:"host"`
	Port int    `koanf:"port"`
	// BaseURL is the path the web client and the API are served under. New stores it with a
	// leading and a trailing slash, so it is "/" when embrr is served from the root.
	BaseURL string `koanf:"baseUrl"`
	// TrustedProxies lists the addresses and CIDR ranges of the reverse proxies whose
	// X-Forwarded-For and X-Forwarded-Proto are believed. Headers from any other peer are ignored.
	TrustedProxies []string `koanf:"trustedProxies"`
	// ShutdownDelay is how long readiness fails after a stop signal before the server stops taking
	// requests, so a load balancer has time to notice and send no more.
	ShutdownDelay time.Duration `koanf:"shutdownDelay"`
	// ShutdownTimeout is how long requests in flight get to finish after that. The rest are cut off.
	ShutdownTimeout time.Duration `koanf:"shutdownTimeout"`
	// MaxConnections caps the connections open at once, 0 for no cap. Past it new connections wait
	// in the kernel's backlog.
	MaxConnections int `koanf:"maxConnections"`
}

// ParseTrustedProxies parses TrustedProxies. A bare address is a single host. A range with host bits
// set, like 192.168.1.5/24, is refused as ambiguous, and so is one that holds every address, which
// would let any client pick its address.
func (h Http) ParseTrustedProxies() ([]netip.Prefix, error) {
	prefixes := make([]netip.Prefix, 0, len(h.TrustedProxies))

	for _, entry := range h.TrustedProxies {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}

		prefix, err := parseTrustedProxy(entry)
		if err != nil {
			return nil, errors.Wrapf(err, "invalid http.trustedProxies entry: '%s'", entry)
		}

		prefixes = append(prefixes, prefix)
	}

	return prefixes, nil
}

func parseTrustedProxy(entry string) (netip.Prefix, error) {
	if !strings.Contains(entry, "/") {
		addr, err := netip.ParseAddr(entry)
		if err != nil {
			return netip.Prefix{}, err
		}

		if addr.Zone() != "" {
			return netip.Prefix{}, errors.New("zones are not supported")
		}

		addr = addr.Unmap()

		return netip.PrefixFrom(addr, addr.BitLen()), nil
	}

	prefix, err := netip.ParsePrefix(entry)
	if err != nil {
		return netip.Prefix{}, err
	}

	// An IPv4-mapped range like ::ffff:10.0.0.0/104 never contains a peer, which is always unmapped.
	if prefix.Addr().Is4In6() {
		if prefix.Bits() < 96 {
			return netip.Prefix{}, errors.New("IPv4-mapped range is wider than the IPv4 space")
		}

		prefix = netip.PrefixFrom(prefix.Addr().Unmap(), prefix.Bits()-96)
	}

	if prefix != prefix.Masked() {
		return netip.Prefix{}, errors.Errorf("host bits are set, did you mean %s", prefix.Masked())
	}

	if prefix.Bits() == 0 {
		return netip.Prefix{}, errors.New("trusting every address lets any client set its own address")
	}

	return prefix, nil
}

type Logs struct {
	Level string `koanf:"level"`
	// Path is a directory for embrr.log. Empty logs to stderr only.
	Path       string `koanf:"path"`
	MaxSize    int    `koanf:"maxSize"`
	MaxBackups int    `koanf:"maxBackups"`
}

type StorageType string

const (
	StorageTypeMemory StorageType = "memory"
	StorageTypeRedis  StorageType = "redis"
)

type Storage struct {
	Type   StorageType   `koanf:"type"`
	Memory StorageMemory `koanf:"memory"`
	Redis  StorageRedis  `koanf:"redis"`
}

type StorageMemory struct {
	// MaxSize caps the bytes of all stored blobs together, plus a fixed overhead per secret.
	MaxSize Size `koanf:"maxSize"`
}

type StorageRedis struct {
	// URL is a redis:// or rediss:// URL, with the password and database in it when needed.
	URL       string `koanf:"url"`
	KeyPrefix string `koanf:"keyPrefix"`
}

type Limits struct {
	// MaxSecretSize is the largest blob the server takes.
	MaxSecretSize Size          `koanf:"maxSecretSize"`
	DefaultTTL    time.Duration `koanf:"defaultTTL"`
	MaxTTL        time.Duration `koanf:"maxTTL"`

	// MaxInFlight caps the bytes of the uploads and downloads the server holds in memory at once.
	// It is always on, and defaults to defaultInFlightSecrets times MaxSecretSize.
	MaxInFlight Size `koanf:"maxInFlight"`

	Client ClientLimits `koanf:"client"`
}

// ClientLimits apply to each client address, IPv6 by /64. Zero turns a limit off, for a reverse
// proxy that does the same job.
type ClientLimits struct {
	// RequestsPerMinute is the rate of API requests a client may make, in a burst of as many.
	RequestsPerMinute int `koanf:"requestsPerMinute"`

	// MaxStored caps the bytes of unread, unexpired secrets a client has stored, each counted with
	// a fixed overhead. It defaults to defaultStoredSecrets times Limits.MaxSecretSize.
	MaxStored Size `koanf:"maxStored"`

	// MaxTransfers caps the uploads and downloads a client has in progress at once.
	MaxTransfers int `koanf:"maxTransfers"`
}

// Size is a number of bytes. In the config it is an integer or a string like "512MiB" or "20MB".
type Size int64

func (s *Size) UnmarshalText(text []byte) error {
	n, err := humanize.ParseBytes(strings.TrimSpace(string(text)))
	if err != nil {
		return errors.Wrapf(err, "invalid size: '%s'", text)
	}

	*s = Size(n)

	return nil
}

func (s Size) String() string {
	return humanize.IBytes(uint64(s))
}

func DefaultConfig() *Config {
	c := &Config{
		Http: Http{
			Host:    "127.0.0.1",
			Port:    7478,
			BaseURL: "/",
			// Loopback and the private ranges, where a reverse proxy in front of embrr sits in most
			// setups: on the same host, in a Docker network or on the LAN.
			TrustedProxies:  []string{"127.0.0.0/8", "::1", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7"},
			ShutdownDelay:   0,
			ShutdownTimeout: 30 * time.Second,
			MaxConnections:  1024,
		},
		Logs: Logs{
			Level:      "INFO",
			Path:       "",
			MaxSize:    50,
			MaxBackups: 3,
		},
		Storage: Storage{
			Type: StorageTypeMemory,
			Memory: StorageMemory{
				MaxSize: 512 << 20,
			},
			Redis: StorageRedis{
				KeyPrefix: "embrr:",
			},
		},
		Limits: Limits{
			MaxSecretSize: 26 << 20,
			DefaultTTL:    24 * time.Hour,
			MaxTTL:        7 * 24 * time.Hour,
			Client: ClientLimits{
				// Creating or viewing a secret takes two requests, so this is far above what a person does.
				RequestsPerMinute: 120,
				MaxTransfers:      defaultMaxTransfers,
			},
		},
	}

	c.deriveLimits()

	return c
}

// deriveLimits sets the limits that follow limits.maxSecretSize.
func (c *Config) deriveLimits() {
	c.Limits.MaxInFlight = defaultInFlightSecrets * c.Limits.MaxSecretSize
	c.Limits.Client.MaxStored = defaultStoredSecrets * c.Limits.MaxSecretSize
}

// New loads the config: the defaults, then the config file, then EMBRR__ env vars. configPath is a
// .toml file, or a directory whose config.toml is read when it exists. embrr never writes it.
func New(configPath string) (*Config, error) {
	c := DefaultConfig()

	if err := c.load(configPath); err != nil {
		return nil, err
	}

	if err := c.validate(); err != nil {
		return nil, err
	}

	if c.Logs.Path != "" && !filepath.IsAbs(c.Logs.Path) {
		c.Logs.Path = filepath.Join(configDir(configPath), c.Logs.Path)
	}

	return c, nil
}

func (c *Config) validate() error {
	baseURL, err := normalizeBaseURL(c.Http.BaseURL)
	if err != nil {
		return err
	}

	c.Http.BaseURL = baseURL

	if c.Http.Port < 1 || c.Http.Port > 65535 {
		return errors.Errorf("invalid http.port: %d", c.Http.Port)
	}

	if _, err := c.Http.ParseTrustedProxies(); err != nil {
		return err
	}

	if c.Http.ShutdownDelay < 0 {
		return errors.New("http.shutdownDelay must not be negative")
	}

	if c.Http.ShutdownTimeout < time.Second {
		return errors.New("http.shutdownTimeout must be at least 1s")
	}

	if c.Http.MaxConnections < 0 {
		return errors.New("http.maxConnections must not be negative, 0 turns it off")
	}

	if err := validLogLevel(c.Logs.Level); err != nil {
		return err
	}

	// A smaller limit refuses every secret, since no blob is smaller.
	if c.Limits.MaxSecretSize < secret.MinBlobSize {
		return errors.Errorf("limits.maxSecretSize must be at least %d bytes", secret.MinBlobSize)
	}

	if c.Limits.MaxTTL < MinTTL {
		return errors.Errorf("limits.maxTTL must be at least %s", MinTTL)
	}

	if c.Limits.DefaultTTL < MinTTL || c.Limits.DefaultTTL > c.Limits.MaxTTL {
		return errors.Errorf("limits.defaultTTL must be between %s and limits.maxTTL (%s)", MinTTL, c.Limits.MaxTTL)
	}

	// A smaller budget refuses the largest secrets for good.
	if c.Limits.MaxInFlight < c.Limits.MaxSecretSize {
		return errors.Errorf("limits.maxInFlight (%s) must be at least limits.maxSecretSize (%s)", c.Limits.MaxInFlight, c.Limits.MaxSecretSize)
	}

	if c.Limits.Client.RequestsPerMinute < 0 {
		return errors.New("limits.client.requestsPerMinute must not be negative, 0 turns it off")
	}

	// A smaller quota refuses the largest secrets for good.
	if c.Limits.Client.MaxStored != 0 && c.Limits.Client.MaxStored < c.Limits.MaxSecretSize {
		return errors.Errorf("limits.client.maxStored (%s) must be 0 or at least limits.maxSecretSize (%s)", c.Limits.Client.MaxStored, c.Limits.MaxSecretSize)
	}

	if c.Limits.Client.MaxTransfers < 0 {
		return errors.New("limits.client.maxTransfers must not be negative, 0 turns it off")
	}

	// The API speaks whole seconds.
	if c.Limits.DefaultTTL%time.Second != 0 || c.Limits.MaxTTL%time.Second != 0 {
		return errors.New("limits.defaultTTL and limits.maxTTL must be whole seconds")
	}

	switch c.Storage.Type {
	case StorageTypeMemory:
		if c.Storage.Memory.MaxSize < c.Limits.MaxSecretSize {
			return errors.Errorf("storage.memory.maxSize (%s) must be at least limits.maxSecretSize (%s)", c.Storage.Memory.MaxSize, c.Limits.MaxSecretSize)
		}

	case StorageTypeRedis:
		if c.Storage.Redis.URL == "" {
			return errors.New("storage.redis.url is required for storage.type redis")
		}

		if c.Limits.MaxSecretSize > MaxRedisSecretSize {
			return errors.Errorf("limits.maxSecretSize (%s) must be at most %d bytes for storage.type redis", c.Limits.MaxSecretSize, MaxRedisSecretSize)
		}

	default:
		return errors.Errorf("invalid storage.type: '%s', use memory or redis", c.Storage.Type)
	}

	return nil
}

// SetLogLevel sets logs.level, as the --log-level flag does, and refuses an unknown level.
func (c *Config) SetLogLevel(level string) error {
	if err := validLogLevel(level); err != nil {
		return err
	}

	c.Logs.Level = level

	return nil
}

// validLogLevel accepts the levels the README lists, in any case. zerolog would take an unknown
// level as info without a word.
func validLogLevel(level string) error {
	switch strings.ToLower(level) {
	case "trace", "debug", "info", "warn", "error":
		return nil
	}

	return errors.Errorf("invalid logs.level: '%s', use trace, debug, info, warn or error", level)
}

// rxpBaseURLSegment matches a path segment of unreserved URL characters (RFC 3986). Nothing escapes
// those, so the base URL reads the same in a route pattern and in a link.
var rxpBaseURLSegment = regexp.MustCompile(`^[A-Za-z0-9._~-]+$`)

// normalizeBaseURL returns baseURL with a leading and a trailing slash. "embrr", "/embrr" and
// "/embrr/" are the same base URL.
func normalizeBaseURL(baseURL string) (string, error) {
	path := strings.Trim(strings.TrimSpace(baseURL), "/")
	if path == "" {
		return "/", nil
	}

	for segment := range strings.SplitSeq(path, "/") {
		if segment == "." || segment == ".." || !rxpBaseURLSegment.MatchString(segment) {
			return "", errors.Errorf("invalid http.baseUrl: '%s' is not a path like /embrr, of letters, digits and . _ ~ - between its slashes", baseURL)
		}
	}

	return "/" + path + "/", nil
}

func (c *Config) load(configPath string) error {
	k := koanf.New(".")

	path, err := configFile(configPath)
	if err != nil {
		return err
	}

	if path != "" {
		content, err := os.ReadFile(path)
		if err != nil {
			return errors.Wrapf(err, "could not read config file: %s", path)
		}

		if err := k.Load(rawbytes.Provider(content), toml.Parser()); err != nil {
			return errors.Wrapf(err, "could not parse config file: %s", path)
		}
	}

	warnUnknownEnv()

	env, err := envValues()
	if err != nil {
		return err
	}

	if err := k.Load(confmap.Provider(env, "."), nil); err != nil {
		return errors.Wrap(err, "could not load config env vars")
	}

	// mapstructure decodes a list into the default slice element by element, which keeps the tail of
	// a longer default. A list that is set replaces the default instead.
	if k.Exists("http.trustedProxies") {
		c.Http.TrustedProxies = nil
	}

	if err := k.Unmarshal("", c); err != nil {
		return errors.Wrap(err, "could not decode config")
	}

	// What the config leaves unset follows the limit it may have changed.
	maxInFlight, maxStored := c.Limits.MaxInFlight, c.Limits.Client.MaxStored
	c.deriveLimits()

	if k.Exists("limits.maxInFlight") {
		c.Limits.MaxInFlight = maxInFlight
	}

	if k.Exists("limits.client.maxStored") {
		c.Limits.Client.MaxStored = maxStored
	}

	return nil
}

// configFile returns the file configPath points at, or "" when there is none to read.
func configFile(configPath string) (string, error) {
	if configPath == "" {
		return "", nil
	}

	info, err := os.Stat(configPath)
	if err != nil {
		return "", errors.Wrap(err, "could not read config")
	}

	if !info.IsDir() {
		if filepath.Ext(configPath) != ".toml" {
			return "", errors.Errorf("unsupported config file: %s, use a .toml file", configPath)
		}

		return configPath, nil
	}

	path := filepath.Join(configPath, "config.toml")
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}

	return path, nil
}

// configDir is the directory a relative logs.path resolves against: the config file's directory,
// the config path itself when it names a directory, or the working directory.
func configDir(configPath string) string {
	if configPath == "" {
		return ""
	}

	if info, err := os.Stat(configPath); err == nil && info.IsDir() {
		return configPath
	}

	return filepath.Dir(configPath)
}

// envValues returns the config keys set by the env vars in envVars.
func envValues() (map[string]any, error) {
	values := make(map[string]any)

	for key, names := range envVars {
		for _, name := range names {
			value, ok, err := lookupEnv(name)
			if err != nil {
				return nil, err
			}

			if ok {
				values[key] = value
				break
			}
		}
	}

	return values, nil
}

// lookupEnv returns the value of EMBRR__<name>, or the contents of the file that
// EMBRR__<name>_FILE names when that is set, as Docker and Kubernetes mount secrets. Empty values
// count as unset.
func lookupEnv(name string) (string, bool, error) {
	if path := os.Getenv(EnvVarPrefix + name + "_FILE"); path != "" {
		content, err := os.ReadFile(path)
		if err != nil {
			return "", false, errors.Wrapf(err, "could not read %s%s_FILE", EnvVarPrefix, name)
		}

		return strings.TrimSpace(string(content)), true, nil
	}

	if value := os.Getenv(EnvVarPrefix + name); value != "" {
		return value, true, nil
	}

	return "", false, nil
}

// warnUnknownEnv logs every EMBRR__ env var that is not in envVars, with or without the _FILE
// suffix, since a typo would otherwise be ignored without a trace.
func warnUnknownEnv() {
	names := make(map[string]struct{})
	for _, list := range envVars {
		for _, name := range list {
			names[name] = struct{}{}
		}
	}

	for _, kv := range os.Environ() {
		env, _, _ := strings.Cut(kv, "=")

		name, ok := strings.CutPrefix(env, EnvVarPrefix)
		if !ok {
			continue
		}

		base, _ := strings.CutSuffix(name, "_FILE")
		_, known := names[name]
		_, knownFile := names[base]
		if !known && !knownFile {
			log.Warn().Str("env", env).Msg("unknown config env var")
		}
	}
}
