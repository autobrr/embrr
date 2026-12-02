// Package redis stores secrets in Redis 6.2 or later, or Valkey. Redis expires them on its own,
// and a secret survives an embrr restart.
package redis

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/binary"
	"strconv"
	"strings"
	"time"

	"github.com/autobrr/embrr/internal/store"

	"github.com/pkg/errors"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
)

// A value is the token hash, the expiry in Unix milliseconds, the claim and the blob, in one string,
// so a secret is written with one SET NX and every script touches one key, as Redis Cluster
// requires. The claim is zero until a Take marks the secret as its own.
const (
	hashSize   = 32
	expirySize = 8
	claimSize  = 16
	headerSize = hashSize + expirySize + claimSize

	// maxValueSize is the largest string Redis holds.
	maxValueSize = 512 << 20

	// maxBlobSize is the largest blob that fits in a value next to the header.
	maxBlobSize = maxValueSize - headerSize
)

const (
	// defaultTimeout is the go-redis read and write timeout for a command that moves no blob.
	defaultTimeout = 5 * time.Second

	// minThroughput is the slowest link to Redis, in bytes per second, on which the largest blob
	// still crosses within the timeouts New sets.
	minThroughput = 1 << 20

	// storedPrefixSize is how much of a stored blob Store compares to tell its own value from
	// another secret's.
	storedPrefixSize = 64

	// minClaimGrace is the shortest time a claimed secret is kept for the Take that claimed it.
	minClaimGrace = time.Minute
)

// The scripts compare the token hash over all 32 bytes without stopping at the first difference, as
// crypto/subtle does, and do the same work for a missing key. The comparison runs inside Redis so
// that a claim follows only a match, and it avoids the bit library, which not every Lua that speaks
// the Redis protocol has.
const compareHashLua = `
local function matches(header, hash)
	local diff = 0
	for i = 1, 32 do
		if string.byte(header, i) ~= string.byte(hash, i) then
			diff = 1
		end
	end
	return diff == 0 and #header == 56 and #hash == 32
end
local unclaimed = string.rep("\0", 16)
`

// peekScript returns the header of the value and the length of the value when the token matches
// and no Take has claimed it. It reads only the header, so a large blob does not cross the wire.
var peekScript = redis.NewScript(compareHashLua + `
local header = redis.call("GETRANGE", KEYS[1], 0, 55)
if not matches(header, ARGV[1]) or string.sub(header, 41, 56) ~= unclaimed then
	return false
end
return {header, redis.call("STRLEN", KEYS[1])}
`)

// claimScript marks the value as taken by the claim in ARGV[2] when the token matches, and returns
// 1. It writes the claim in place and shortens the TTL to the grace in ARGV[3] milliseconds, never
// lengthening it. Run again with the same claim, as go-redis does after a lost reply, it returns 1
// again. Any other claim gets nil, as a wrong token does. It reads only the header, so a wrong token
// costs what a missing key costs.
//
// PEXPIRE comes before SETRANGE on purpose. A Redis over its maxmemory refuses the first write of a
// script when that write may grow memory, as SETRANGE may, and allows it after any other write. A
// full Redis must still hand out secrets, since that is what makes room again.
var claimScript = redis.NewScript(compareHashLua + `
local header = redis.call("GETRANGE", KEYS[1], 0, 55)
if not matches(header, ARGV[1]) then
	return false
end
local claim = string.sub(header, 41, 56)
if claim == unclaimed then
	local grace = tonumber(ARGV[3])
	local ttl = redis.call("PTTL", KEYS[1])
	if ttl == 0 then
		return false
	end
	if ttl < 0 or ttl > grace then
		ttl = grace
	end
	redis.call("PEXPIRE", KEYS[1], ttl)
	redis.call("SETRANGE", KEYS[1], 40, ARGV[2])
elseif claim ~= ARGV[2] then
	return false
end
return 1
`)

// deleteScript deletes the value when it still carries the claim in ARGV[1].
var deleteScript = redis.NewScript(`
if redis.call("GETRANGE", KEYS[1], 40, 55) == ARGV[1] then
	return redis.call("DEL", KEYS[1])
end
return 0
`)

// releaseScript gives up the claim in ARGV[1]: it clears the claim and puts the expiry in the header
// back on the key, so the secret can be taken again. It runs when a Take could not read the secret
// it claimed, and does nothing when the value carries another claim or none. The expiry is the time
// embrr wrote, read against the clock of Redis, so it is off by the difference of the two.
//
// PEXPIREAT goes first for the reason claimScript gives. An expiry in the past deletes the key, and
// SETRANGE on a missing key would create one, hence the EXISTS.
var releaseScript = redis.NewScript(`
local header = redis.call("GETRANGE", KEYS[1], 32, 55)
if #header ~= 24 or string.sub(header, 9, 24) ~= ARGV[1] then
	return 0
end
local expiresAt = 0
for i = 1, 8 do
	expiresAt = expiresAt * 256 + string.byte(header, i)
end
redis.call("PEXPIREAT", KEYS[1], string.format("%.0f", expiresAt))
if redis.call("EXISTS", KEYS[1]) == 1 then
	redis.call("SETRANGE", KEYS[1], 40, string.rep("\0", 16))
end
return 1
`)

