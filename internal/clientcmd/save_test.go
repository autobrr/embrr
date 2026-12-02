package clientcmd

import (
	"encoding/json/v2"
	"strings"

	"github.com/autobrr/embrr/internal/client"
	"os"
	"path/filepath"
	"testing"

	"github.com/autobrr/embrr/pkg/secret"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSaveFile_Selection(t *testing.T) {
	t.Run("working directory by default", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)

		path, primary, err := saveFile("a.txt", "", []byte("1"), false, t.TempDir())
		require.NoError(t, err)
		require.NoError(t, primary)
		assert.Equal(t, "a.txt", path)
		assertFile(t, filepath.Join(dir, "a.txt"), "1")
	})

	t.Run("existing directory", func(t *testing.T) {
		dir := t.TempDir()

		path, primary, err := saveFile("a.txt", dir, []byte("1"), false, t.TempDir())
		require.NoError(t, err)
		require.NoError(t, primary)
		assert.Equal(t, filepath.Join(dir, "a.txt"), path)
	})

	t.Run("trailing slash makes the directory", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "new", "sub")

		path, _, err := saveFile("a.txt", dir+"/", []byte("1"), false, t.TempDir())
		require.NoError(t, err)
		assertFile(t, path, "1")
	})

	t.Run("exact path renames", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "other.bin")

		path, _, err := saveFile("a.txt", target, []byte("1"), false, t.TempDir())
		require.NoError(t, err)
		assert.Equal(t, target, path)
		assertFile(t, target, "1")
	})
}

func TestSaveFile_NeverOverwrites(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "report.pdf"), []byte("old"), 0o600))

	path, _, err := saveFile("report.pdf", dir, []byte("new1"), false, t.TempDir())
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(dir, "report (1).pdf"), path)

	path, _, err = saveFile("report.pdf", dir, []byte("new2"), false, t.TempDir())
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(dir, "report (2).pdf"), path)

	assertFile(t, filepath.Join(dir, "report.pdf"), "old")
	assertFile(t, filepath.Join(dir, "report (1).pdf"), "new1")
	assertFile(t, filepath.Join(dir, "report (2).pdf"), "new2")

	// An explicit path is not overwritten either.
	explicit := filepath.Join(dir, "report.pdf")

	path, _, err = saveFile("x", explicit, []byte("new3"), false, t.TempDir())
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(dir, "report (3).pdf"), path)
}

func TestSaveFile_Force(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.txt"), []byte("old content"), 0o644))

	path, primary, err := saveFile("a.txt", dir, []byte("new"), true, t.TempDir())
	require.NoError(t, err)
	require.NoError(t, primary)
	assert.Equal(t, filepath.Join(dir, "a.txt"), path)
	assertFile(t, path, "new")
}

func TestNumbered(t *testing.T) {
	assert.Equal(t, "a.tar.gz", numbered("a.tar.gz", 0))
	assert.Equal(t, "a.tar (1).gz", numbered("a.tar.gz", 1))
	assert.Equal(t, "noext (2)", numbered("noext", 2))
	assert.Equal(t, ".env (1)", numbered(".env", 1))
}

func TestSaveFile_FallbackKeepsTheSecret(t *testing.T) {
	temp := t.TempDir()

	// The parent of an exact path is missing, so the first write fails.
	target := filepath.Join(t.TempDir(), "missing", "out.bin")

	path, primary, err := saveFile("out.bin", target, []byte("precious"), false, temp)
	require.NoError(t, err)
	require.Error(t, primary)
	assert.Equal(t, temp, filepath.Dir(path))
	assertFile(t, path, "precious")

	info, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())

	assert.NoFileExists(t, target)
}

func TestSaveFile_BothFail(t *testing.T) {
	_, primary, err := saveFile("a", filepath.Join(t.TempDir(), "no", "a"), []byte("x"), false, filepath.Join(t.TempDir(), "gone"))
	require.Error(t, primary)
	require.Error(t, err)
}

func TestView_FallbackReport(t *testing.T) {
	ts := startServer(t, "/")
	h := newHarness(t)

	src := filepath.Join(t.TempDir(), "k.pem")
	require.NoError(t, os.WriteFile(src, []byte("key material"), 0o600))

	created := h.create(ts.URL, "", "--file", src, "--quiet")
	require.Equal(t, ExitOK, created.code, created.err)

	target := filepath.Join(t.TempDir(), "missing", "dir", "k.pem")

	res := h.run("", "view", "--json", "--output", target, created.out)
	assert.Equal(t, ExitError, res.code)
	assert.Contains(t, res.err, "saved to "+h.tempDir)

	var got viewResult
	require.NoError(t, json.Unmarshal([]byte(res.out), &got))
	require.NotNil(t, got.File)
	assert.Equal(t, h.tempDir, filepath.Dir(got.File.Path))

	data, err := os.ReadFile(got.File.Path)
	require.NoError(t, err)
	assert.Equal(t, "key material", string(data))
}

func TestView_TextWriteFailureFallsBack(t *testing.T) {
	ts := startServer(t, "/")
	h := newHarness(t)

	created := h.create(ts.URL, "", "--text", "lost?", "--quiet")
	require.Equal(t, ExitOK, created.code, created.err)

	var errOut strings.Builder

	a := &App{
		Out:           failingWriter{},
		Err:           &errOut,
		Getenv:        func(string) string { return "" },
		UserConfigDir: func() (string, error) { return "", os.ErrNotExist },
		TempDir:       h.tempDir,
	}

	code := a.Run(t.Context(), []string{"view", created.out})
	assert.Equal(t, ExitError, code)
	assert.Contains(t, errOut.String(), "text saved to "+h.tempDir)

	entries, err := os.ReadDir(h.tempDir)
	require.NoError(t, err)
	require.Len(t, entries, 1)

	data, err := os.ReadFile(filepath.Join(h.tempDir, entries[0].Name()))
	require.NoError(t, err)
	assert.Equal(t, "lost?", string(data))
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, os.ErrClosed }

func TestView_FileNameIsSanitised(t *testing.T) {
	ts := startServer(t, "/")
	h := newHarness(t)

	// A hostile sender can put a path in the name; the client of the library sanitises on decode, so
	// seal one by hand to prove the file stays in the target directory.
	key := secret.NewKey()

	envelope, err := secret.Envelope{File: &secret.File{Name: "../../evil.txt", MIME: "text/plain", Data: []byte("x")}}.Encode()
	require.NoError(t, err)

	blob, err := secret.Seal(key, envelope)
	require.NoError(t, err)

	created, err := client.New(ts.URL, "test").Create(t.Context(), key.AccessToken(), blob, 0)
	require.NoError(t, err)

	link, err := secret.NewLink(ts.URL, created.ID, key, "")
	require.NoError(t, err)

	dir := t.TempDir()
	t.Chdir(dir)

	res := h.run("", "view", link.String())
	require.Equal(t, ExitOK, res.code, res.err)
	assertFile(t, filepath.Join(dir, "evil.txt"), "x")
}

func assertFile(t *testing.T, path, content string) {
	t.Helper()

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, content, string(data))

	info, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm(), path)
}
