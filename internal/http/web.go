package http

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"html/template"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

const (
	webIndexFile = "index.html"

	// Vite names every file in this directory after a hash of its content, so a name never gets
	// new content.
	webHashedDir = "assets/"

	// webSharePrefix starts the path of the page a share link opens.
	webSharePrefix = "s/"

	cacheControlRevalidate = "no-cache"
	cacheControlImmutable  = "public, max-age=31536000, immutable"
)

// webPlaceholder is served in place of the index page when the binary was built without the web
// client. It has no inline style or script, which the CSP would block.
const webPlaceholder = `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>embrr</title></head>
<body>
<h1>embrr</h1>
<p>The web UI is not built into this binary. The API is available under <code>api/v1</code>.</p>
<p>Build the web client into <code>web/dist</code> and rebuild the server to get the UI.</p>
</body>
</html>
`

// webIndexParams are the values the index page template takes: {{.BaseUrl}} for <base href> and
// {{.Config}}, the JSON of GET /api/v1/config, for a <script type="application/json"> block.
type webIndexParams struct {
	BaseUrl string
	Config  clientConfig
}

// webHandler serves the web client. A hidden path, one with a segment that starts with a dot, gets
// a 404. A path that names a file of the build gets the file, and any other path below a directory
// of the build gets a 404. Every path left is a page of the client and gets the index page, so a
// new page needs no route here.
type webHandler struct {
	log zerolog.Logger

	baseURL string
	build   http.FileSystem

	// etags holds the ETag of each file of the build but the index template, by the file's path.
	// Embedded files have no modification time, so the ETag is what a browser revalidates with.
	etags map[string]string

	// dirs holds the top-level directories of the build.
	dirs map[string]struct{}

	index     []byte
	indexETag string
}

func newWebHandler(log zerolog.Logger, baseURL string, build fs.FS, cfg clientConfig) (*webHandler, error) {
	h := &webHandler{
		log:     log.With().Str("module", "web").Logger(),
		baseURL: baseURL,
		build:   http.FS(build),
		etags:   map[string]string{},
		dirs:    map[string]struct{}{},
	}

	err := fs.WalkDir(build, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() {
			if name != "." && !strings.Contains(name, "/") {
				h.dirs[name] = struct{}{}
			}

			return nil
		}

		// The template of the index page is never served as is.
		if name == webIndexFile || strings.HasPrefix(name, ".") {
			return nil
		}

		etag, err := fileETag(build, name)
		if err != nil {
			return err
		}

		h.etags[name] = etag

		return nil
	})
	if err != nil {
		return nil, errors.Wrap(err, "could not read web client files")
	}

	index, err := renderWebIndex(build, webIndexParams{BaseUrl: baseURL, Config: cfg})
	if err != nil {
		return nil, err
	}

	if index == nil {
		h.log.Warn().Msg("web client is not part of this build, serving a placeholder page")
		index = []byte(webPlaceholder)
	}

	sum := sha256.Sum256(index)

	h.index = index
	h.indexETag = contentETag(sum[:])

	return h, nil
}

func fileETag(build fs.FS, name string) (string, error) {
	f, err := build.Open(name)
	if err != nil {
		return "", err
	}
	defer f.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, f); err != nil {
		return "", err
	}

	return contentETag(hash.Sum(nil)), nil
}

func contentETag(sum []byte) string {
	return `"` + hex.EncodeToString(sum) + `"`
}

// renderWebIndex returns the index page of the build with params filled in, or nil when the build
// has none. The values come from the config, so one render lasts the process.
func renderWebIndex(build fs.FS, params webIndexParams) ([]byte, error) {
	data, err := fs.ReadFile(build, webIndexFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}

	if err != nil {
		return nil, errors.Wrap(err, "could not read web client index")
	}

	tmpl, err := template.New(webIndexFile).Parse(string(data))
	if err != nil {
		return nil, errors.Wrap(err, "could not parse web client index")
	}

	var index bytes.Buffer
	if err := tmpl.Execute(&index, params); err != nil {
		return nil, errors.Wrap(err, "could not render web client index")
	}

	return index.Bytes(), nil
}

func (h *webHandler) Routes(r chi.Router) {
	r.Get("/*", h.serve)
	r.Head("/*", h.serve)
}

func (h *webHandler) serve(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, h.baseURL)
	dir, _, _ := strings.Cut(name, "/")

	// No page has a segment that starts with a dot, and the index page for /.env reads as a hit
	// to a scanner.
	if strings.HasPrefix(name, ".") || strings.Contains(name, "/.") {
		http.NotFound(w, r)
		return
	}

	if etag, ok := h.etags[name]; ok {
		h.serveFile(w, r, name, etag)
		return
	}

	if _, ok := h.dirs[dir]; ok {
		http.NotFound(w, r)
		return
	}

	// A share link is for one person. Keep its page out of search engines, whatever finds it.
	if strings.HasPrefix(name, webSharePrefix) {
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
	}

	h.serveIndex(w, r)
}

func (h *webHandler) serveFile(w http.ResponseWriter, r *http.Request, name, etag string) {
	f, err := h.build.Open(name)
	if err != nil {
		h.log.Error().Err(err).Str("file", name).Msg("could not open web client file")
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)

		return
	}
	defer f.Close()

	cacheControl := cacheControlRevalidate
	if strings.HasPrefix(name, webHashedDir) {
		cacheControl = cacheControlImmutable
	}

	w.Header().Set("Cache-Control", cacheControl)
	w.Header().Set("ETag", etag)

	http.ServeContent(w, r, name, time.Time{}, f)
}

func (h *webHandler) serveIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", cacheControlRevalidate)
	w.Header().Set("ETag", h.indexETag)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	http.ServeContent(w, r, webIndexFile, time.Time{}, bytes.NewReader(h.index))
}
