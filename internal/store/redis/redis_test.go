package redis

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/autobrr/embrr/internal/config"
	"github.com/autobrr/embrr/internal/store"
	"github.com/autobrr/embrr/internal/store/storetest"

	"github.com/alicebob/miniredis/v2"
	"github.com/alicebob/miniredis/v2/server"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testMaxSecretSize = 26 << 20

func newTestStore(t *testing.T, url string) *Store {
	t.Helper()

	s, err := New(t.Context(), zerolog.Nop(), url, "embrr:", testMaxSecretSize)
	require.NoError(t, err)
	t.Cleanup(func() { _ = s.Close() })

	return s
}

func storeOne(t *testing.T, s *Store, id string) store.Secret {
	t.Helper()

	secret := store.Secret{
		TokenHash: store.TokenHash{1, 2, 3},
		Blob:      []byte("the one copy of this secret"),
		ExpiresAt: time.Now().Add(time.Hour).Truncate(time.Second),
	}

	require.NoError(t, s.Store(t.Context(), id, secret))

	return secret
}

// flakyProxy sits between the store and Redis and passes everything through, except the reply to
// the first command that contains match and ran. That reply goes to lose, which reports whether the
// connection stays open.
func flakyProxy(t *testing.T, backend, match string, lose func(client net.Conn, reply []byte) bool) string {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = ln.Close() })

	var tripped atomic.Bool

	go func() {
		for {
			client, err := ln.Accept()
			if err != nil {
				return
			}

			server, err := net.Dial("tcp", backend)
			if err != nil {
				_ = client.Close()

				return
			}

			// armed is set while this connection waits for the reply to a matching command.
			var armed atomic.Bool

			go func() {
				defer client.Close()
				defer server.Close()

				buf := make([]byte, 64<<10)

				for {
					n, err := client.Read(buf)
					if err != nil {
						return
					}

					if bytes.Contains(bytes.ToLower(buf[:n]), []byte(match)) && !tripped.Load() {
						armed.Store(true)
					}

					if _, err := server.Write(buf[:n]); err != nil {
						return
					}
				}
			}()

			go func() {
				defer client.Close()
				defer server.Close()

				buf := make([]byte, 64<<10)

				for {
					n, err := server.Read(buf)
					if err != nil {
						return
					}

					// EVALSHA of a script Redis has not seen yet did not run. EVAL follows.
					if armed.Swap(false) && !bytes.HasPrefix(buf[:n], []byte("-NOSCRIPT")) && tripped.CompareAndSwap(false, true) {
						if !lose(client, buf[:n]) {
							return
						}

						continue
					}

					if _, err := client.Write(buf[:n]); err != nil {
						return
					}
				}
			}()
		}
	}()

	return ln.Addr().String()
}

func TestStore_Conformance(t *testing.T) {
	storetest.Run(t, func(t *testing.T) (store.Store, func(time.Duration)) {
		mr := miniredis.RunT(t)

		s, err := New(t.Context(), zerolog.Nop(), "redis://"+mr.Addr()+"/0", "embrr:", testMaxSecretSize)
		require.NoError(t, err)

		return s, mr.FastForward
	})
}

func TestStore_KeyPrefix(t *testing.T) {
	mr := miniredis.RunT(t)

	s, err := New(t.Context(), zerolog.Nop(), "redis://"+mr.Addr(), "test:", testMaxSecretSize)
	require.NoError(t, err)
	defer s.Close()

	require.NoError(t, s.Store(t.Context(), "abc", store.Secret{Blob: []byte("x"), ExpiresAt: time.Now().Add(time.Hour)}))

	assert.Equal(t, []string{"test:abc"}, mr.Keys())
	assert.InDelta(t, time.Hour.Seconds(), mr.TTL("test:abc").Seconds(), 2)
}

// The claim script deletes nothing, so when its reply is lost on the way, go-redis runs it again
// and the same Take gets the secret.
func TestStore_TakeAfterLostReply(t *testing.T) {
	mr := miniredis.RunT(t)

	addr := flakyProxy(t, mr.Addr(), "\r\neval", func(net.Conn, []byte) bool {
		// The reply never arrives: a failover, a proxy restart, a reset.
		return false
	})

	s := newTestStore(t, "redis://"+addr+"/0")
	secret := storeOne(t, s, "abcdefghijkl")

	got, err := s.Take(t.Context(), "abcdefghijkl", secret.TokenHash)
	require.NoError(t, err)
	assert.Equal(t, secret.Blob, got.Blob)
	assert.True(t, secret.ExpiresAt.Equal(got.ExpiresAt))
	assert.False(t, mr.Exists("embrr:abcdefghijkl"), "deleted once taken")
}

