package http

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/autobrr/embrr/internal/config"
	"github.com/autobrr/embrr/internal/store"
	"github.com/autobrr/embrr/pkg/secret"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// heapAlloc is signed, since the heap may shrink between two calls when garbage of an earlier test
// is collected.
func heapAlloc() int64 {
	runtime.GC()

	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return int64(m.HeapAlloc)
}

func TestReadBody(t *testing.T) {
	body := bytes.Repeat([]byte("0123456789abcdef"), 10_000)

	tests := []struct {
		name     string
		r        io.Reader
		sizeHint int
		want     []byte
	}{
		{name: "exact_hint", r: bytes.NewReader(body), sizeHint: len(body), want: body},
		{name: "hint_above_body", r: bytes.NewReader(body), sizeHint: 4 * len(body), want: body},
		{name: "hint_below_body", r: bytes.NewReader(body), sizeHint: 100, want: body},
		{name: "one_byte_reads", r: iotest.OneByteReader(bytes.NewReader(body)), sizeHint: len(body), want: body},
		{name: "data_with_eof", r: iotest.DataErrReader(bytes.NewReader(body)), sizeHint: len(body), want: body},
		{name: "small", r: bytes.NewReader(body[:30]), sizeHint: 30, want: body[:30]},
		{name: "empty", r: bytes.NewReader(nil), sizeHint: 1024, want: []byte{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// The buffer never grows past what grow was asked for.
			var asked, largest int

			got, err := readBody(tt.r, tt.sizeHint, func(n int) bool {
				asked += n
				largest = max(largest, n)

				return true
			})
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
			assert.Equal(t, len(got), cap(got), "no spare capacity")
			assert.GreaterOrEqual(t, asked, len(got), "every byte of buffer was asked for")
			assert.LessOrEqual(t, asked, max(2*len(got), tt.sizeHint, readBufferSize), "at most twice what arrived, or the hint")
			assert.LessOrEqual(t, largest, max(len(got), readBufferSize), "no step larger than what has arrived")
		})
	}

	anySize := func(int) bool { return true }

	_, err := readBody(iotest.TimeoutReader(bytes.NewReader(body)), len(body), anySize)
	assert.ErrorIs(t, err, iotest.ErrTimeout)

	// A budget that runs out while the buffer grows ends the read.
	room := len(body) / 2

	_, err = readBody(bytes.NewReader(body), len(body), func(n int) bool {
		room -= n

		return room >= 0
	})
	assert.ErrorIs(t, err, errNoRoom)

	_, err = readBody(bytes.NewReader(body), len(body), func(int) bool { return false })
	assert.ErrorIs(t, err, errNoRoom, "not even the first buffer")
}

// An upload that declares the largest size and then sends nothing holds the first buffer only, not
// what it declared, in memory and in the byte budget. Together these uploads declare four times
// the budget, and a real upload still gets through while they wait.
func TestSecretHandler_UploadMemoryFollowsBody(t *testing.T) {
	cfg := config.DefaultConfig()
	// All uploads come from one address and all of them must be in progress at once.
	cfg.Limits.Client.MaxTransfers = 0
	cfg.Limits.Client.MaxStored = 0
	ts := newTestServer(t, cfg, nil, nil)

	const uploads = 32

	require.Greater(t, uploads*int64(cfg.Limits.MaxSecretSize), 2*int64(cfg.Limits.MaxInFlight))

	before := heapAlloc()

	writers := make([]*io.PipeWriter, 0, uploads)
	done := make(chan struct{}, uploads)

	for range uploads {
		pr, pw := io.Pipe()
		writers = append(writers, pw)

		r := httptest.NewRequest(http.MethodPost, "/api/v1/secrets", pr)
		r.ContentLength = int64(cfg.Limits.MaxSecretSize)
		r.Header.Set(headerToken, secret.NewKey().AccessToken().String())

		go func() {
			ts.handler.ServeHTTP(httptest.NewRecorder(), r)
			done <- struct{}{}
		}()
	}

	time.Sleep(200 * time.Millisecond)

	held := heapAlloc() - before

	ts.secrets.budget.m.Lock()
	reserved := ts.secrets.budget.used
	ts.secrets.budget.m.Unlock()

	assert.Equal(t, int64(uploads*readBufferSize), reserved, "each upload reserves its first buffer")

	key := secret.NewKey()
	w := ts.do(t, http.MethodPost, "api/v1/secrets", key.AccessToken().String(), bytes.NewReader(newBlob(t, key, "hello")))
	assert.Equal(t, http.StatusCreated, w.Code, "uploads that sent nothing do not keep others out")

	for _, pw := range writers {
		_ = pw.Close()
	}

	for range uploads {
		<-done
	}

	assert.Less(t, held, int64(2<<20), "%d uploads that sent no body hold %d KiB", uploads, held>>10)
	assert.Zero(t, ts.secrets.budget.used, "every reservation is released")
}

// The budget can run out while an upload that was let in is still arriving. The upload is refused
// then, and gives back what it held.
func TestSecretHandler_UploadRunsOutOfBudget(t *testing.T) {
	ts := newTestServer(t, config.DefaultConfig(), nil, nil)

	key := secret.NewKey()
	blob := newBlob(t, key, strings.Repeat("x", 3*readBufferSize))

	// The body fits when the upload starts, and the room is gone before all of it has arrived.
	body := &hookReader{r: bytes.NewReader(blob), after: readBufferSize, hook: func() {
		require.True(t, ts.secrets.budget.reserve(ts.secrets.budget.max-2*readBufferSize))
	}}

	r := httptest.NewRequest(http.MethodPost, "/api/v1/secrets", body)
	r.ContentLength = int64(len(blob))
	r.Header.Set(headerToken, key.AccessToken().String())

	w := httptest.NewRecorder()
	ts.handler.ServeHTTP(w, r)

	assertAPIError(t, w, http.StatusServiceUnavailable)
	assert.Equal(t, "10", w.Header().Get("Retry-After"))
	assert.Equal(t, ts.secrets.budget.max-2*readBufferSize, ts.secrets.budget.used, "the upload gave back what it held")
}

// hookReader calls hook once, when after bytes have been read.
type hookReader struct {
	r     io.Reader
	after int
	hook  func()
	n     int
}

func (h *hookReader) Read(p []byte) (int, error) {
	n, err := h.r.Read(p)

	if h.hook != nil && h.n < h.after && h.n+n >= h.after {
		h.hook()
		h.hook = nil
	}

	h.n += n

	return n, err
}

type recordingStore struct {
	serverStore
	stored chan store.Secret
}

func (s recordingStore) Store(_ context.Context, _ string, secret store.Secret) error {
	s.stored <- secret
	return nil
}

func TestSecretHandler_StoresBlobWithoutSpareCapacity(t *testing.T) {
	st := recordingStore{stored: make(chan store.Secret, 1)}
	ts := newTestServer(t, testConfig(t, "/"), st, nil)
	key := secret.NewKey()
	token := key.AccessToken().String()
	blob := newBlob(t, key, "x")

	for _, body := range []io.Reader{bytes.NewReader(blob), onlyReader{bytes.NewReader(blob)}} {
		w := ts.do(t, http.MethodPost, "api/v1/secrets", token, body)
		require.Equal(t, http.StatusCreated, w.Code)

		got := <-st.stored
		assert.Equal(t, blob, got.Blob)
		assert.Equal(t, len(got.Blob), cap(got.Blob))
	}
}
