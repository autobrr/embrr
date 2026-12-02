package clientcmd

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/autobrr/embrr/internal/config"
	emhttp "github.com/autobrr/embrr/internal/http"
	"github.com/autobrr/embrr/internal/store/memory"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

const testMaxSecretSize = 4096

// testServer is a real embrr server on a test listener.
type testServer struct {
	// URL is the server URL a client is given, with the base path.
	URL string
	// Requests counts every request that reached the server, by method.
	posts atomic.Int32
	gets  atomic.Int32
	heads atomic.Int32
}

func startServer(t *testing.T, baseURL string) *testServer {
	t.Helper()

	return startServerWith(t, baseURL, func(*config.Config) {})
}

// startServerWith starts a server with the config that configure changes.
func startServerWith(t *testing.T, baseURL string, configure func(cfg *config.Config)) *testServer {
	t.Helper()

	cfg := config.DefaultConfig()
	cfg.Http.BaseURL = baseURL
	cfg.Limits.MaxSecretSize = testMaxSecretSize
	configure(cfg)

	mem := memory.New(zerolog.Nop(), 1<<24)
	t.Cleanup(func() { _ = mem.Close() })

	srv, err := emhttp.NewServer(zerolog.Nop(), cfg, mem)
	require.NoError(t, err)

	ts := &testServer{}

	handler := srv.Handler()
	counted := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/secrets") {
			switch r.Method {
			case http.MethodPost:
				ts.posts.Add(1)
			case http.MethodGet:
				ts.gets.Add(1)
			case http.MethodHead:
				ts.heads.Add(1)
			}
		}

		handler.ServeHTTP(w, r)
	})

	hs := httptest.NewServer(counted)
	t.Cleanup(hs.Close)

	ts.URL = hs.URL + strings.TrimSuffix(baseURL, "/")

	return ts
}

type result struct {
	code int
	out  string
	err  string
}

// harness runs the commands with its own streams, config directory and temp directory.
type harness struct {
	t       *testing.T
	env     map[string]string
	inTTY   bool
	outTTY  bool
	errTTY  bool
	confDir string
	tempDir string

	// exe is the binary update replaces, and releaseAPI where it looks for releases.
	exe        string
	releaseAPI string
}

func newHarness(t *testing.T) *harness {
	t.Helper()

	return &harness{
		t:       t,
		env:     map[string]string{},
		confDir: t.TempDir(),
		tempDir: t.TempDir(),
	}
}

func (h *harness) run(stdin string, args ...string) result {
	h.t.Helper()

	var out, errOut bytes.Buffer

	app := &App{
		In:     strings.NewReader(stdin),
		Out:    &out,
		Err:    &errOut,
		InTTY:  h.inTTY,
		OutTTY: h.outTTY,
		ErrTTY: h.errTTY,

		Getenv:        func(k string) string { return h.env[k] },
		UserConfigDir: func() (string, error) { return h.confDir, nil },
		TempDir:       h.tempDir,

		Executable: func() (string, error) { return h.exe, nil },
		ReleaseAPI: h.releaseAPI,
	}

	ctx := h.t.Context()
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	code := app.Run(ctx, args)

	return result{code: code, out: out.String(), err: errOut.String()}
}

func (h *harness) create(server, stdin string, args ...string) result {
	h.t.Helper()

	return h.run(stdin, append([]string{"create", "--server", server}, args...)...)
}