// The same for a reply that is only slow and runs into the read timeout.
func TestStore_TakeAfterSlowReply(t *testing.T) {
	mr := miniredis.RunT(t)

	addr := flakyProxy(t, mr.Addr(), "\r\neval", func(client net.Conn, reply []byte) bool {
		time.Sleep(600 * time.Millisecond)
		_, _ = client.Write(reply)

		return true
	})

	s := newTestStore(t, "redis://"+addr+"/0?read_timeout=300ms")
	secret := storeOne(t, s, "abcdefghijkl")

	got, err := s.Take(t.Context(), "abcdefghijkl", secret.TokenHash)
	require.NoError(t, err)
	assert.Equal(t, secret.Blob, got.Blob)
}

// go-redis sends SET NX again when the reply to the first is lost. The retry finds the key and
// must not report the id as taken, or the handler stores a second copy under a new id.
func TestStore_StoreAfterLostReply(t *testing.T) {
	mr := miniredis.RunT(t)

	addr := flakyProxy(t, mr.Addr(), "\r\nset\r\n", func(net.Conn, []byte) bool {
		return false
	})

	s := newTestStore(t, "redis://"+addr+"/0")
	secret := storeOne(t, s, "abcdefghijkl")

	assert.Equal(t, []string{"embrr:abcdefghijkl"}, mr.Keys())

	got, err := s.Take(t.Context(), "abcdefghijkl", secret.TokenHash)
	require.NoError(t, err)
	assert.Equal(t, secret.Blob, got.Blob)
}

func TestStore_Claim(t *testing.T) {
	mr := miniredis.RunT(t)
	s := newTestStore(t, "redis://"+mr.Addr()+"/0")
	secret := storeOne(t, s, "abcdefghijkl")

	key := "embrr:abcdefghijkl"
	claim := newClaim()
	grace := strconv.FormatInt(time.Minute.Milliseconds(), 10)

	run := func(claim [claimSize]byte) error {
		return claimScript.Run(t.Context(), s.client, []string{key}, secret.TokenHash[:], claim[:], grace).Err()
	}

	require.NoError(t, run(claim))
	assert.Equal(t, time.Minute, mr.TTL(key), "a claim shortens the TTL to the grace")

	require.NoError(t, run(claim), "the same claim again")

	_, err := s.Peek(t.Context(), "abcdefghijkl", secret.TokenHash)
	assert.ErrorIs(t, err, store.ErrNotFound, "peek does not report a claimed secret")

	_, err = s.Take(t.Context(), "abcdefghijkl", secret.TokenHash)
	assert.ErrorIs(t, err, store.ErrNotFound, "another take finds a claimed secret gone")

	assert.True(t, mr.Exists(key), "the claim stays for the take that holds it")

	// A claim never lengthens the TTL past the secret's own expiry.
	require.NoError(t, s.Store(t.Context(), "shortshortsh", store.Secret{
		TokenHash: secret.TokenHash,
		Blob:      []byte("x"),
		ExpiresAt: time.Now().Add(10 * time.Second),
	}))

	key = "embrr:shortshortsh"
	require.NoError(t, run(newClaim()))
	assert.LessOrEqual(t, mr.TTL(key), 10*time.Second)
}

