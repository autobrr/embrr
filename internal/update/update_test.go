package update_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/autobrr/embrr/internal/update"
	"github.com/autobrr/embrr/internal/update/updatetest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestArchiveName(t *testing.T) {
	assert.Equal(t, "embrr_v0.2.0_linux_amd64.tar.gz", update.ArchiveName("v0.2.0", "linux", "amd64"))
	assert.Equal(t, "embrr_v0.2.0_darwin_arm64.tar.gz", update.ArchiveName("v0.2.0", "darwin", "arm64"))
	assert.Equal(t, "embrr_v0.2.0_windows_amd64.zip", update.ArchiveName("v0.2.0", "windows", "amd64"))
}

func TestNewer(t *testing.T) {
	tests := []struct {
		version string
		current string
		want    bool
	}{
		{"v0.2.0", "v0.1.0", true},
		{"v0.10.0", "v0.9.0", true},
		{"v1.0.0", "v1.0.0-rc.1", true},
		{"v0.2.0", "v0.2.0", false},
		{"v0.1.0", "v0.2.0", false},
		{"v0.2.0", "v0.3.0-rc.1", false},
		{"v0.2.0", "dev", false},
		{"v0.2.0", "", false},
		{"latest", "v0.1.0", false},
	}

	for _, tt := range tests {
		assert.Equal(t, tt.want, update.Newer(tt.version, tt.current), "%s over %s", tt.version, tt.current)
	}
}

func TestLatest(t *testing.T) {
	gh := updatetest.Start(t, "v0.2.0", "linux", "amd64", []byte("new"))

	release, err := update.New(gh.API, "v0.1.0").Latest(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "v0.2.0", release.Version)
	assert.Equal(t, gh.URL+"/autobrr/embrr/releases/tag/v0.2.0", release.URL)
	assert.Equal(t, "embrr/v0.1.0", gh.UserAgent.Load())
}

func TestLatestNoRelease(t *testing.T) {
	gh := updatetest.Start(t, "", "linux", "amd64", nil)

	_, err := update.New(gh.API, "v0.1.0").Latest(t.Context())
	assert.ErrorIs(t, err, update.ErrNoRelease)
}

func TestLatestNotAVersion(t *testing.T) {
	gh := updatetest.Start(t, "nightly", "linux", "amd64", []byte("new"))

	_, err := update.New(gh.API, "v0.1.0").Latest(t.Context())
	assert.EqualError(t, err, "the latest release is tagged 'nightly', which is not a version")
}

func TestLatestRateLimited(t *testing.T) {
	reset := time.Now().Add(20 * time.Minute)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-RateLimit-Remaining", "0")
		w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(reset.Unix(), 10))
		w.WriteHeader(http.StatusForbidden)
	}))
	t.Cleanup(srv.Close)

	_, err := update.New(srv.URL, "v0.1.0").Latest(t.Context())
	assert.EqualError(t, err, "GitHub's API limit for this address is used up, try again after "+reset.Local().Format("15:04"))
}

func TestLatestServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "<html>unicorn</html>", http.StatusBadGateway)
	}))
	t.Cleanup(srv.Close)

	_, err := update.New(srv.URL, "v0.1.0").Latest(t.Context())
	assert.EqualError(t, err, "GitHub answered 502 Bad Gateway")
}

func TestDownload(t *testing.T) {
	for _, goos := range []string{"linux", "windows"} {
		t.Run(goos, func(t *testing.T) {
			gh := updatetest.Start(t, "v0.2.0", goos, "arm64", []byte("new"))
			api := update.New(gh.API, "v0.1.0")

			release, err := api.Latest(t.Context())
			require.NoError(t, err)

			binary, err := api.Download(t.Context(), release, goos, "arm64")
			require.NoError(t, err)
			assert.Equal(t, "new", string(binary))

			_, err = api.Download(t.Context(), release, "plan9", "arm64")
			assert.EqualError(t, err, "release v0.2.0 has no build for plan9/arm64")
		})
	}
}

