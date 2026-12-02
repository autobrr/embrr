package clientcmd

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/autobrr/embrr/internal/config"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func forEachBase(t *testing.T, fn func(t *testing.T, ts *testServer)) {
	t.Helper()

	for _, baseURL := range []string{"/", "/embrr/"} {
		t.Run(baseURL, func(t *testing.T) {
			fn(t, startServer(t, baseURL))
		})
	}
}

func TestE2E_TextRoundTrip(t *testing.T) {
	forEachBase(t, func(t *testing.T, ts *testServer) {
		h := newHarness(t)

		// The newline and the non-ASCII text must survive byte for byte.
		text := "hunter2 é世\n"

		created := h.create(ts.URL, "", "--text", text, "--quiet")
		require.Equal(t, ExitOK, created.code, created.err)

		link := strings.TrimSpace(created.out)
		assert.Equal(t, 1, strings.Count(created.out, "\n"))
		assert.Contains(t, link, "/s/")

		viewed := h.run("", "view", link)
		require.Equal(t, ExitOK, viewed.code, viewed.err)
		assert.Equal(t, text, viewed.out)
		assert.Empty(t, viewed.err)

		second := h.run("", "view", link)
		assert.Equal(t, ExitError, second.code)
		assert.Contains(t, second.err, "not found")
		assert.Empty(t, second.out)
	})
}

func TestE2E_PipeAndStdinLink(t *testing.T) {
	forEachBase(t, func(t *testing.T, ts *testServer) {
		h := newHarness(t)

		created := h.create(ts.URL, "from a pipe", "--quiet")
		require.Equal(t, ExitOK, created.code, created.err)

		viewed := h.run("  "+created.out+"\n\n", "view")
		require.Equal(t, ExitOK, viewed.code, viewed.err)
		assert.Equal(t, "from a pipe", viewed.out)
	})
}

func TestE2E_FileRoundTrip(t *testing.T) {
	forEachBase(t, func(t *testing.T, ts *testServer) {
		h := newHarness(t)

		src := filepath.Join(t.TempDir(), "notes.txt")
		content := []byte("line one\nline two\x00\xff")
		require.NoError(t, os.WriteFile(src, content, 0o644))

		created := h.create(ts.URL, "", "--file", src, "--quiet")
		require.Equal(t, ExitOK, created.code, created.err)

		dest := t.TempDir()
		t.Chdir(dest)

		viewed := h.run("", "view", strings.TrimSpace(created.out))
		require.Equal(t, ExitOK, viewed.code, viewed.err)
		assert.Empty(t, viewed.out)
		assert.Contains(t, viewed.err, filepath.Join(dest, "notes.txt"))

		got, err := os.ReadFile(filepath.Join(dest, "notes.txt"))
		require.NoError(t, err)
		assert.Equal(t, content, got)

		info, err := os.Stat(filepath.Join(dest, "notes.txt"))
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
	})
}

func TestE2E_TextAndFile(t *testing.T) {
	forEachBase(t, func(t *testing.T, ts *testServer) {
		h := newHarness(t)

		src := filepath.Join(t.TempDir(), "data.bin")
		require.NoError(t, os.WriteFile(src, []byte{1, 2, 3, 4}, 0o600))

		created := h.create(ts.URL, "", "--text", "the passphrase", "--file", src, "--quiet")
		require.Equal(t, ExitOK, created.code, created.err)

		out := t.TempDir()

		viewed := h.run("", "view", "--output", out+"/", strings.TrimSpace(created.out))
		require.Equal(t, ExitOK, viewed.code, viewed.err)
		assert.Equal(t, "the passphrase", viewed.out)

		got, err := os.ReadFile(filepath.Join(out, "data.bin"))
		require.NoError(t, err)
		assert.Equal(t, []byte{1, 2, 3, 4}, got)
	})
}