// A Take that claimed the secret and could not read it has handed it to nobody. It gives the claim
// back, and the next Take gets the secret. max_retries=-1 turns the retries of go-redis off, so one
// lost reply fails the Take.
func TestStore_TakeReleasesItsClaimWhenItFails(t *testing.T) {
	tests := []struct {
		name  string
		match string
	}{
		{name: "the claim reply is lost", match: "\r\neval"},
		// The whole GET command, since CONFIG GET at startup has get as its second word.
		{name: "the read fails", match: "*2\r\n$3\r\nget\r\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mr := miniredis.RunT(t)

			addr := flakyProxy(t, mr.Addr(), tt.match, func(net.Conn, []byte) bool {
				return false
			})

			s := newTestStore(t, "redis://"+addr+"/0?max_retries=-1")
			secret := storeOne(t, s, "abcdefghijkl")

			_, err := s.Take(t.Context(), "abcdefghijkl", secret.TokenHash)
			require.Error(t, err)
			require.NotErrorIs(t, err, store.ErrNotFound)

			assert.InDelta(t, time.Hour.Seconds(), mr.TTL("embrr:abcdefghijkl").Seconds(), 2, "the expiry is the secret's own again")

			_, err = s.Peek(t.Context(), "abcdefghijkl", secret.TokenHash)
			require.NoError(t, err, "the secret is unclaimed again")

			got, err := s.Take(t.Context(), "abcdefghijkl", secret.TokenHash)
			require.NoError(t, err)
			assert.Equal(t, secret.Blob, got.Blob)
		})
	}
}

func TestStore_Release(t *testing.T) {
	mr := miniredis.RunT(t)
	s := newTestStore(t, "redis://"+mr.Addr()+"/0")
	secret := storeOne(t, s, "abcdefghijkl")

	key := "embrr:abcdefghijkl"
	claim := newClaim()
	grace := strconv.FormatInt(time.Minute.Milliseconds(), 10)

	release := func(claim [claimSize]byte) int {
		n, err := releaseScript.Run(t.Context(), s.client, []string{key}, claim[:]).Int()
		require.NoError(t, err)

		return n
	}

	assert.Equal(t, 0, release(claim), "nothing to release on an unclaimed secret")

	require.NoError(t, claimScript.Run(t.Context(), s.client, []string{key}, secret.TokenHash[:], claim[:], grace).Err())

	assert.Equal(t, 0, release(newClaim()), "another claim releases nothing")
	assert.Equal(t, time.Minute, mr.TTL(key))

	assert.Equal(t, 1, release(claim))
	assert.Equal(t, 0, release(claim), "a release that runs again, as after a lost reply, changes nothing")

	// A claim taken in between is not released by a late retry of the first release.
	other := newClaim()
	require.NoError(t, claimScript.Run(t.Context(), s.client, []string{key}, secret.TokenHash[:], other[:], grace).Err())
	assert.Equal(t, 0, release(claim))

	_, err := s.Peek(t.Context(), "abcdefghijkl", secret.TokenHash)
	assert.ErrorIs(t, err, store.ErrNotFound, "still claimed by the other take")

	mr.Del(key)
	assert.Equal(t, 0, release(other), "a key that is gone releases nothing")
}

func TestNew_Timeouts(t *testing.T) {
	mr := miniredis.RunT(t)

	s := newTestStore(t, "redis://"+mr.Addr()+"/0")
	assert.Equal(t, 31*time.Second, s.client.Options().ReadTimeout, "26 MiB at 1 MiB/s on top of the default")
	assert.Equal(t, 31*time.Second, s.client.Options().WriteTimeout)
	assert.Equal(t, 4*31*time.Second, s.claimGrace, "outlasts every read go-redis tries")

	s = newTestStore(t, "redis://"+mr.Addr()+"/0?read_timeout=2s&write_timeout=3s")
	assert.Equal(t, 2*time.Second, s.client.Options().ReadTimeout, "the url wins")
	assert.Equal(t, 3*time.Second, s.client.Options().WriteTimeout)
	assert.Equal(t, time.Minute, s.claimGrace)
}

func TestNew_Errors(t *testing.T) {
	_, err := New(t.Context(), zerolog.Nop(), "http://localhost", "embrr:", testMaxSecretSize)
	assert.Error(t, err, "not a redis url")

	_, err = New(t.Context(), zerolog.Nop(), "redis://default:s3cr%t-pass@127.0.0.1:1/0", "embrr:", testMaxSecretSize)
	require.Error(t, err, "malformed url")
	assert.NotContains(t, err.Error(), "s3cr", "the password stays out of the error")

	mr := miniredis.RunT(t)
	addr := mr.Addr()
	mr.Close()

	_, err = New(t.Context(), zerolog.Nop(), "redis://"+addr, "embrr:", testMaxSecretSize)
	assert.Error(t, err, "nothing listening")
}

func TestMaxBlobSize(t *testing.T) {
	assert.EqualValues(t, maxBlobSize, config.MaxRedisSecretSize, "config refuses a limit the store cannot hold")
}