func TestDownloadRefused(t *testing.T) {
	tests := map[string]struct {
		change func(gh *updatetest.GitHub)
		want   string
	}{
		"changed after the checksum": {
			change: func(gh *updatetest.GitHub) {
				gh.Archive = updatetest.TarGz(t, map[string][]byte{"embrr": []byte("changed")})
			},
			want: "embrr_v0.2.0_linux_amd64.tar.gz does not match its checksum in checksums.txt, the download is broken or was changed",
		},
		"no checksums": {
			change: func(gh *updatetest.GitHub) { gh.NoChecksums = true },
			want:   "release v0.2.0 has no checksums.txt to check the download against",
		},
		"binary in a subdirectory": {
			change: func(gh *updatetest.GitHub) {
				gh.Archive = updatetest.TarGz(t, map[string][]byte{"completions/embrr": []byte("new")})
				gh.Checksummed = gh.Archive
			},
			want: "the archive holds no embrr",
		},
		"empty binary": {
			change: func(gh *updatetest.GitHub) {
				gh.Archive = updatetest.TarGz(t, map[string][]byte{"embrr": nil})
				gh.Checksummed = gh.Archive
			},
			want: "the binary in the archive is empty",
		},
		"not an archive": {
			change: func(gh *updatetest.GitHub) {
				gh.Archive = []byte("this is not a gzip archive")
				gh.Checksummed = gh.Archive
			},
			want: "could not read the archive: gzip: invalid header",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			gh := updatetest.Start(t, "v0.2.0", "linux", "amd64", []byte("new"))
			tt.change(gh)

			api := update.New(gh.API, "v0.1.0")

			release, err := api.Latest(t.Context())
			require.NoError(t, err)

			_, err = api.Download(t.Context(), release, "linux", "amd64")
			assert.EqualError(t, err, tt.want)
		})
	}
}

func TestDownloadZipWithoutBinary(t *testing.T) {
	gh := updatetest.Start(t, "v0.2.0", "windows", "amd64", []byte("new"))
	gh.Archive = updatetest.Zip(t, map[string][]byte{"embrr": []byte("new")})
	gh.Checksummed = gh.Archive

	api := update.New(gh.API, "v0.1.0")

	release, err := api.Latest(t.Context())
	require.NoError(t, err)

	_, err = api.Download(t.Context(), release, "windows", "amd64")
	assert.EqualError(t, err, "the archive holds no embrr.exe")
}

func TestReplace(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "embrr")
	require.NoError(t, os.WriteFile(path, []byte("old"), 0o750))

	require.NoError(t, update.Replace(path, []byte("new"), "linux"))

	assertFile(t, path, "new", 0o750)
	assertDir(t, dir, "embrr")
}

// TestReplaceWindows runs the Windows way on any system: the renames are the same, only Windows
// needs them.
func TestReplaceWindows(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "embrr.exe")
	require.NoError(t, os.WriteFile(path, []byte("old"), 0o640))

	require.NoError(t, update.Replace(path, []byte("new"), "windows"))

	assertFile(t, path, "new", 0o640)
	assertFile(t, path+".old", "old", 0o640)
	assertDir(t, dir, "embrr.exe", "embrr.exe.old")

	// The next update takes the place of the binary the last one moved aside.
	require.NoError(t, update.Replace(path, []byte("newer"), "windows"))

	assertFile(t, path, "newer", 0o640)
	assertFile(t, path+".old", "new", 0o640)
	assertDir(t, dir, "embrr.exe", "embrr.exe.old")
}

func TestReplaceMissing(t *testing.T) {
	err := update.Replace(filepath.Join(t.TempDir(), "embrr"), []byte("new"), "linux")
	assert.ErrorContains(t, err, "could not read the binary to replace")
}

func assertFile(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, content, string(data))

	info, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, mode, info.Mode().Perm())
}

func assertDir(t *testing.T, dir string, names ...string) {
	t.Helper()

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)

	got := make([]string, 0, len(entries))
	for _, e := range entries {
		got = append(got, e.Name())
	}

	assert.ElementsMatch(t, names, got)
}
