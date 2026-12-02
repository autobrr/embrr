// Package storetest is the conformance suite every store adapter passes.
package storetest

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/autobrr/embrr/internal/store"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Factory returns a fresh, empty store and a function that moves the store's clock forward. The
// suite closes the store.
type Factory func(t *testing.T) (s store.Store, advance func(time.Duration))

// Run runs the suite against the stores newStore returns.
func Run(t *testing.T, newStore Factory) {
	hash := func(token string) store.TokenHash {
		return sha256.Sum256([]byte(token))
	}

	setup := func(t *testing.T) (store.Store, func(time.Duration)) {
		s, advance := newStore(t)
		t.Cleanup(func() { _ = s.Close() })

		return s, advance
	}

	newSecret := func(token string, ttl time.Duration) store.Secret {
		return store.Secret{
			TokenHash: hash(token),
			Blob:      []byte("blob for " + token),
			ExpiresAt: time.Now().Add(ttl).Truncate(time.Second),
		}
	}

	t.Run("store_peek_take", func(t *testing.T) {
		s, _ := setup(t)
		secret := newSecret("token", time.Hour)

		require.NoError(t, s.Store(t.Context(), "id0000000001", secret))

		info, err := s.Peek(t.Context(), "id0000000001", hash("token"))
		require.NoError(t, err)
		assert.True(t, secret.ExpiresAt.Equal(info.ExpiresAt), "peek returns the expiry: want %s got %s", secret.ExpiresAt, info.ExpiresAt)
		assert.EqualValues(t, len(secret.Blob), info.Size, "peek returns the size of the blob")

		_, err = s.Peek(t.Context(), "id0000000001", hash("token"))
		require.NoError(t, err, "peek does not consume")

		got, err := s.Take(t.Context(), "id0000000001", hash("token"))
		require.NoError(t, err)
		assert.Equal(t, secret.Blob, got.Blob)
		assert.True(t, secret.ExpiresAt.Equal(got.ExpiresAt))

		_, err = s.Take(t.Context(), "id0000000001", hash("token"))
		assert.ErrorIs(t, err, store.ErrNotFound, "second take")

		_, err = s.Peek(t.Context(), "id0000000001", hash("token"))
		assert.ErrorIs(t, err, store.ErrNotFound, "peek after take")
	})

	t.Run("not_found", func(t *testing.T) {
		s, _ := setup(t)

		_, err := s.Peek(t.Context(), "missing00000", hash("token"))
		assert.ErrorIs(t, err, store.ErrNotFound)

		_, err = s.Take(t.Context(), "missing00000", hash("token"))
		assert.ErrorIs(t, err, store.ErrNotFound)
	})

	t.Run("wrong_token", func(t *testing.T) {
		s, _ := setup(t)
		require.NoError(t, s.Store(t.Context(), "id0000000002", newSecret("right", time.Hour)))

		_, err := s.Peek(t.Context(), "id0000000002", hash("wrong"))
		assert.ErrorIs(t, err, store.ErrNotFound)

		_, err = s.Take(t.Context(), "id0000000002", hash("wrong"))
		assert.ErrorIs(t, err, store.ErrNotFound)

		got, err := s.Take(t.Context(), "id0000000002", hash("right"))
		require.NoError(t, err, "a wrong token leaves the secret")
		assert.Equal(t, []byte("blob for right"), got.Blob)
	})

	t.Run("id_taken", func(t *testing.T) {
		s, _ := setup(t)
		require.NoError(t, s.Store(t.Context(), "id0000000003", newSecret("first", time.Hour)))

		err := s.Store(t.Context(), "id0000000003", newSecret("second", time.Hour))
		assert.ErrorIs(t, err, store.ErrExists)

		got, err := s.Take(t.Context(), "id0000000003", hash("first"))
		require.NoError(t, err, "the first secret is kept")
		assert.Equal(t, []byte("blob for first"), got.Blob)
	})

	t.Run("store_again", func(t *testing.T) {
		s, _ := setup(t)
		secret := newSecret("token", time.Hour)

		require.NoError(t, s.Store(t.Context(), "id0000000006", secret))
		require.NoError(t, s.Store(t.Context(), "id0000000006", secret), "a retried store of the same secret")

		got, err := s.Take(t.Context(), "id0000000006", hash("token"))
		require.NoError(t, err)
		assert.Equal(t, secret.Blob, got.Blob)

		_, err = s.Take(t.Context(), "id0000000006", hash("token"))
		assert.ErrorIs(t, err, store.ErrNotFound, "stored once")

		// Another secret with the same token and expiry is not the same secret.
		require.NoError(t, s.Store(t.Context(), "id0000000007", secret))

		other := secret
		other.Blob = []byte("another blob for token")

		err = s.Store(t.Context(), "id0000000007", other)
		assert.ErrorIs(t, err, store.ErrExists)
	})

	t.Run("expiry", func(t *testing.T) {
		s, advance := setup(t)
		require.NoError(t, s.Store(t.Context(), "id0000000004", newSecret("token", 2*time.Minute)))

		advance(time.Minute)

		_, err := s.Peek(t.Context(), "id0000000004", hash("token"))
		require.NoError(t, err)

		advance(2 * time.Minute)

		_, err = s.Peek(t.Context(), "id0000000004", hash("token"))
		assert.ErrorIs(t, err, store.ErrNotFound)

		_, err = s.Take(t.Context(), "id0000000004", hash("token"))
		assert.ErrorIs(t, err, store.ErrNotFound)

		err = s.Store(t.Context(), "id0000000004", newSecret("again", 3*time.Minute+time.Hour))
		assert.NoError(t, err, "an expired id can be used again")
	})

	t.Run("large_blob", func(t *testing.T) {
		s, _ := setup(t)

		secret := newSecret("token", time.Hour)
		secret.Blob = bytes.Repeat([]byte{0x00, 0xff, 0x01}, 1<<16)

		require.NoError(t, s.Store(t.Context(), "id0000000005", secret))

		info, err := s.Peek(t.Context(), "id0000000005", hash("token"))
		require.NoError(t, err)
		assert.EqualValues(t, len(secret.Blob), info.Size, "peek returns the size without the blob")

		got, err := s.Take(t.Context(), "id0000000005", hash("token"))
		require.NoError(t, err)
		assert.Equal(t, secret.Blob, got.Blob)
	})

	t.Run("concurrent_take", func(t *testing.T) {
		s, _ := setup(t)

		const ids = 20
		const takers = 8

		for i := range ids {
			require.NoError(t, s.Store(t.Context(), fmt.Sprintf("race%08d", i), newSecret("token", time.Hour)))
		}

		var wins [ids]atomic.Int32
		var wg sync.WaitGroup

		for i := range ids {
			for range takers {
				wg.Go(func() {
					_, err := s.Take(t.Context(), fmt.Sprintf("race%08d", i), hash("token"))
					if err == nil {
						wins[i].Add(1)
						return
					}

					assert.ErrorIs(t, err, store.ErrNotFound)
				})
			}
		}

		wg.Wait()

		for i := range ids {
			assert.EqualValuesf(t, 1, wins[i].Load(), "secret %d is taken exactly once", i)
		}
	})

	t.Run("ping", func(t *testing.T) {
		s, _ := setup(t)
		assert.NoError(t, s.Ping(t.Context()))
	})
}