type Store struct {
	log zerolog.Logger

	client *redis.Client
	prefix string

	// claimGrace is how long a claimed secret stays for the Take that claimed it.
	claimGrace time.Duration
}

var _ store.Store = (*Store)(nil)

// New connects to the Redis server at url, a redis:// or rediss:// URL, and checks that it
// answers. Every key starts with prefix. maxSecretSize sets the read and write timeouts the URL
// leaves unset, so the largest blob crosses a link of minThroughput in time.
func New(ctx context.Context, log zerolog.Logger, url, prefix string, maxSecretSize int64) (*Store, error) {
	opts, err := redis.ParseURL(url)
	if err != nil {
		// The parse error repeats the URL, password included, so it stays out of the message.
		return nil, errors.New("could not parse redis url: use redis://[user:password@]host:port/db or rediss:// for TLS")
	}

	// go-redis gives a whole reply one read deadline, 5s by default, which a 26 MiB blob misses on
	// a link slower than about 44 Mbit/s. Zero means the URL did not set it.
	timeout := defaultTimeout + time.Duration(maxSecretSize/minThroughput)*time.Second
	if opts.ReadTimeout == 0 {
		opts.ReadTimeout = timeout
	}

	if opts.WriteTimeout == 0 {
		opts.WriteTimeout = timeout
	}

	client := redis.NewClient(opts)

	s := &Store{
		log:        log.With().Str("module", "store").Str("store", "redis").Logger(),
		client:     client,
		prefix:     prefix,
		claimGrace: claimGrace(client.Options()),
	}

	if err := s.Ping(ctx); err != nil {
		_ = s.client.Close()

		return nil, errors.Wrapf(err, "could not connect to redis: %s", opts.Addr)
	}

	s.checkEvictionPolicy(ctx)

	return s, nil
}

// checkEvictionPolicy warns when Redis deletes keys to make room. Every secret has a TTL, so the
// volatile policies evict secrets as much as the allkeys ones do, and a client that uploads large
// secrets then deletes other people's unread ones. Only noeviction refuses the upload instead.
func (s *Store) checkEvictionPolicy(ctx context.Context) {
	policy, err := s.evictionPolicy(ctx)
	if err != nil {
		s.log.Warn().Err(err).Msg("could not read the redis eviction policy, set maxmemory-policy noeviction so a full redis refuses new secrets instead of deleting unread ones")
		return
	}

	if policy != "noeviction" {
		s.log.Warn().Str("policy", policy).Msg("redis deletes unread secrets when it is full, set maxmemory-policy noeviction to refuse new secrets instead")
		return
	}

	s.log.Debug().Str("policy", policy).Msg("redis eviction policy")
}

// evictionPolicy asks CONFIG first and INFO when that is refused, as managed Redis services often
// refuse CONFIG.
func (s *Store) evictionPolicy(ctx context.Context) (string, error) {
	values, err := s.client.ConfigGet(ctx, "maxmemory-policy").Result()
	if policy, ok := values["maxmemory-policy"]; err == nil && ok {
		return policy, nil
	}

	info, err := s.client.Info(ctx, "memory").Result()
	if err != nil {
		return "", errors.Wrap(err, "could not read redis memory info")
	}

	for line := range strings.SplitSeq(info, "\n") {
		if policy, ok := strings.CutPrefix(strings.TrimSpace(line), "maxmemory_policy:"); ok {
			return policy, nil
		}
	}

	return "", errors.New("redis memory info has no maxmemory_policy")
}

// claimGrace outlasts every attempt go-redis makes to read a claimed value, so a slow reply that is
// retried still finds it.
func claimGrace(opts *redis.Options) time.Duration {
	if opts.ReadTimeout <= 0 {
		return minClaimGrace
	}

	return max(minClaimGrace, time.Duration(opts.MaxRetries+1)*opts.ReadTimeout)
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
	value = append(value, make([]byte, claimSize)...)
	value = append(value, secret.Blob...)

	ok, err := s.client.SetNX(ctx, s.key(id), value, ttl).Result()
	if isOOM(err) {
		return store.ErrFull
	}

	if err != nil {
		return errors.Wrap(err, "could not store secret")
	}

	if ok {
		return nil
	}

	// go-redis sends SET NX again when the reply to one that succeeded is lost, and the retry finds
	// the key. The id is not out yet, so nobody has claimed the value, and one that starts like ours
	// is ours: a version 1 blob starts with a random nonce.
	prefix := value[:min(len(value), headerSize+storedPrefixSize)]

	stored, err := s.client.GetRange(ctx, s.key(id), 0, int64(len(prefix))-1).Bytes()
	if err != nil {
		return errors.Wrap(err, "could not read stored secret")
	}

	if bytes.Equal(stored, prefix) {
		return nil
	}

	return store.ErrExists
}