func TestE2E_FileOnlyWithEmptyText(t *testing.T) {
	ts := startServer(t, "/")
	h := newHarness(t)

	src := filepath.Join(t.TempDir(), "a.json")
	require.NoError(t, os.WriteFile(src, []byte(`{"a":1}`), 0o600))

	created := h.create(ts.URL, "", "--file", src, "--json")
	require.Equal(t, ExitOK, created.code, created.err)

	var result createResult
	require.NoError(t, json.Unmarshal([]byte(created.out), &result))
	assert.True(t, result.HasFile)

	viewed := h.run("", "view", "--json", "--output", t.TempDir()+"/", result.URL)
	require.Equal(t, ExitOK, viewed.code, viewed.err)

	var got viewResult
	require.NoError(t, json.Unmarshal([]byte(viewed.out), &got))
	require.NotNil(t, got.File)
	assert.Equal(t, "a.json", got.File.Name)
	assert.Equal(t, "application/json", got.File.MIME)
	assert.Equal(t, 7, got.File.Size)
	assert.Empty(t, got.Text)
	assert.True(t, filepath.IsAbs(got.File.Path))
}

func TestE2E_OutputToStdout(t *testing.T) {
	ts := startServer(t, "/")
	h := newHarness(t)

	src := filepath.Join(t.TempDir(), "x.bin")
	require.NoError(t, os.WriteFile(src, []byte("raw\x00bytes"), 0o600))

	created := h.create(ts.URL, "", "--file", src, "--text", "note", "--quiet")
	require.Equal(t, ExitOK, created.code, created.err)

	t.Chdir(t.TempDir())

	viewed := h.run("", "view", "--output", "-", strings.TrimSpace(created.out))
	require.Equal(t, ExitOK, viewed.code, viewed.err)
	assert.Equal(t, "raw\x00bytes", viewed.out)
	assert.Equal(t, "note", viewed.err)

	entries, err := os.ReadDir(".")
	require.NoError(t, err)
	assert.Empty(t, entries)
}

func TestE2E_PeekDoesNotConsume(t *testing.T) {
	forEachBase(t, func(t *testing.T, ts *testServer) {
		h := newHarness(t)

		created := h.create(ts.URL, "", "--text", "x", "--ttl", "2h", "--json")
		require.Equal(t, ExitOK, created.code, created.err)

		var result createResult
		require.NoError(t, json.Unmarshal([]byte(created.out), &result))

		for range 2 {
			peeked := h.run("", "view", "--peek", result.URL)
			require.Equal(t, ExitOK, peeked.code, peeked.err)
			assert.Contains(t, peeked.out, "still there")
		}

		peeked := h.run("", "view", "--peek", "--json", result.URL)
		require.Equal(t, ExitOK, peeked.code, peeked.err)

		var p peekResult
		require.NoError(t, json.Unmarshal([]byte(peeked.out), &p))
		assert.True(t, p.Available)
		assert.Equal(t, result.ExpiresAt, p.ExpiresAt)
		assert.Zero(t, ts.gets.Load())

		viewed := h.run("", "view", result.URL)
		require.Equal(t, ExitOK, viewed.code, viewed.err)
		assert.Equal(t, "x", viewed.out)

		gone := h.run("", "view", "--peek", result.URL)
		assert.Equal(t, ExitError, gone.code)

		goneJSON := h.run("", "view", "--peek", "--json", result.URL)
		assert.Equal(t, ExitError, goneJSON.code)
		assert.JSONEq(t, `{"schema":1,"available":false}`, goneJSON.out)
	})
}

func TestE2E_WrongKeyFailsWithoutConsuming(t *testing.T) {
	ts := startServer(t, "/")
	h := newHarness(t)

	created := h.create(ts.URL, "", "--text", "keep me", "--quiet")
	require.Equal(t, ExitOK, created.code, created.err)

	link := strings.TrimSpace(created.out)
	base, _, _ := strings.Cut(link, "#")

	// A different but well-formed key.
	tampered := base + "#" + strings.Repeat("A", 43)

	failed := h.run("", "view", tampered)
	assert.Equal(t, ExitError, failed.code)
	assert.Contains(t, failed.err, "key in the link is wrong")

	viewed := h.run("", "view", link)
	require.Equal(t, ExitOK, viewed.code, viewed.err)
	assert.Equal(t, "keep me", viewed.out)
}

