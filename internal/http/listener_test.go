package http

import (
	"context"
	"net"
	"net/http"
	"testing"
	"testing/fstest"
	"time"

	"github.com/autobrr/embrr/internal/store/memory"

	"github.com/rs/zerolog"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLimitListener(t *testing.T) {
	inner, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	l := newLimitListener(inner, 2)
	defer l.Close()

	accepted := make(chan net.Conn, 3)
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				close(accepted)
				return
			}

			accepted <- conn
		}
	}()

	for range 3 {
		conn, err := net.Dial("tcp", inner.Addr().String())
		require.NoError(t, err, "the kernel takes the connection into its backlog")
		defer conn.Close()
	}

	first := <-accepted
	<-accepted

	select {
	case <-accepted:
		t.Fatal("a third connection was accepted past the cap")
	case <-time.After(100 * time.Millisecond):
	}

	require.NoError(t, first.Close())
	_ = first.Close()

	select {
	case conn := <-accepted:
		require.NotNil(t, conn, "the waiting connection is accepted once one closes")
	case <-time.After(2 * time.Second):
		t.Fatal("the waiting connection was not accepted")
	}

	assert.Len(t, l.(*limitListener).slots, 2, "a second close of one connection freed no second slot")

	// Close ends an Accept that waits for a slot.
	require.NoError(t, l.Close())

	select {
	case _, ok := <-accepted:
		assert.False(t, ok)
	case <-time.After(2 * time.Second):
		t.Fatal("Accept still waits after Close")
	}
}

func TestLimitListener_Off(t *testing.T) {
	inner, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer inner.Close()

	assert.Same(t, inner, newLimitListener(inner, 0))
}

func TestServer_MaxConnections(t *testing.T) {
	cfg := testConfig(t, "/")
	cfg.Http.Port = 0
	cfg.Http.MaxConnections = 1

	s, err := newServer(zerolog.Nop(), cfg, memory.New(zerolog.Nop(), 1<<20), fstest.MapFS{})
	require.NoError(t, err)
	require.NoError(t, s.Listen())

	go func() { _ = s.Serve() }()
	t.Cleanup(func() { _ = s.Shutdown(context.Background()) })

	addr := s.listener.Addr().String()

	// One connection that sends nothing holds the only slot.
	idle, err := net.Dial("tcp", addr)
	require.NoError(t, err)

	done := make(chan int, 1)
	go func() {
		client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}

		resp, err := client.Get("http://" + addr + "/api/healthz/liveness")
		if err != nil {
			done <- 0
			return
		}
		_ = resp.Body.Close()

		done <- resp.StatusCode
	}()

	select {
	case <-done:
		t.Fatal("a second connection was served past the cap")
	case <-time.After(200 * time.Millisecond):
	}

	require.NoError(t, idle.Close())

	select {
	case status := <-done:
		assert.Equal(t, http.StatusOK, status, "served once the first connection closed")
	case <-time.After(5 * time.Second):
		t.Fatal("the waiting request was not served")
	}
}
