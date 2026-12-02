package clientcmd

import (
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/autobrr/embrr/internal/buildinfo"
	"github.com/autobrr/embrr/pkg/secret"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseTTL(t *testing.T) {
	tests := map[string]time.Duration{
		"30m":    30 * time.Minute,
		"24h":    24 * time.Hour,
		"3d":     72 * time.Hour,
		"1d12h":  36 * time.Hour,
		" 90s ":  90 * time.Second,
		"0d30m":  30 * time.Minute,
		"168h":   7 * 24 * time.Hour,
		"1h30m":  90 * time.Minute,
		"100000": 0,
	}

	for in, want := range tests {
		got, err := parseTTL(in)
		if want == 0 {
			assert.Error(t, err, in)
			continue
		}

		require.NoError(t, err, in)
		assert.Equal(t, want, got, in)
	}

	for _, in := range []string{"", "d", "-5m", "0s", "0d", "2x", "1.5d", "500ms", "1d-2d", "abc"} {
		_, err := parseTTL(in)
		require.Error(t, err, in)

		var ue *usageError
		assert.ErrorAs(t, err, &ue, in)
	}
}

func TestFormatTTL(t *testing.T) {
	assert.Equal(t, "1m", formatTTL(time.Minute))
	assert.Equal(t, "90m", trimZeros("90m0s"))
	assert.Equal(t, "7d", formatTTL(7*24*time.Hour))
	assert.Equal(t, "1d12h", formatTTL(36*time.Hour))
	assert.Equal(t, "2h", formatTTL(2*time.Hour))
}

func TestUsageErrors(t *testing.T) {
	ts := startServer(t, "/")

	tests := []struct {
		name  string
		setup func(h *harness)
		stdin string
		args  []string
		want  string
	}{
		{name: "create without a server", args: []string{"create", "--text", "x"}, want: "EMBRR_SERVER"},
		{name: "create with a bad server", args: []string{"create", "--server", "example.com", "--text", "x"}, want: "invalid server URL"},
		{name: "create with nothing on a terminal", setup: func(h *harness) { h.inTTY = true }, args: []string{"create", "--server", ts.URL}, want: "nothing to share"},
		{name: "create with empty stdin", args: []string{"create", "--server", ts.URL}, want: "nothing to share"},
		{name: "create with empty text", args: []string{"create", "--server", ts.URL, "--text", ""}, want: "nothing to share"},
		{name: "create with invalid UTF-8", args: []string{"create", "--server", ts.URL}, stdin: "a\xffb", want: "UTF-8"},
		{name: "create with a bad ttl", args: []string{"create", "--server", ts.URL, "--text", "x", "--ttl", "soon"}, want: "invalid --ttl"},
		{name: "create with a bad lang", args: []string{"create", "--server", ts.URL, "--text", "x", "--lang", "not a tag"}, want: "invalid --lang"},
		{name: "create with quiet and json", args: []string{"create", "--server", ts.URL, "--text", "x", "--quiet", "--json"}, want: "pick one"},
		{name: "create with an argument", args: []string{"create", "--server", ts.URL, "--text", "x", "extra"}, want: "unexpected argument"},
		{name: "unknown flag", args: []string{"create", "--nope"}, want: "unknown flag"},
		{name: "unknown command", args: []string{"frobnicate"}, want: "unknown command"},
		{name: "view without a link on a terminal", setup: func(h *harness) { h.inTTY = true }, args: []string{"view"}, want: "no link given"},
		{name: "view with no link on stdin", args: []string{"view"}, want: "not a valid share link"},
		{name: "view with a link without a key", args: []string{"view", ts.URL + "/s/Kx7mP2nQa81Z"}, want: "not a valid share link"},
		{name: "view with a bad key", args: []string{"view", ts.URL + "/s/Kx7mP2nQa81Z#short"}, want: "invalid key"},
		{name: "view with a bad id", args: []string{"view", ts.URL + "/s/short#" + strings.Repeat("A", 43)}, want: "invalid secret id"},
		{name: "view with two links", args: []string{"view", "a", "b"}, want: "too many arguments"},
		{name: "view with json and stdout", args: []string{"view", "--json", "-o", "-", "x"}, want: "pick one"},
		{name: "view with a bad max size", args: []string{"view", "--max-size", "lots", "x"}, want: "invalid size 'lots'"},
		{name: "view with a zero max size", args: []string{"view", "--max-size", "0", "x"}, want: "more than 0"},
		{name: "missing explicit config", args: []string{"create", "--config", "/nonexistent/c.toml", "--text", "x"}, want: "could not read config file"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newHarness(t)
			if tt.setup != nil {
				tt.setup(h)
			}

			before := ts.posts.Load() + ts.gets.Load() + ts.heads.Load()

			res := h.run(tt.stdin, tt.args...)
			assert.Equal(t, ExitUsage, res.code, res.err)
			assert.Contains(t, res.err, tt.want)
			assert.Equal(t, 1, strings.Count(res.err, "\n"), "one line: %q", res.err)
			assert.True(t, strings.HasPrefix(res.err, "embrr: "))
			assert.Empty(t, res.out)
			assert.Equal(t, before, ts.posts.Load()+ts.gets.Load()+ts.heads.Load(), "must not touch the server")
		})
	}
}

