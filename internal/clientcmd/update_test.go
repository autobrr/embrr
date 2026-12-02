package clientcmd

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/autobrr/embrr/internal/buildinfo"
	"github.com/autobrr/embrr/internal/update"
	"github.com/autobrr/embrr/internal/update/updatetest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setBuild makes this binary the build of version that builtBy stamped, for one test.
func setBuild(t *testing.T, version, builtBy string) {
	t.Helper()

	oldVersion, oldBuiltBy := buildinfo.Version, buildinfo.BuiltBy
	buildinfo.Version, buildinfo.BuiltBy = version, builtBy

	t.Cleanup(func() { buildinfo.Version, buildinfo.BuiltBy = oldVersion, oldBuiltBy })
}

// install puts an old binary in a directory of its own, makes it the one update replaces, and
// serves v0.2.0 as the latest release.
func (h *harness) install() (string, *updatetest.GitHub) {
	h.t.Helper()

	path := filepath.Join(h.t.TempDir(), update.BinaryName(runtime.GOOS))
	require.NoError(h.t, os.WriteFile(path, []byte("old"), 0o755))

	gh := updatetest.Start(h.t, "v0.2.0", runtime.GOOS, runtime.GOARCH, []byte("new"))

	h.exe = path
	h.releaseAPI = gh.API

	return path, gh
}

func assertBinary(t *testing.T, path, content string) {
	t.Helper()

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, content, string(data))
}

func TestUpdate(t *testing.T) {
	setBuild(t, "v0.1.0", releaseBuilder)

	h := newHarness(t)
	path, gh := h.install()

	res := h.run("", "update")
	require.Equal(t, ExitOK, res.code, res.err)

	assertBinary(t, path, "new")
	assert.Empty(t, res.out)
	assert.Equal(t, "Downloading embrr v0.2.0 for "+runtime.GOOS+"/"+runtime.GOARCH+"\n"+
		"Updated embrr v0.1.0 to v0.2.0 at "+path+"\n"+
		"Release notes: "+gh.URL+"/autobrr/embrr/releases/tag/v0.2.0\n", res.err)
}

func TestUpdateFollowsSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need a privilege on Windows")
	}

	setBuild(t, "v0.1.0", releaseBuilder)

	h := newHarness(t)
	path, _ := h.install()

	link := filepath.Join(t.TempDir(), "embrr")
	require.NoError(t, os.Symlink(path, link))
	h.exe = link

	res := h.run("", "update")
	require.Equal(t, ExitOK, res.code, res.err)

	assertBinary(t, path, "new")

	target, err := os.Readlink(link)
	require.NoError(t, err)
	assert.Equal(t, path, target)
}

func TestUpdateUpToDate(t *testing.T) {
	tests := map[string]string{
		"v0.2.0":      "embrr v0.2.0 is the latest release.\n",
		"v0.3.0-rc.1": "embrr v0.3.0-rc.1 is newer than the latest release, v0.2.0.\n",
	}

	for version, want := range tests {
		t.Run(version, func(t *testing.T) {
			setBuild(t, version, releaseBuilder)

			h := newHarness(t)
			path, gh := h.install()

			res := h.run("", "update")
			require.Equal(t, ExitOK, res.code, res.err)

			assert.Equal(t, want, res.err)
			assert.Empty(t, res.out)
			assertBinary(t, path, "old")
			assert.Zero(t, gh.Downloads.Load())
		})
	}
}

func TestUpdateCheck(t *testing.T) {
	tests := []struct {
		name    string
		version string
		builtBy string
		want    string
	}{
		{
			name:    "release",
			version: "v0.1.0",
			builtBy: releaseBuilder,
			want:    "embrr v0.2.0 is out, this is v0.1.0: {release}\nRun 'embrr update' to install it.\n",
		},
		{
			name:    "go install",
			version: "v0.1.0",
			want:    "embrr v0.2.0 is out, this is v0.1.0: {release}\nRun '" + goInstall + "', or build it from source again.\n",
		},
		{
			name:    "source",
			version: "dev",
			want:    "The latest release is embrr v0.2.0, this is a build from source (dev): {release}\n",
		},
		{
			name:    "latest",
			version: "v0.2.0",
			builtBy: releaseBuilder,
			want:    "embrr v0.2.0 is the latest release.\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setBuild(t, tt.version, tt.builtBy)

			h := newHarness(t)
			path, gh := h.install()

			res := h.run("", "update", "--check")
			require.Equal(t, ExitOK, res.code, res.err)

			release := gh.URL + "/autobrr/embrr/releases/tag/v0.2.0"
			assert.Equal(t, strings.ReplaceAll(tt.want, "{release}", release), res.out)
			assert.Empty(t, res.err)
			assertBinary(t, path, "old")
			assert.Zero(t, gh.Downloads.Load())
		})
	}
}

