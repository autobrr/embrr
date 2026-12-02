// Package memory is the in-process store. Secrets live in a map and are gone when the process
// stops.
package memory

import (
	"bytes"
	"context"
	"crypto/subtle"
	"sync"
	"time"

	"github.com/autobrr/embrr/internal/store"

	"github.com/rs/zerolog"
)

const janitorInterval = time.Minute

// entryOverhead is what an entry costs beyond its blob: the map slot for the key and the Secret,
// the slots the map keeps free, and the id. Measured on Go 1.27 amd64 with 12 character ids and 30
// byte blobs, the heap grew by 171 to 250 bytes per entry, 32 of them the blob, depending on how
// full the map was. The cap therefore also bounds the number of entries, and with it the map,
// which never shrinks.
const entryOverhead = 256

// Store is safe for concurrent use. Expired secrets are invisible from the moment they expire, and
// the janitor frees their memory within a minute.
type Store struct {
	log zerolog.Logger

	m       sync.Mutex
	entries map[string]store.Secret
	size    int64
	maxSize int64

	now  func() time.Time
	stop chan struct{}
	done chan struct{}
	once sync.Once
}

var _ store.Store = (*Store)(nil)

// New returns a store that holds at most maxSize bytes, counting entryOverhead per secret on top of
// its blob, and starts its janitor. Close stops it. One entry's overhead is added to maxSize, so a
// store of maxSize bytes takes a blob of maxSize bytes.
func New(log zerolog.Logger, maxSize int64) *Store {
	return newStore(log, maxSize, time.Now)
}

func newStore(log zerolog.Logger, maxSize int64, now func() time.Time) *Store {
	s := &Store{
		log:     log.With().Str("module", "store").Str("store", "memory").Logger(),
		entries: map[string]store.Secret{},
		maxSize: maxSize + entryOverhead,
		now:     now,
		stop:    make(chan struct{}),
		done:    make(chan struct{}),
	}

	go s.janitor(janitorInterval)

	return s
}

func (s *Store) Store(_ context.Context, id string, secret store.Secret) error {
	s.m.Lock()
	defer s.m.Unlock()

	now := s.now()

	if e, ok := s.entries[id]; ok {
		if !expired(e, now) {
			if e.TokenHash == secret.TokenHash && e.ExpiresAt.Equal(secret.ExpiresAt) && bytes.Equal(e.Blob, secret.Blob) {
				return nil
			}

			return store.ErrExists
		}

		s.delete(id, e)
	}

	// A blob that is a slice of a larger buffer would keep all of it alive.
	if cap(secret.Blob) > len(secret.Blob) {
		secret.Blob = append(make([]byte, 0, len(secret.Blob)), secret.Blob...)
	}

	size := entrySize(secret)
	if s.size+size > s.maxSize {
		// Expired secrets still count until the janitor runs, so free them before giving up.
		s.deleteExpired(now)

		if s.size+size > s.maxSize {
			return store.ErrFull
		}
	}

	s.entries[id] = secret
	s.size += size

	return nil
}

func (s *Store) Peek(_ context.Context, id string, tokenHash store.TokenHash) (store.Info, error) {
	s.m.Lock()
	defer s.m.Unlock()

	e, ok := s.lookup(id, tokenHash)
	if !ok {
		return store.Info{}, store.ErrNotFound
	}

	return store.Info{ExpiresAt: e.ExpiresAt, Size: int64(len(e.Blob))}, nil
}

func (s *Store) Take(_ context.Context, id string, tokenHash store.TokenHash) (*store.Secret, error) {
	s.m.Lock()
	defer s.m.Unlock()

	e, ok := s.lookup(id, tokenHash)
	if !ok {
		return nil, store.ErrNotFound
	}

	s.delete(id, e)

	return &e, nil
}

func (s *Store) Ping(context.Context) error {
	return nil
}

// Close stops the janitor and drops every secret.
func (s *Store) Close() error {
	s.once.Do(func() {
		close(s.stop)
		<-s.done

		s.m.Lock()
		clear(s.entries)
		s.size = 0
		s.m.Unlock()
	})

	return nil
}

// lookup returns the entry for id when it is live and tokenHash matches. The caller holds s.m.
func (s *Store) lookup(id string, tokenHash store.TokenHash) (store.Secret, bool) {
	e, ok := s.entries[id]
	if !ok {
		return store.Secret{}, false
	}

	if expired(e, s.now()) {
		s.delete(id, e)
		return store.Secret{}, false
	}

	if subtle.ConstantTimeCompare(e.TokenHash[:], tokenHash[:]) != 1 {
		return store.Secret{}, false
	}

	return e, true
}

func (s *Store) delete(id string, e store.Secret) {
	delete(s.entries, id)
	s.size -= entrySize(e)
}

// entrySize is what the store counts for e.
func entrySize(e store.Secret) int64 {
	return int64(cap(e.Blob)) + entryOverhead
}

func (s *Store) deleteExpired(now time.Time) int {
	n := 0
	for id, e := range s.entries {
		if expired(e, now) {
			s.delete(id, e)
			n++
		}
	}

	return n
}

func (s *Store) janitor(interval time.Duration) {
	defer close(s.done)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-s.stop:
			return
		case <-ticker.C:
			s.m.Lock()
			n := s.deleteExpired(s.now())
			s.m.Unlock()

			if n > 0 {
				s.log.Trace().Int("count", n).Msg("deleted expired secrets")
			}
		}
	}
}

func expired(e store.Secret, now time.Time) bool {
	return !now.Before(e.ExpiresAt)
}