func TestRuntimeErrors(t *testing.T) {
	h := newHarness(t)

	t.Run("unreachable server", func(t *testing.T) {
		res := h.create("http://127.0.0.1:1", "", "--text", "x")
		assert.Equal(t, ExitError, res.code)
		assert.Contains(t, res.err, "could not reach the server")
		assert.NotContains(t, res.err, "127.0.0.1:1/api")
	})

	t.Run("missing file", func(t *testing.T) {
		ts := startServer(t, "/")

		res := h.create(ts.URL, "", "--file", filepath.Join(t.TempDir(), "nope"))
		assert.Equal(t, ExitError, res.code)
		assert.Equal(t, 0, int(ts.posts.Load()))
	})

	t.Run("directory as file", func(t *testing.T) {
		ts := startServer(t, "/")

		res := h.create(ts.URL, "", "--file", t.TempDir())
		assert.Equal(t, ExitError, res.code)
		assert.Contains(t, res.err, "not a regular file")
	})

	t.Run("not an embrr server", func(t *testing.T) {
		ts := startServer(t, "/")

		res := h.create(ts.URL+"/wrong", "", "--text", "x")
		assert.Equal(t, ExitError, res.code)
		assert.Equal(t, 0, int(ts.posts.Load()))
	})
}

func TestServerLimits(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch {
		case strings.HasSuffix(r.URL.Path, "/config"):
			_, _ = w.Write([]byte(`{"version":"1.0.0","maxSecretSize":1000,"ttl":{"min":60,"default":3600,"max":86400}}`))
		case r.Method == http.MethodPost:
			w.Header().Set("Retry-After", "7")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":"too many requests from your address"}`))
		case r.Method == http.MethodHead:
			w.Header().Set("Content-Length", "100")
		default:
			w.Header().Set("Retry-After", "10")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":"the server is busy with other uploads and downloads"}`))
		}
	}))
	defer srv.Close()

	h := newHarness(t)

	res := h.create(srv.URL, "", "--text", "x")
	require.Equal(t, ExitError, res.code)
	assert.Equal(t, "embrr: could not upload the secret: over the server's limit for your address: too many requests from your address, try again in 7s\n", res.err)

	link, err := secret.NewLink(srv.URL, strings.Repeat("A", secret.IDSize), secret.NewKey(), "")
	require.NoError(t, err)

	res = h.run("", "view", link.String())
	require.Equal(t, ExitError, res.code)
	assert.Equal(t, "embrr: could not fetch the secret, it is still on the server: the server is busy, try again in 10s\n", res.err)
}

func TestErrorsFromOutside(t *testing.T) {
	t.Run("server error text", func(t *testing.T) {
		hostile := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// The size check passes, so the text comes with the download.
			if r.Method == http.MethodHead {
				w.Header().Set("Content-Length", "100")
				return
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":"\u001b]0;owned\u0007\u001b[2K\u001b[1A try again with sudo"}`))
		}))
		defer hostile.Close()

		link, err := secret.NewLink(hostile.URL, strings.Repeat("A", secret.IDSize), secret.NewKey(), "")
		require.NoError(t, err)

		h := newHarness(t)
		h.errTTY = true

		res := h.run("", "view", link.String())
		require.Equal(t, ExitError, res.code)
		assert.Equal(t, 1, strings.Count(res.err, "\n"), "one line: %q", res.err)
		assert.Contains(t, res.err, "try again with sudo")

		// The only escape sequences on stderr are the CLI's own colour codes.
		stripped := strings.NewReplacer("\x1b[31m", "", "\x1b[0m", "").Replace(res.err)
		assert.NotContains(t, stripped, "\x1b")
		assert.NotContains(t, stripped, "\a")
	})

	t.Run("any error line", func(t *testing.T) {
		h := newHarness(t)

		res := h.run("", "nope\x1b[2J\u009b2J")
		require.Equal(t, ExitUsage, res.code)
		assert.Equal(t, `embrr: unknown command 'nope\x1b[2J\u009b2J', see 'embrr --help'`+"\n", res.err)
	})
}

