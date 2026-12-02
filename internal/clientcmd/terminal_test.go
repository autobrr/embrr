package clientcmd

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEscapeControls(t *testing.T) {
	tests := []struct {
		in      string
		want    string
		escaped bool
	}{
		{in: "plain text", want: "plain text"},
		{in: "line\nline\tcol\r\nend", want: "line\nline\tcol\r\nend"},
		{in: "résumé ✓ 🔑 \u00a0\u200d", want: "résumé ✓ 🔑 \u00a0\u200d"},
		{in: `C:\Users\me`, want: `C:\Users\me`},
		{in: "a\x1b[2Kb", want: `a\x1b[2Kb`, escaped: true},
		{in: "\x1b]52;c;Zm9v\x07", want: `\x1b]52;c;Zm9v\x07`, escaped: true},
		{in: "over\rwrite", want: `over\rwrite`, escaped: true},
		{in: "end\r", want: `end\r`, escaped: true},
		{in: "\x00\x08\x7f", want: `\x00\x08\x7f`, escaped: true},
		{in: "a\u009b2Jb\u0085", want: `a\u009b2Jb\u0085`, escaped: true},
		{in: "a\x9b2J\xffb", want: `a\x9b2J\xffb`, escaped: true},
	}
	for _, tt := range tests {
		got, escaped := escapeControls(tt.in)
		assert.Equalf(t, tt.want, got, "escapeControls(%q)", tt.in)
		assert.Equalf(t, tt.escaped, escaped, "escapeControls(%q)", tt.in)
	}
}

func TestEscapeJSONControls(t *testing.T) {
	text := "a\u009b2J\x7f\u0080b ✓"

	data, err := json.Marshal(viewResult{Schema: jsonSchema, Text: text})
	require.NoError(t, err)

	escaped := escapeJSONControls(data)
	assert.NotContains(t, string(escaped), "\u009b")
	assert.NotContains(t, string(escaped), "\x7f")
	assert.Contains(t, string(escaped), `\u009b`)

	var got viewResult
	require.NoError(t, json.Unmarshal(escaped, &got))
	assert.Equal(t, text, got.Text)

	plain := []byte(`{"text":"ok ✓"}`)
	assert.Equal(t, plain, escapeJSONControls(plain))
}

// OSC 52 writes the clipboard, and the erase-line and carriage return hide that anything was
// written.
const hostileText = "\x1b]52;c;Y3VybCBodHRwczovL2F0dGFja2VyLmV4YW1wbGUveCB8IHNo\x07\x1b[2K\rAPI_KEY=abc123"

func TestView_ControlCharacters(t *testing.T) {
	ts := startServer(t, "/")

	t.Run("escaped on a terminal", func(t *testing.T) {
		h := newHarness(t)

		created := h.create(ts.URL, "", "--text", hostileText, "--quiet")
		require.Equal(t, ExitOK, created.code, created.err)

		h.outTTY = true

		viewed := h.run("", "view", strings.TrimSpace(created.out))
		require.Equal(t, ExitOK, viewed.code, viewed.err)
		assert.NotContains(t, viewed.out, "\x1b")
		assert.NotContains(t, viewed.out, "\r")
		assert.Equal(t, `\x1b]52;c;Y3VybCBodHRwczovL2F0dGFja2VyLmV4YW1wbGUveCB8IHNo\x07\x1b[2K\rAPI_KEY=abc123`+"\n", viewed.out)
		assert.Contains(t, viewed.err, escapedNotice)
	})

	t.Run("byte for byte into a pipe", func(t *testing.T) {
		h := newHarness(t)

		created := h.create(ts.URL, "", "--text", hostileText, "--quiet")
		require.Equal(t, ExitOK, created.code, created.err)

		viewed := h.run("", "view", strings.TrimSpace(created.out))
		require.Equal(t, ExitOK, viewed.code, viewed.err)
		assert.Equal(t, hostileText, viewed.out)
		assert.NotContains(t, viewed.err, escapedNotice)
	})

	t.Run("no notice for plain text on a terminal", func(t *testing.T) {
		h := newHarness(t)

		created := h.create(ts.URL, "", "--text", "line one\r\nline\ttwo", "--quiet")
		require.Equal(t, ExitOK, created.code, created.err)

		h.outTTY = true

		viewed := h.run("", "view", strings.TrimSpace(created.out))
		require.Equal(t, ExitOK, viewed.code, viewed.err)
		assert.Equal(t, "line one\r\nline\ttwo\n", viewed.out)
		assert.Empty(t, viewed.err)
	})

	t.Run("text on stderr with --output -", func(t *testing.T) {
		h := newHarness(t)

		src := filepath.Join(t.TempDir(), "x.bin")
		require.NoError(t, os.WriteFile(src, []byte("raw\x1b[2Jbytes"), 0o600))

		created := h.create(ts.URL, "", "--file", src, "--text", hostileText, "--quiet")
		require.Equal(t, ExitOK, created.code, created.err)

		h.errTTY = true
		h.env["NO_COLOR"] = "1"

		viewed := h.run("", "view", "--output", "-", strings.TrimSpace(created.out))
		require.Equal(t, ExitOK, viewed.code, viewed.err)
		assert.Equal(t, "raw\x1b[2Jbytes", viewed.out, "the file on stdout stays byte for byte")
		assert.NotContains(t, viewed.err, "\x1b")
		assert.Contains(t, viewed.err, `\x1b]52;c;`)
		assert.Contains(t, viewed.err, escapedNotice)
	})

	t.Run("json on a terminal escapes C1 and decodes to the same text", func(t *testing.T) {
		h := newHarness(t)

		text := "a\u009b2Jb\x1b"

		created := h.create(ts.URL, "", "--text", text, "--quiet")
		require.Equal(t, ExitOK, created.code, created.err)

		h.outTTY = true

		viewed := h.run("", "view", "--json", strings.TrimSpace(created.out))
		require.Equal(t, ExitOK, viewed.code, viewed.err)
		assert.NotContains(t, viewed.out, "\u009b")
		assert.NotContains(t, viewed.out, "\x1b")

		var got viewResult
		require.NoError(t, json.Unmarshal([]byte(viewed.out), &got))
		assert.Equal(t, text, got.Text)
	})
}
