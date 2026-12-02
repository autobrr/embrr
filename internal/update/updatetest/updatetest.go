// Package updatetest serves a fake GitHub with one release of embrr, for the tests of update and
// of the command that runs it.
package updatetest

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/autobrr/embrr/internal/update"

	"github.com/stretchr/testify/require"
)

// GitHub serves a release the way the GitHub API and its downloads do.
type GitHub struct {
	// URL is the server, API the repository's API on it, as update.New takes it.
	URL string
	API string

	// Archive is what the archive download serves, and Checksummed what checksums.txt lists the
	// SHA-256 of. They start out the same, and a test sets either before the first request.
	Archive     []byte
	Checksummed []byte
	NoChecksums bool

	// Requests counts every request, Downloads those for a release file.
	Requests  atomic.Int32
	Downloads atomic.Int32
	UserAgent atomic.Value
}

// Start serves version with an archive for goos and goarch that holds binary. An empty version is
// a repository without releases.
func Start(t *testing.T, version, goos, goarch string, binary []byte) *GitHub {
	t.Helper()

	name := update.ArchiveName(version, goos, goarch)
	files := map[string][]byte{"LICENSE": []byte("MIT"), update.BinaryName(goos): binary}

	gh := &GitHub{Archive: TarGz(t, files)}
	if goos == "windows" {
		gh.Archive = Zip(t, files)
	}

	gh.Checksummed = gh.Archive

	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	gh.URL = srv.URL
	gh.API = srv.URL + "/repos/autobrr/embrr"

	mux.HandleFunc("GET /repos/autobrr/embrr/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		gh.Requests.Add(1)
		gh.UserAgent.Store(r.Header.Get("User-Agent"))

		if version == "" {
			http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)

			return
		}

		assets := []update.Asset{
			{Name: "embrr-server_" + version + "_" + goos + "_" + goarch + ".tar.gz", URL: srv.URL + "/download/server"},
			{Name: name, URL: srv.URL + "/download/" + name},
		}

		if !gh.NoChecksums {
			assets = append(assets, update.Asset{Name: "checksums.txt", URL: srv.URL + "/download/checksums.txt"})
		}

		release := update.Release{Version: version, URL: srv.URL + "/autobrr/embrr/releases/tag/" + version, Assets: assets}

		w.Header().Set("Content-Type", "application/json")
		_ = json.MarshalWrite(w, release)
	})

	// GitHub redirects a download to its file storage.
	mux.HandleFunc("GET /download/{name}", func(w http.ResponseWriter, r *http.Request) {
		gh.Requests.Add(1)
		http.Redirect(w, r, "/storage/"+r.PathValue("name"), http.StatusFound)
	})

	mux.HandleFunc("GET /storage/{name}", func(w http.ResponseWriter, r *http.Request) {
		gh.Requests.Add(1)
		gh.Downloads.Add(1)

		switch r.PathValue("name") {
		case name:
			_, _ = w.Write(gh.Archive)
		case "checksums.txt":
			_, _ = fmt.Fprintf(w, "%x  embrr-server_%s_%s_%s.tar.gz\n", sha256.Sum256(nil), version, goos, goarch)
			_, _ = fmt.Fprintf(w, "%x  %s\n", sha256.Sum256(gh.Checksummed), name)
		default:
			http.NotFound(w, r)
		}
	})

	return gh
}

// TarGz is a .tar.gz of files, by name.
func TarGz(t *testing.T, files map[string][]byte) []byte {
	t.Helper()

	var buf bytes.Buffer

	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)

	for name, data := range files {
		require.NoError(t, tw.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(data)), Typeflag: tar.TypeReg}))

		_, err := tw.Write(data)
		require.NoError(t, err)
	}

	require.NoError(t, tw.Close())
	require.NoError(t, gz.Close())

	return buf.Bytes()
}

// Zip is a .zip of files, by name.
func Zip(t *testing.T, files map[string][]byte) []byte {
	t.Helper()

	var buf bytes.Buffer

	zw := zip.NewWriter(&buf)

	for name, data := range files {
		w, err := zw.Create(name)
		require.NoError(t, err)

		_, err = w.Write(data)
		require.NoError(t, err)
	}

	require.NoError(t, zw.Close())

	return buf.Bytes()
}