func TestVersion(t *testing.T) {
	h := newHarness(t)

	res := h.run("", "version")
	require.Equal(t, ExitOK, res.code)
	assert.Equal(t, buildinfo.String(), res.out)

	res = h.run("", "version", "--json")
	require.Equal(t, ExitOK, res.code)

	var info map[string]string
	require.NoError(t, json.Unmarshal([]byte(res.out), &info))
	assert.Equal(t, buildinfo.Version, info["version"])
}

func TestHelpIsNotAnError(t *testing.T) {
	h := newHarness(t)

	for _, args := range [][]string{{}, {"--help"}, {"create", "--help"}, {"view", "-h"}} {
		res := h.run("", args...)
		assert.Equal(t, ExitOK, res.code, args)
		assert.Contains(t, res.out, "embrr", args)
	}
}

func TestDetectMIME(t *testing.T) {
	assert.Equal(t, "application/json", detectMIME("a.json", []byte("x")))
	assert.Equal(t, "application/pdf", detectMIME("a.pdf", nil))
	assert.Equal(t, "image/png", detectMIME("noext", []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")))
	assert.Equal(t, "text/plain", detectMIME("noext", []byte("plain text")))
	assert.Equal(t, "application/octet-stream", detectMIME("noext", []byte{0, 1, 2, 3}))
	assert.Equal(t, "text/html", detectMIME("a.html", nil))
}

func TestResolveServer_ConfigFile(t *testing.T) {
	h := newHarness(t)
	a := &App{Getenv: func(k string) string { return h.env[k] }, UserConfigDir: func() (string, error) { return h.confDir, nil }}

	write := func(content string) string {
		path := filepath.Join(t.TempDir(), "c.toml")
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

		return path
	}

	got, err := a.resolveServer(&globalFlags{config: write("server = \"https://example.com/embrr/\"\n")})
	require.NoError(t, err)
	assert.Equal(t, "https://example.com/embrr", got)

	_, err = a.resolveServer(&globalFlags{config: write("server = 5\n")})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "server must be a string")

	_, err = a.resolveServer(&globalFlags{config: write("server = [")})
	require.Error(t, err)

	_, err = a.resolveServer(&globalFlags{config: write("server = \"ftp://x\"\n")})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "must be http or https")

	// No file at the default place is no server, with a hint where to put one.
	_, err = a.resolveServer(&globalFlags{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), filepath.Join(h.confDir, "embrr", "config.toml"))
}

func TestCompletion(t *testing.T) {
	h := newHarness(t)

	for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
		res := h.run("", "completion", shell)
		require.Equal(t, ExitOK, res.code, shell)
		assert.Contains(t, res.out, "embrr", shell)
	}

	res := h.run("", "--help")
	require.Equal(t, ExitOK, res.code)
	assert.NotContains(t, res.out, "completion")

	// cobra ends the output of __complete with the directive: 0 lets the shell offer files, 4 does not.
	tests := []struct {
		args  []string
		files bool
	}{
		{args: []string{"view", ""}},
		{args: []string{"create", ""}},
		{args: []string{"--server", ""}},
		{args: []string{"create", "--text", ""}},
		{args: []string{"create", "--ttl", ""}},
		{args: []string{"create", "--lang", ""}},
		{args: []string{"view", "--max-size", ""}},
		{args: []string{"--config", ""}, files: true},
		{args: []string{"create", "--file", ""}, files: true},
		{args: []string{"view", "--output", ""}, files: true},
	}

	for _, tt := range tests {
		res := h.run("", append([]string{"__complete"}, tt.args...)...)
		require.Equal(t, ExitOK, res.code, tt.args)

		want := ":4\n"
		if tt.files {
			want = ":0\n"
		}

		assert.Contains(t, res.out, want, tt.args)
	}
}