func TestNew_EvictionPolicy(t *testing.T) {
	const infoMemory = "# Memory\r\nused_memory:1000\r\nmaxmemory:104857600\r\nmaxmemory_policy:%s\r\n"

	tests := []struct {
		name   string
		config string
		info   string
		warn   string
	}{
		{name: "noeviction", config: "noeviction"},
		{name: "evicting", config: "allkeys-lru", warn: "redis deletes unread secrets when it is full"},
		{name: "volatile", config: "volatile-ttl", warn: "redis deletes unread secrets when it is full"},
		{name: "config refused, info noeviction", info: "noeviction"},
		{name: "config refused, info evicting", info: "volatile-lru", warn: "redis deletes unread secrets when it is full"},
		{name: "both refused", warn: "could not read the redis eviction policy"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mr := miniredis.RunT(t)

			// miniredis knows neither CONFIG nor INFO memory, so the test answers them as a Redis server
			// or a managed one that refuses CONFIG would.
			require.NoError(t, mr.Server().Register("CONFIG", func(c *server.Peer, _ string, args []string) {
				if tt.config == "" {
					c.WriteError("ERR unknown command 'CONFIG'")
					return
				}

				c.WriteLen(2)
				c.WriteBulk("maxmemory-policy")
				c.WriteBulk(tt.config)
			}))

			mr.Server().SetPreHook(func(c *server.Peer, cmd string, args ...string) bool {
				if !strings.EqualFold(cmd, "INFO") || len(args) != 1 || !strings.EqualFold(args[0], "memory") {
					return false
				}

				if tt.info == "" {
					c.WriteError("ERR section (memory) is not supported")
					return true
				}

				c.WriteBulk(fmt.Sprintf(infoMemory, tt.info))

				return true
			})

			var logs bytes.Buffer

			s, err := New(t.Context(), zerolog.New(&logs), "redis://"+mr.Addr()+"/0", "embrr:", testMaxSecretSize)
			require.NoError(t, err)
			t.Cleanup(func() { _ = s.Close() })

			if tt.warn == "" {
				assert.NotContains(t, logs.String(), `"level":"warn"`)
				return
			}

			assert.Contains(t, logs.String(), `"level":"warn"`)
			assert.Contains(t, logs.String(), tt.warn)
		})
	}
}

func TestStore_FullRedis(t *testing.T) {
	mr := miniredis.RunT(t)
	s := newTestStore(t, "redis://"+mr.Addr()+"/0")
	secret := storeOne(t, s, "abcdefghijkl")

	mr.SetError("OOM command not allowed when used memory > 'maxmemory'.")

	err := s.Store(t.Context(), "fullfullfull", store.Secret{
		TokenHash: secret.TokenHash,
		Blob:      []byte("does not fit"),
		ExpiresAt: time.Now().Add(time.Hour),
	})
	assert.ErrorIs(t, err, store.ErrFull, "a full redis answers like a full memory store")

	mr.SetError("ERR something else")

	err = s.Store(t.Context(), "fullfullfull", secret)
	require.Error(t, err)
	assert.NotErrorIs(t, err, store.ErrFull, "only OOM is full")

	mr.SetError("")

	got, err := s.Take(t.Context(), "abcdefghijkl", secret.TokenHash)
	require.NoError(t, err)
	assert.Equal(t, secret.Blob, got.Blob)
}

func TestStore_ReleaseAfterExpiry(t *testing.T) {
	mr := miniredis.RunT(t)
	s := newTestStore(t, "redis://"+mr.Addr()+"/0")

	key := "embrr:abcdefghijkl"
	claim := newClaim()

	// A claimed value whose own expiry has passed while the claim's grace kept it.
	value := make([]byte, 0, headerSize+4)
	value = append(value, make([]byte, hashSize)...)
	value = binary.BigEndian.AppendUint64(value, uint64(time.Now().Add(-time.Second).UnixMilli()))
	value = append(value, claim[:]...)
	value = append(value, "blob"...)

	require.NoError(t, mr.Set(key, string(value)))
	mr.SetTTL(key, time.Minute)

	n, err := releaseScript.Run(t.Context(), s.client, []string{key}, claim[:]).Int()
	require.NoError(t, err)
	assert.Equal(t, 1, n)
	assert.False(t, mr.Exists(key), "the expired secret is deleted, and no empty value is left in its place")
}
