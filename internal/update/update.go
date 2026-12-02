// Package update finds the latest release of the embrr CLI on GitHub, downloads the archive for a
// system, checks it against the release's checksums and puts the binary in place of the old one.
package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/pkg/errors"
	"golang.org/x/mod/semver"
)

// DefaultAPI is the GitHub API of the repository embrr is released from.
const DefaultAPI = "https://api.github.com/repos/autobrr/embrr"

const (
	checksumsName = "checksums.txt"

	// The limits bound what a broken answer can make the CLI hold in memory. An archive is a few
	// MiB and the release JSON a few KiB plus the release notes.
	maxRelease   = 4 << 20
	maxChecksums = 64 << 10
	maxArchive   = 128 << 20
	maxBinary    = 256 << 20
)

// ErrNoRelease is a repository that has published no release yet.
var ErrNoRelease = errors.New("no release published")

// Release is a published release, as the GitHub API describes it.
type Release struct {
	// Version is the release's tag, like v0.2.0.
	Version string `json:"tag_name"`
	// URL is the release's page, with the notes and every download.
	URL    string  `json:"html_url"`
	Assets []Asset `json:"assets"`
}

type Asset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
}

func (r *Release) asset(name string) (Asset, bool) {
	for _, a := range r.Assets {
		if a.Name == name {
			return a, true
		}
	}

	return Asset{}, false
}

type Client struct {
	apiURL    string
	userAgent string
	http      *http.Client
}

// New returns a client for the repository whose GitHub API is at apiURL.
func New(apiURL, version string) *Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DialContext = (&net.Dialer{Timeout: 15 * time.Second, KeepAlive: 30 * time.Second}).DialContext
	transport.TLSHandshakeTimeout = 15 * time.Second
	transport.ResponseHeaderTimeout = time.Minute

	return &Client{
		apiURL:    strings.TrimRight(apiURL, "/"),
		userAgent: "embrr/" + version,
		http: &http.Client{
			Transport:     transport,
			CheckRedirect: checkRedirect,
		},
	}
}

// checkRedirect follows the redirect of a download to GitHub's file storage, but not from https to
// plain http.
func checkRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return errors.New("stopped after 10 redirects")
	}

	if via[0].URL.Scheme == "https" && req.URL.Scheme != "https" {
		return errors.Errorf("refused a redirect from https to %s", req.URL.Scheme)
	}

	return nil
}

// Latest returns the latest release. GitHub leaves drafts and pre-releases out of it.
func (c *Client) Latest(ctx context.Context) (*Release, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.apiURL+"/releases/latest", nil)
	if err != nil {
		return nil, errors.Wrap(err, "could not build the request")
	}

	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	resp, err := c.do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrNoRelease
	}

	if err := checkStatus(resp); err != nil {
		return nil, err
	}

	var release Release
	if err := json.UnmarshalRead(io.LimitReader(resp.Body, maxRelease), &release); err != nil {
		return nil, errors.Wrap(err, "could not read the release from GitHub")
	}

	if !semver.IsValid(release.Version) {
		return nil, errors.Errorf("the latest release is tagged '%s', which is not a version", release.Version)
	}

	return &release, nil
}

// Download fetches the archive of release for goos and goarch, checks it against the release's
// checksums and returns the binary in it.
func (c *Client) Download(ctx context.Context, release *Release, goos, goarch string) ([]byte, error) {
	name := ArchiveName(release.Version, goos, goarch)

	archive, ok := release.asset(name)
	if !ok {
		return nil, errors.Errorf("release %s has no build for %s/%s", release.Version, goos, goarch)
	}

	sums, ok := release.asset(checksumsName)
	if !ok {
		return nil, errors.Errorf("release %s has no %s to check the download against", release.Version, checksumsName)
	}

	checksums, err := c.fetch(ctx, sums.URL, maxChecksums)
	if err != nil {
		return nil, errors.Wrapf(err, "could not download %s", checksumsName)
	}

	want, err := checksumFor(checksums, name)
	if err != nil {
		return nil, err
	}

	data, err := c.fetch(ctx, archive.URL, maxArchive)
	if err != nil {
		return nil, errors.Wrapf(err, "could not download %s", name)
	}

	got := sha256.Sum256(data)
	if hex.EncodeToString(got[:]) != want {
		return nil, errors.Errorf("%s does not match its checksum in %s, the download is broken or was changed", name, checksumsName)
	}

	return extract(name, data, BinaryName(goos))
}

// ArchiveName is the name GoReleaser gives the CLI's archive for a version, goos and goarch.
func ArchiveName(version, goos, goarch string) string {
	ext := ".tar.gz"
	if goos == "windows" {
		ext = ".zip"
	}

	return "embrr_" + version + "_" + goos + "_" + goarch + ext
}

// BinaryName is the name of the CLI's binary in its archive for goos.
func BinaryName(goos string) string {
	if goos == "windows" {
		return "embrr.exe"
	}

	return "embrr"
}

// Newer reports whether version is a later release than current. A current that is no version, like
// the dev of a build from source, is never older.
func Newer(version, current string) bool {
	if !semver.IsValid(version) || !semver.IsValid(current) {
		return false
	}

	return semver.Compare(version, current) > 0
}

// checksumFor finds the SHA-256 of name in a checksums.txt, which has one "<hex>  <name>" per line.
func checksumFor(checksums []byte, name string) (string, error) {
	for line := range strings.Lines(string(checksums)) {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[1] == name {
			sum := strings.ToLower(fields[0])
			if _, err := hex.DecodeString(sum); err != nil || len(sum) != sha256.Size*2 {
				return "", errors.Errorf("%s holds no valid checksum for %s", checksumsName, name)
			}

			return sum, nil
		}
	}

	return "", errors.Errorf("%s holds no checksum for %s", checksumsName, name)
}

func (c *Client) fetch(ctx context.Context, url string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, errors.Wrap(err, "could not build the request")
	}

	resp, err := c.do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if err := checkStatus(resp); err != nil {
		return nil, err
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, errors.Wrap(err, "could not read the download")
	}

	if int64(len(data)) > limit {
		return nil, errors.Errorf("the download is larger than %d bytes", limit)
	}

	return data, nil
}

func (c *Client) do(req *http.Request) (*http.Response, error) {
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, errors.Wrap(err, "could not reach GitHub")
	}

	return resp, nil
}

// checkStatus turns an answer other than 200 into an error. GitHub answers 403 or 429 when the
// address has used up its API requests, 60 an hour without a token, and says until when.
func checkStatus(resp *http.Response) error {
	if resp.StatusCode == http.StatusOK {
		return nil
	}

	limited := resp.StatusCode == http.StatusTooManyRequests ||
		(resp.StatusCode == http.StatusForbidden && resp.Header.Get("X-RateLimit-Remaining") == "0")

	if limited {
		if reset, err := strconv.ParseInt(resp.Header.Get("X-RateLimit-Reset"), 10, 64); err == nil {
			return errors.Errorf("GitHub's API limit for this address is used up, try again after %s", time.Unix(reset, 0).Local().Format("15:04"))
		}

		return errors.New("GitHub's API limit for this address is used up, try again later")
	}

	// The body is not shown: it is GitHub's HTML or JSON, not a line for a terminal.
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))

	return errors.Errorf("GitHub answered %s", resp.Status)
}