func (s *Store) Peek(ctx context.Context, id string, tokenHash store.TokenHash) (store.Info, error) {
	reply, err := peekScript.Run(ctx, s.client, []string{s.key(id)}, tokenHash[:]).Slice()
	if errors.Is(err, redis.Nil) {
		return store.Info{}, store.ErrNotFound
	}

	if err != nil {
		return store.Info{}, errors.Wrap(err, "could not run redis peek script")
	}

	var header string
	var length int64

	if len(reply) == 2 {
		header, _ = reply[0].(string)
		length, _ = reply[1].(int64)
	}

	if len(header) != headerSize || length < headerSize {
		return store.Info{}, errors.Errorf("malformed value for secret: %s", id)
	}

	return store.Info{ExpiresAt: expiresAt([]byte(header)), Size: length - headerSize}, nil
}

// Take claims the secret, reads it, and then deletes it. A script that deleted as it read would
// lose the secret whenever its reply did not arrive: go-redis runs it again and finds nothing. The
// claim lets go-redis retry every step: the claim script answers the same claim again, and GET only
// reads. Another caller finds a claimed secret gone.
//
// A Take that fails after its claim has handed the secret to nobody, so it gives the claim back and
// the secret can be taken again. When that fails as well, the secret expires with its claim.
func (s *Store) Take(ctx context.Context, id string, tokenHash store.TokenHash) (*store.Secret, error) {
	key := s.key(id)
	claim := newClaim()

	graceMs := strconv.FormatInt(s.claimGrace.Milliseconds(), 10)

	err := claimScript.Run(ctx, s.client, []string{key}, tokenHash[:], claim[:], graceMs).Err()
	if errors.Is(err, redis.Nil) {
		return nil, store.ErrNotFound
	}

	if err != nil {
		// The script may have written the claim before its reply was lost.
		s.release(ctx, key, claim)

		return nil, errors.Wrap(err, "could not run redis claim script")
	}

	value, err := s.client.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, errors.Errorf("claimed secret expired before it was read: %s", id)
	}

	if err != nil {
		s.release(ctx, key, claim)

		return nil, errors.Wrap(err, "could not read claimed secret")
	}

	if len(value) < headerSize ||
		subtle.ConstantTimeCompare(value[:hashSize], tokenHash[:]) != 1 ||
		!bytes.Equal(value[hashSize+expirySize:headerSize], claim[:]) {
		return nil, errors.Errorf("claimed secret changed before it was read: %s", id)
	}

	// The secret is ours either way. When the delete fails, the grace runs out and Redis expires it.
	if err := deleteScript.Run(context.WithoutCancel(ctx), s.client, []string{key}, claim[:]).Err(); err != nil {
		s.log.Warn().Err(err).Msg("could not delete taken secret, it expires with its claim")
	}

	return &store.Secret{
		TokenHash: tokenHash,
		Blob:      value[headerSize:],
		ExpiresAt: expiresAt(value),
	}, nil
}

// release gives a claim back after a Take that got nothing. ctx may be the reason the Take failed,
// a client that went away, so the release runs past its end, on a short timeout of its own.
func (s *Store) release(ctx context.Context, key string, claim [claimSize]byte) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), defaultTimeout)
	defer cancel()

	if err := releaseScript.Run(ctx, s.client, []string{key}, claim[:]).Err(); err != nil {
		s.log.Warn().Err(err).Msg("could not release claimed secret, it expires with its claim")
	}
}

func (s *Store) Ping(ctx context.Context) error {
	return s.client.Ping(ctx).Err()
}

func (s *Store) Close() error {
	return s.client.Close()
}

func (s *Store) key(id string) string {
	return s.prefix + id
}

// newClaim returns a random claim. Its first bit is set, so it is never the zero of an unclaimed
// value.
func newClaim() [claimSize]byte {
	var claim [claimSize]byte

	rand.Read(claim[:])
	claim[0] |= 0x80

	return claim
}

// isOOM reports whether Redis refused a write because it is at its maxmemory and evicts nothing.
func isOOM(err error) bool {
	var rerr redis.Error

	return errors.As(err, &rerr) && strings.HasPrefix(rerr.Error(), "OOM ")
}

func expiresAt(value []byte) time.Time {
	return time.UnixMilli(int64(binary.BigEndian.Uint64(value[hashSize : hashSize+expirySize]))).UTC()
}