func TestUpdateRefusesSourceBuild(t *testing.T) {
	setBuild(t, "dev", "")

	h := newHarness(t)
	path, gh := h.install()

	res := h.run("", "update")
	assert.Equal(t, ExitError, res.code)
	assert.Equal(t, "embrr: this embrr (dev) was built from source and only a release binary updates itself: run '"+goInstall+"' if you installed it that way, or download a release from "+releasesPage+"\n", res.err)

	assertBinary(t, path, "old")
	assert.Zero(t, gh.Requests.Load())
}

func TestUpdateBrokenDownload(t *testing.T) {
	setBuild(t, "v0.1.0", releaseBuilder)

	h := newHarness(t)
	path, gh := h.install()
	gh.Archive = []byte("this is not the archive")

	res := h.run("", "update")
	assert.Equal(t, ExitError, res.code)
	assert.Contains(t, res.err, "embrr: could not download embrr v0.2.0, this binary is unchanged: "+update.ArchiveName("v0.2.0", runtime.GOOS, runtime.GOARCH)+" does not match its checksum")

	assertBinary(t, path, "old")
}

func TestUpdateNoRelease(t *testing.T) {
	setBuild(t, "v0.1.0", releaseBuilder)

	h := newHarness(t)
	path, _ := h.install()
	h.releaseAPI = updatetest.Start(t, "", runtime.GOOS, runtime.GOARCH, nil).API

	res := h.run("", "update")
	assert.Equal(t, ExitError, res.code)
	assert.Equal(t, "embrr: no release of embrr is published yet, see "+releasesPage+"\n", res.err)

	assertBinary(t, path, "old")
}

func TestUpdateNoPermission(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs a directory the user cannot write to")
	}

	setBuild(t, "v0.1.0", releaseBuilder)

	h := newHarness(t)
	path, _ := h.install()

	dir := filepath.Dir(path)
	require.NoError(t, os.Chmod(dir, 0o555))
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })

	res := h.run("", "update")
	assert.Equal(t, ExitError, res.code)
	assert.Contains(t, res.err, "\nembrr: no permission to replace "+path+", run update as a user who can write to "+dir+"\n")

	assertBinary(t, path, "old")
}

func TestUpdateArgs(t *testing.T) {
	res := newHarness(t).run("", "update", "now")
	assert.Equal(t, ExitUsage, res.code)
	assert.Equal(t, "embrr: unexpected argument 'now'\n", res.err)
}

func TestInstallKind(t *testing.T) {
	assert.Equal(t, installPackage, installKind("/usr/bin/embrr", releaseBuilder))
	assert.Equal(t, installRelease, installKind("/usr/local/bin/embrr", releaseBuilder))
	assert.Equal(t, installRelease, installKind("/home/me/.local/bin/embrr", releaseBuilder))
	assert.Equal(t, installSource, installKind("/home/me/go/bin/embrr", ""))
}

func TestRefuseUpdate(t *testing.T) {
	assert.NoError(t, refuseUpdate(installRelease, "/usr/local/bin/embrr", "v0.1.0"))
	assert.EqualError(t, refuseUpdate(installPackage, "/usr/bin/embrr", "v0.1.0"), "/usr/bin/embrr belongs to a package, update it with your package manager: the new deb, rpm, apk and Arch packages are on "+releasesPage)
	assert.ErrorContains(t, refuseUpdate(installSource, "/home/me/go/bin/embrr", "dev"), "built from source")
}
