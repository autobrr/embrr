package application

import (
	"context"
	"net"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/autobrr/embrr/internal/config"

	"github.com/alicebob/miniredis/v2"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_openStore(t *testing.T) {
	cfg := config.DefaultConfig().Storage

	st, err := openStore(t.Context(), zerolog.Nop(), cfg, 1<<20)
	require.NoError(t, err)
	assert.NoError(t, st.Ping(t.Context()))
	assert.NoError(t, st.Close())

	mr := miniredis.RunT(t)
	cfg.Type = config.StorageTypeRedis
	cfg.Redis.URL = "redis://" + mr.Addr()

	st, err = openStore(t.Context(), zerolog.Nop(), cfg, 1<<20)
	require.NoError(t, err)
	assert.NoError(t, st.Ping(t.Context()))
	assert.NoError(t, st.Close())

	cfg.Type = "disk"
	_, err = openStore(t.Context(), zerolog.Nop(), cfg, 1<<20)
	assert.Error(t, err)
}

func freePort(t *testing.T) int {
	t.Helper()

	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer l.Close()

	return l.Addr().(*net.TCPAddr).Port
}

func TestApp_Run(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Http.Port = freePort(t)
	cfg.Logs.Level = "error"

	ctx, cancel := context.WithCancel(t.Context())

	done := make(chan error, 1)
	go func() {
		done <- New(cfg).Run(ctx)
	}()

	url := "http://127.0.0.1:" + strconv.Itoa(cfg.Http.Port) + "/api/healthz/readiness"

	require.Eventually(t, func() bool {
		resp, err := http.Get(url)
		if err != nil {
			return false
		}
		defer resp.Body.Close()

		return resp.StatusCode == http.StatusOK
	}, 5*time.Second, 20*time.Millisecond)

	cancel()

	select {
	case err := <-done:
		assert.NoError(t, err, "a cancelled context is a clean shutdown")
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after cancel")
	}
}

func TestApp_Run_ShutdownDelay(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Http.Port = freePort(t)
	cfg.Http.ShutdownDelay = time.Second
	cfg.Logs.Level = "error"

	ctx, cancel := context.WithCancel(t.Context())

	done := make(chan error, 1)
	go func() {
		done <- New(cfg).Run(ctx)
	}()

	base := "http://127.0.0.1:" + strconv.Itoa(cfg.Http.Port) + "/api/"

	// Without keep-alive, so no connection the client dialed and never used holds up Shutdown, which
	// counts a connection that has not sent a request as busy for its first 5 seconds.
	client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}

	status := func(path string) int {
		resp, err := client.Get(base + path)
		if err != nil {
			return 0
		}
		defer resp.Body.Close()

		return resp.StatusCode
	}

	require.Eventually(t, func() bool {
		return status("healthz/readiness") == http.StatusOK
	}, 5*time.Second, 20*time.Millisecond)

	stopped := time.Now()
	cancel()

	require.Eventually(t, func() bool {
		return status("healthz/readiness") == http.StatusServiceUnavailable
	}, 500*time.Millisecond, 10*time.Millisecond, "readiness fails before the server stops")

	assert.Equal(t, http.StatusOK, status("v1/config"), "requests are still served during the delay")

	select {
	case err := <-done:
		assert.NoError(t, err)
		assert.GreaterOrEqual(t, time.Since(stopped), cfg.Http.ShutdownDelay)
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after the delay")
	}

	assert.Zero(t, status("healthz/liveness"), "the server is gone")
}
