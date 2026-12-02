package memory

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/autobrr/embrr/internal/store"
	"github.com/autobrr/embrr/internal/store/storetest"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestStore returns a store on a clock that only moves when advance is called.
func newTestStore(maxSize int64) (*Store, func(time.Duration)) {
	start := time.Now()
	var offset atomic.Int64

	s := newStore(zerolog.Nop(), maxSize, func() time.Time {
		return start.Add(time.Duration(offset.Load()))
	})

	return s, func(d time.Duration) { offset.Add(int64(d)) }
}

func TestStore_Conformance(t *testing.T) {
	storetest.Run(t, func(t *testing.T) (store.Store, func(time.Duration)) {
		return newTestStore(1 << 30)
	})
}

func TestStore_Full(t *testing.T) {
	s, advance := newTestStore(10)
	defer s.Close()

	secret := func(size int, ttl time.Duration) store.Secret {
		return store.Secret{Blob: make([]byte, size), ExpiresAt: time.Now().Add(ttl)}
	}

	require.NoError(t, s.Store(t.Context(), "a", secret(6, time.Minute)))
	assert.ErrorIs(t, s.Store(t.Context(), "b", secret(5, time.Hour)), store.ErrFull)
	require.NoError(t, s.Store(t.Context(), "c", secret(4, time.Hour)))
	assert.EqualValues(t, 10, s.size)

	// Taking a secret frees its room.
	_, err := s.Take(t.Context(), "c", store.TokenHash{})
	require.NoError(t, err)
	assert.EqualValues(t, 6, s.size)

	// So does expiry, without waiting for the janitor.
	advance(2 * time.Minute)
	require.NoError(t, s.Store(t.Context(), "d", secret(10, time.Hour)))
	assert.EqualValues(t, 10, s.size)
	assert.Len(t, s.entries, 1)
}

func TestStore_Janitor(t *testing.T) {
	s, advance := newTestStore(1 << 20)

	require.NoError(t, s.Store(t.Context(), "a", store.Secret{Blob: []byte("x"), ExpiresAt: time.Now().Add(time.Minute)}))
	advance(time.Hour)

	s.m.Lock()
	n := s.deleteExpired(s.now())
	s.m.Unlock()
	assert.Equal(t, 1, n)
	assert.Zero(t, s.size)

	require.NoError(t, s.Close())
	require.NoError(t, s.Close(), "close twice")

	select {
	case <-s.done:
	default:
		t.Fatal("janitor still running after Close")
	}
}
