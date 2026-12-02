// Package redis stores secrets in Redis 6.2 or later, or Valkey. Redis expires them on its own,
// and a secret survives an embrr restart.
package redis

import (
	"context"
	"encoding/binary"
	"time"

	"github.com/autobrr/embrr/internal/store"

	"github.com/pkg/errors"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
)

// A value is the token hash, the expiry in Unix milliseconds and the blob, in one string, so a
// secret is written with one SET NX and read and deleted by one script.
const (
	hashSize   = 32
	expirySize = 8
	headerSize = hashSize + expirySize
)

// The scripts compare the token hash over all 32 bytes without stopping at the first difference, as
// crypto/subtle does, and do the same work for a missing key. The comparison has to run inside Redis
// for the read and the delete to be one step, and it avoids the bit library, which not every Lua
// that speaks the Redis protocol has.
const compareHashLua = `
local function matches(header, hash)
	local diff = 0
	for i = 1, 32 do
		if string.byte(header, i) ~= string.byte(hash, i) then
			diff = 1
		end
	end
	return diff == 0 and #header == 40 and #hash == 32
end
`

// peekScript returns the header of the value when the token matches. It reads only the header, so
// a large blob does not cross the wire.
var peekScript = redis.NewScript(compareHashLua + `
local header = redis.call("GETRANGE", KEYS[1], 0, 39)
if not matches(header, ARGV[1]) then
	return false
end
return header
`)

// takeScript returns the value and deletes it when the token matches. It compares on the header
// first, so a wrong token costs what a missing key costs and never reads the blob. A wrong token
// leaves the value.
var takeScript = redis.NewScript(compareHashLua + `
local header = redis.call("GETRANGE", KEYS[1], 0, 39)
if not matches(header, ARGV[1]) then
	return false
end
local value = redis.call("GET", KEYS[1])
redis.call("DEL", KEYS[1])
return value
`)

type Store struct {
	log zerolog.Logger

	client *redis.Client
	prefix string
}

var _ store.Store = (*Store)(nil)

// New connects to the Redis server at url, a redis:// or rediss:// URL, and checks that it
// answers. Every key starts with prefix.
func New(ctx context.Context, log zerolog.Logger, url, prefix string) (*Store, error) {
	opts, err := redis.ParseURL(url)
	if err != nil {
		// The parse error repeats the URL, password included, so it stays out of the message.
		return nil, errors.New("could not parse redis url: use redis://[user:password@]host:port/db or rediss:// for TLS")
	}

	s := &Store{
		log:    log.With().Str("module", "store").Str("store", "redis").Logger(),
		client: redis.NewClient(opts),
		prefix: prefix,
	}

	if err := s.Ping(ctx); err != nil {
		_ = s.client.Close()

		return nil, errors.Wrapf(err, "could not connect to redis: %s", opts.Addr)
	}

	return s, nil
}

func (s *Store) Store(ctx context.Context, id string, secret store.Secret) error {
	// A TTL relative to now keeps the expiry right when the clocks of embrr and Redis differ.
	ttl := time.Until(secret.ExpiresAt)
	if ttl < time.Millisecond {
		return errors.New("secret expires in the past")
	}

	value := make([]byte, 0, headerSize+len(secret.Blob))
	value = append(value, secret.TokenHash[:]...)
	value = binary.BigEndian.AppendUint64(value, uint64(secret.ExpiresAt.UnixMilli()))
	value = append(value, secret.Blob...)

	ok, err := s.client.SetNX(ctx, s.key(id), value, ttl).Result()
	if err != nil {
		return errors.Wrap(err, "could not store secret")
	}

	if !ok {
		return store.ErrExists
	}

	return nil
}

func (s *Store) Peek(ctx context.Context, id string, tokenHash store.TokenHash) (time.Time, error) {
	value, err := s.run(ctx, peekScript, id, tokenHash)
	if err != nil {
		return time.Time{}, err
	}

	return expiresAt(value), nil
}

func (s *Store) Take(ctx context.Context, id string, tokenHash store.TokenHash) (*store.Secret, error) {
	value, err := s.run(ctx, takeScript, id, tokenHash)
	if err != nil {
		return nil, err
	}

	return &store.Secret{
		TokenHash: tokenHash,
		Blob:      value[headerSize:],
		ExpiresAt: expiresAt(value),
	}, nil
}

func (s *Store) Ping(ctx context.Context) error {
	return s.client.Ping(ctx).Err()
}

func (s *Store) Close() error {
	return s.client.Close()
}

func (s *Store) run(ctx context.Context, script *redis.Script, id string, tokenHash store.TokenHash) ([]byte, error) {
	result, err := script.Run(ctx, s.client, []string{s.key(id)}, tokenHash[:]).Text()
	if errors.Is(err, redis.Nil) {
		return nil, store.ErrNotFound
	}

	if err != nil {
		return nil, errors.Wrap(err, "could not run redis script")
	}

	if len(result) < headerSize {
		return nil, errors.Errorf("malformed value for secret: %s", id)
	}

	return []byte(result), nil
}

func (s *Store) key(id string) string {
	return s.prefix + id
}

func expiresAt(value []byte) time.Time {
	return time.UnixMilli(int64(binary.BigEndian.Uint64(value[hashSize:headerSize]))).UTC()
}
