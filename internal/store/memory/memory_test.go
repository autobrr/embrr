package memory

import (
	"fmt"
	"runtime"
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
	// Room for 10 bytes of blobs in two secrets.
	s, advance := newTestStore(10 + entryOverhead)
	defer s.Close()

	secret := func(size int, ttl time.Duration) store.Secret {
		return store.Secret{Blob: make([]byte, size), ExpiresAt: time.Now().Add(ttl)}
	}

	require.NoError(t, s.Store(t.Context(), "a", secret(6, time.Minute)))
	assert.ErrorIs(t, s.Store(t.Context(), "b", secret(5, time.Hour)), store.ErrFull)
	require.NoError(t, s.Store(t.Context(), "c", secret(4, time.Hour)))
	assert.EqualValues(t, 10+2*entryOverhead, s.size)

	// Taking a secret frees its room.
	_, err := s.Take(t.Context(), "c", store.TokenHash{})
	require.NoError(t, err)
	assert.EqualValues(t, 6+entryOverhead, s.size)

	// So does expiry, without waiting for the janitor.
	advance(2 * time.Minute)
	require.NoError(t, s.Store(t.Context(), "d", secret(10, time.Hour)))
	assert.EqualValues(t, 10+entryOverhead, s.size)
	assert.Len(t, s.entries, 1)
}

func TestStore_TakesBlobOfMaxSize(t *testing.T) {
	s, _ := newTestStore(1 << 20)
	defer s.Close()

	require.NoError(t, s.Store(t.Context(), "a", store.Secret{Blob: make([]byte, 1<<20), ExpiresAt: time.Now().Add(time.Hour)}))
	assert.ErrorIs(t, s.Store(t.Context(), "b", store.Secret{Blob: make([]byte, 1), ExpiresAt: time.Now().Add(time.Hour)}), store.ErrFull)
}

// A blob that is a slice of a larger buffer is copied, so the buffer is not kept alive behind a
// size the store does not count.
func TestStore_ClipsBlob(t *testing.T) {
	s, _ := newTestStore(1 << 20)
	defer s.Close()

	buf := make([]byte, 4096)
	copy(buf, "blob")

	require.NoError(t, s.Store(t.Context(), "a", store.Secret{Blob: buf[:4], ExpiresAt: time.Now().Add(time.Hour)}))
	assert.EqualValues(t, 4+entryOverhead, s.size)

	got, err := s.Take(t.Context(), "a", store.TokenHash{})
	require.NoError(t, err)
	assert.Equal(t, []byte("blob"), got.Blob)
	assert.Equal(t, 4, cap(got.Blob))
}

// The heap the stored secrets hold stays within what the store counts, so maxSize bounds memory
// for many small secrets too.
func TestStore_CountsWhatItRetains(t *testing.T) {
	const secrets = 20_000

	s, _ := newTestStore(1 << 30)
	defer s.Close()

	heap := func() uint64 {
		runtime.GC()

		var m runtime.MemStats
		runtime.ReadMemStats(&m)

		return m.HeapAlloc
	}

	expiresAt := time.Now().Add(time.Hour).UTC()

	before := heap()

	for i := range secrets {
		// The smallest blob, cut from a larger buffer as a body reader leaves it.
		blob := make([]byte, 4096)[:30]

		require.NoError(t, s.Store(t.Context(), fmt.Sprintf("id%010d", i), store.Secret{Blob: blob, ExpiresAt: expiresAt}))
	}

	retained := heap() - before

	s.m.Lock()
	counted := s.size
	s.m.Unlock()

	assert.LessOrEqual(t, retained, uint64(counted), "the store counts %d KiB and retains %d KiB", counted>>10, retained>>10)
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