func TestE2E_Limits(t *testing.T) {
	ts := startServer(t, "/")
	h := newHarness(t)

	t.Run("oversize text", func(t *testing.T) {
		before := ts.posts.Load()

		res := h.create(ts.URL, "", "--text", strings.Repeat("a", testMaxSecretSize))
		assert.Equal(t, ExitError, res.code)
		assert.Contains(t, res.err, "more than the 4.0 KiB")
		assert.Equal(t, before, ts.posts.Load())
	})

	t.Run("oversize stdin", func(t *testing.T) {
		before := ts.posts.Load()

		res := h.create(ts.URL, strings.Repeat("a", 10*testMaxSecretSize))
		assert.Equal(t, ExitError, res.code)
		assert.Equal(t, before, ts.posts.Load())
	})

	t.Run("oversize file", func(t *testing.T) {
		src := filepath.Join(t.TempDir(), "big.bin")
		require.NoError(t, os.WriteFile(src, make([]byte, 2*testMaxSecretSize), 0o600))

		before := ts.posts.Load()

		res := h.create(ts.URL, "", "--file", src)
		assert.Equal(t, ExitError, res.code)
		assert.Contains(t, res.err, "this server takes")
		assert.Equal(t, before, ts.posts.Load())
	})

	t.Run("just under the limit", func(t *testing.T) {
		res := h.create(ts.URL, "", "--text", strings.Repeat("a", testMaxSecretSize-29-1), "--quiet")
		assert.Equal(t, ExitOK, res.code, res.err)
	})

	for _, ttl := range []string{"10s", "8d", "169h"} {
		t.Run("ttl "+ttl, func(t *testing.T) {
			before := ts.posts.Load()

			res := h.create(ts.URL, "", "--text", "x", "--ttl", ttl)
			assert.Equal(t, ExitUsage, res.code)
			assert.Contains(t, res.err, "at least 1m, at most 7d")
			assert.Equal(t, before, ts.posts.Load())
		})
	}

	t.Run("ttl is sent", func(t *testing.T) {
		res := h.create(ts.URL, "", "--text", "x", "--ttl", "90m", "--json")
		require.Equal(t, ExitOK, res.code, res.err)

		var got createResult
		require.NoError(t, json.Unmarshal([]byte(res.out), &got))
		assert.EqualValues(t, 5400, got.TTLSeconds)

		expires, err := time.Parse(time.RFC3339, got.ExpiresAt)
		require.NoError(t, err)
		assert.WithinDuration(t, time.Now().Add(90*time.Minute), expires, time.Minute)
	})

	t.Run("default ttl is the servers", func(t *testing.T) {
		res := h.create(ts.URL, "", "--text", "x", "--json")
		require.Equal(t, ExitOK, res.code, res.err)

		var got createResult
		require.NoError(t, json.Unmarshal([]byte(res.out), &got))
		assert.EqualValues(t, 86400, got.TTLSeconds)
	})
}

func TestE2E_LangInLink(t *testing.T) {
	ts := startServer(t, "/embrr/")
	h := newHarness(t)

	res := h.create(ts.URL, "", "--text", "x", "--lang", "pt-BR", "--quiet")
	require.Equal(t, ExitOK, res.code, res.err)
	assert.Contains(t, res.out, "/embrr/s/")
	assert.Contains(t, res.out, "?lng=pt-BR#")

	viewed := h.run("", "view", res.out)
	require.Equal(t, ExitOK, viewed.code, viewed.err)
}

func TestE2E_ServerFromEnvAndConfigFile(t *testing.T) {
	ts := startServer(t, "/embrr/")

	t.Run("env", func(t *testing.T) {
		h := newHarness(t)
		h.env[envServer] = ts.URL

		res := h.run("", "create", "--text", "x", "--quiet")
		require.Equal(t, ExitOK, res.code, res.err)
	})

	t.Run("config file", func(t *testing.T) {
		h := newHarness(t)
		require.NoError(t, os.MkdirAll(filepath.Join(h.confDir, "embrr"), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(h.confDir, "embrr", "config.toml"), []byte("# embrr\nserver = \""+ts.URL+"/\"\n"), 0o600))

		res := h.run("", "create", "--text", "x", "--quiet")
		require.Equal(t, ExitOK, res.code, res.err)
	})

	t.Run("flag beats env and file", func(t *testing.T) {
		h := newHarness(t)
		h.env[envServer] = "http://127.0.0.1:1"

		res := h.run("", "create", "--server", ts.URL, "--text", "x", "--quiet")
		require.Equal(t, ExitOK, res.code, res.err)
	})

	t.Run("env beats file", func(t *testing.T) {
		h := newHarness(t)
		h.env[envServer] = ts.URL

		path := filepath.Join(t.TempDir(), "c.toml")
		require.NoError(t, os.WriteFile(path, []byte(`server = "http://127.0.0.1:1"`), 0o600))

		res := h.run("", "create", "--config", path, "--text", "x", "--quiet")
		require.Equal(t, ExitOK, res.code, res.err)
	})
}

