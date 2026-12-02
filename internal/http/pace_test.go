package http

import (
	"bufio"
	"bytes"
	"encoding/json/v2"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/autobrr/embrr/internal/config"
	"github.com/autobrr/embrr/internal/store/memory"
	"github.com/autobrr/embrr/pkg/secret"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPace_Deadline(t *testing.T) {
	p := defaultPace()
	start := time.Now()

	assert.Equal(t, start.Add(p.idle), p.deadline(start, start, 0), "a new transfer gets the idle timeout")

	// The largest secret never falls behind the rate on a slow mobile link of 50 KB/s, nor on a 2G
	// link of 15 KB/s, where a cut download would be a lost secret.
	const size = 26 << 20

	for _, rate := range []float64{50_000, 15_000} {
		for elapsed := time.Duration(0); ; elapsed += time.Second {
			done := min(int64(elapsed.Seconds()*rate), size)
			now := start.Add(elapsed)

			require.Truef(t, p.deadline(start, now, done).After(now), "behind at %s with %d bytes at %.0f B/s", elapsed, done, rate)

			if done == size {
				break
			}
		}
	}

	// No transfer of the largest secret outlasts two hours.
	assert.Less(t, p.deadline(start, start.Add(2*time.Hour), size).Sub(start), 2*time.Hour)

	// A byte a second falls behind once the grace and the first chunk are used up.
	behind := start.Add(p.grace + time.Duration(float64(p.chunk)/float64(p.minRate)*float64(time.Second)))
	now := behind.Add(time.Second)
	done := int64(now.Sub(start).Seconds())

	assert.True(t, p.deadline(start, now, done).Before(now), "a trickle is cut")
}

// testPace cuts a transfer after 200ms without a byte, or once it falls behind 1000 bytes a second
// after 100ms.
var testPace = pace{idle: 200 * time.Millisecond, grace: 100 * time.Millisecond, minRate: 1000, chunk: 100}

// newPacedServer runs the API on a real listener, which has the connection deadlines a recorder
// lacks.
func newPacedServer(t *testing.T, maxSecretSize int) (*testServer, string) {
	t.Helper()

	cfg := testConfig(t, "/")
	cfg.Limits.MaxSecretSize = config.Size(maxSecretSize)
	cfg.Limits.MaxInFlight = config.Size(4 * maxSecretSize)
	cfg.Limits.Client.MaxStored = config.Size(4 * maxSecretSize)

	mem := memory.New(zerolog.Nop(), int64(2*maxSecretSize))
	t.Cleanup(func() { _ = mem.Close() })

	ts := newTestServer(t, cfg, mem, nil)
	ts.secrets.pace = testPace

	srv := httptest.NewServer(ts.handler)
	t.Cleanup(srv.Close)

	return ts, strings.TrimPrefix(srv.URL, "http://")
}

// assertReleased waits for the handler to give back what it reserved.
func assertReleased(t *testing.T, ts *testServer) {
	t.Helper()

	assert.Eventually(t, func() bool {
		ts.secrets.budget.m.Lock()
		used := ts.secrets.budget.used
		ts.secrets.budget.m.Unlock()

		ts.secrets.transfers.m.Lock()
		active := len(ts.secrets.transfers.active)
		ts.secrets.transfers.m.Unlock()

		return used == 0 && active == 0
	}, 2*time.Second, 10*time.Millisecond, "the reservation is released")
}

func readStatus(t *testing.T, conn net.Conn) int {
	t.Helper()

	require.NoError(t, conn.SetReadDeadline(time.Now().Add(5*time.Second)))

	resp, err := http.ReadResponse(bufio.NewReader(conn), nil)
	require.NoError(t, err)
	defer resp.Body.Close()

	return resp.StatusCode
}

func TestPace_StalledUpload(t *testing.T) {
	ts, addr := newPacedServer(t, 1<<20)

	conn, err := net.Dial("tcp", addr)
	require.NoError(t, err)
	defer conn.Close()

	start := time.Now()

	// Headers with a large Content-Length, then a few bytes, then nothing.
	fmt.Fprintf(conn, "POST /api/v1/secrets HTTP/1.1\r\nHost: embrr\r\n%s: %s\r\nContent-Length: %d\r\n\r\n\x01abc", headerToken, secret.NewKey().AccessToken(), 1<<20)

	assert.Equal(t, http.StatusRequestTimeout, readStatus(t, conn))
	assert.Less(t, time.Since(start), 2*time.Second, "cut by the idle deadline, not the server's read timeout")

	assertReleased(t, ts)
}

func TestPace_TrickleUpload(t *testing.T) {
	ts, addr := newPacedServer(t, 1<<20)

	conn, err := net.Dial("tcp", addr)
	require.NoError(t, err)
	defer conn.Close()

	fmt.Fprintf(conn, "POST /api/v1/secrets HTTP/1.1\r\nHost: embrr\r\n%s: %s\r\nContent-Length: %d\r\n\r\n", headerToken, secret.NewKey().AccessToken(), 1<<20)

	// A byte every 50ms is well inside the idle timeout, and a fiftieth of the minimum rate.
	stop := make(chan struct{})
	defer close(stop)

	go func() {
		for {
			select {
			case <-stop:
				return
			case <-time.After(50 * time.Millisecond):
				if _, err := conn.Write([]byte{1}); err != nil {
					return
				}
			}
		}
	}()

	start := time.Now()

	assert.Equal(t, http.StatusRequestTimeout, readStatus(t, conn))
	assert.Less(t, time.Since(start), 2*time.Second, "cut once it falls behind the rate")

	assertReleased(t, ts)
}

func TestPace_StalledDownload(t *testing.T) {
	// Larger than the socket buffers hold with the small receive buffer below, so the writes block.
	const size = 16 << 20

	ts, addr := newPacedServer(t, size+secret.MinBlobSize)

	key := secret.NewKey()
	blob := newBlob(t, key, strings.Repeat("x", size))

	w := ts.do(t, http.MethodPost, "api/v1/secrets", key.AccessToken().String(), bytes.NewReader(blob))
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	id := decodeJSON[storeResponse](t, w).ID

	conn, err := net.Dial("tcp", addr)
	require.NoError(t, err)
	defer conn.Close()

	// Linux would otherwise grow the receive buffer to tens of MiB on the loopback.
	require.NoError(t, conn.(*net.TCPConn).SetReadBuffer(16<<10))

	// Ask for the secret and never read the answer.
	fmt.Fprintf(conn, "GET /api/v1/secrets/%s HTTP/1.1\r\nHost: embrr\r\n%s: %s\r\n\r\n", id, headerToken, key.AccessToken())

	require.Eventually(t, func() bool {
		ts.secrets.budget.m.Lock()
		defer ts.secrets.budget.m.Unlock()

		return ts.secrets.budget.used > 0
	}, 2*time.Second, time.Millisecond, "the download starts")

	assertReleased(t, ts)
}

func TestPace_Transfers(t *testing.T) {
	ts, addr := newPacedServer(t, 1<<20)

	key := secret.NewKey()
	token := key.AccessToken().String()
	blob := newBlob(t, key, strings.Repeat("x", 100_000))

	req, err := http.NewRequest(http.MethodPost, "http://"+addr+"/api/v1/secrets", bytes.NewReader(blob))
	require.NoError(t, err)
	req.Header.Set(headerToken, token)

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var created storeResponse
	require.NoError(t, json.UnmarshalRead(resp.Body, &created))

	req, err = http.NewRequest(http.MethodGet, "http://"+addr+"/api/v1/secrets/"+created.ID, nil)
	require.NoError(t, err)
	req.Header.Set(headerToken, token)

	resp, err = http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	got, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	assert.Equal(t, blob, got, "a transfer that keeps up is not cut")

	assertReleased(t, ts)
}
