package http

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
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
			got, err := readBody(tt.r, tt.sizeHint)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
			assert.Equal(t, len(got), cap(got), "no spare capacity")
		})
	}

	_, err := readBody(iotest.TimeoutReader(bytes.NewReader(body)), len(body))
	assert.ErrorIs(t, err, iotest.ErrTimeout)
}

// An upload that declares the largest size and then sends nothing holds the first buffer only, not
// what it declared.
func TestSecretHandler_UploadMemoryFollowsBody(t *testing.T) {
	cfg := config.DefaultConfig()
	// All uploads come from one address and all of them must be in progress at once.
	cfg.Limits.Client.MaxTransfers = 0
	ts := newTestServer(t, cfg, nil, nil)

	const uploads = 8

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

	for _, pw := range writers {
		_ = pw.Close()
	}

	for range uploads {
		<-done
	}

	assert.Less(t, held, int64(1<<20), "%d uploads that sent no body hold %d KiB", uploads, held>>10)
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