func TestE2E_HumanOutputOnTerminal(t *testing.T) {
	ts := startServer(t, "/")
	h := newHarness(t)
	h.outTTY, h.errTTY, h.inTTY = true, true, true

	h.env["NO_COLOR"] = "1"

	res := h.create(ts.URL, "", "--text", "x")
	require.Equal(t, ExitOK, res.code, res.err)
	assert.Contains(t, res.err, "Secret created.")
	assert.NotContains(t, res.err, "\x1b")
	assert.Equal(t, 1, strings.Count(res.out, "\n"))
	assert.True(t, strings.HasPrefix(res.out, "http://"))

	delete(h.env, "NO_COLOR")

	res = h.create(ts.URL, "", "--text", "x")
	require.Equal(t, ExitOK, res.code, res.err)
	assert.Contains(t, res.err, "\x1b[")
	assert.NotContains(t, res.out, "\x1b")

	viewed := h.run("", "view", res.out)
	require.Equal(t, ExitOK, viewed.code, viewed.err)
	assert.Equal(t, "x\n", viewed.out)
}

func TestE2E_MaxSize(t *testing.T) {
	ts := startServer(t, "/")
	h := newHarness(t)

	src := filepath.Join(t.TempDir(), "big.bin")
	require.NoError(t, os.WriteFile(src, make([]byte, 2000), 0o600))

	t.Run("over the limit", func(t *testing.T) {
		created := h.create(ts.URL, "", "--file", src, "--quiet")
		require.Equal(t, ExitOK, created.code, created.err)

		t.Chdir(t.TempDir())

		link := strings.TrimSpace(created.out)
		gets := ts.gets.Load()

		viewed := h.run("", "view", "--max-size", "1KiB", link)
		assert.Equal(t, ExitError, viewed.code)
		assert.Contains(t, viewed.err, "larger than 1.0 KiB")
		assert.Contains(t, viewed.err, "--max-size")
		assert.Contains(t, viewed.err, "still on the server")
		assert.Equal(t, gets, ts.gets.Load(), "refused before the download")

		viewed = h.run("", "view", "--max-size", "4KiB", link)
		require.Equal(t, ExitOK, viewed.code, "the secret was not consumed: %s", viewed.err)
		assert.FileExists(t, "big.bin")
	})

	t.Run("within the limit", func(t *testing.T) {
		created := h.create(ts.URL, "", "--file", src, "--quiet")
		require.Equal(t, ExitOK, created.code, created.err)

		t.Chdir(t.TempDir())

		viewed := h.run("", "view", "--max-size", "4kb", strings.TrimSpace(created.out))
		require.Equal(t, ExitOK, viewed.code, viewed.err)
		assert.FileExists(t, "big.bin")
	})
}

func TestE2E_OverQuota(t *testing.T) {
	// One secret of any size per client.
	ts := startServerWith(t, "/", func(cfg *config.Config) {
		cfg.Limits.Client.MaxStored = testMaxSecretSize
	})
	h := newHarness(t)

	first := h.create(ts.URL, "", "--text", "one", "--quiet")
	require.Equal(t, ExitOK, first.code, first.err)

	second := h.create(ts.URL, "", "--text", "two", "--quiet")
	assert.Equal(t, ExitError, second.code)
	assert.Contains(t, second.err, "over the server's limit for your address")
	assert.Contains(t, second.err, "4.0 KiB", "the limit, in the server's words")
	assert.Empty(t, second.out)

	viewed := h.run("", "view", strings.TrimSpace(first.out))
	require.Equal(t, ExitOK, viewed.code, viewed.err)

	third := h.create(ts.URL, "", "--text", "three", "--quiet")
	assert.Equal(t, ExitOK, third.code, "a viewed secret frees its room: %s", third.err)
}
