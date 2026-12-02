// Package client is the HTTP client of the embrr API in docs/protocol.md.
package client

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/autobrr/embrr/pkg/secret"

	"github.com/pkg/errors"
)

const (
	headerToken     = "X-Embrr-Token"
	headerExpiresAt = "X-Embrr-Expires-At"

	// DefaultMaxResponse bounds a download when the caller sets no limit. It is far above a server's
	// default limit, and keeps a broken or hostile server, which a link can name, from filling memory.
	DefaultMaxResponse = 256 << 20

	// maxErrorBody bounds how much of an error response is read.
	maxErrorBody = 64 << 10

	// maxErrorMessage bounds the error text kept from a server, in bytes.
	maxErrorMessage = 200

	// maxRetryAfter bounds the wait a server can ask for, which a link can name.
	maxRetryAfter = 24 * time.Hour
)

var (
	// ErrNotFound is a secret that is gone, expired or asked for with the wrong token. The server
	// answers all three the same.
	ErrNotFound = errors.New("secret not found")
	// ErrTooLarge is a secret larger than the limit Take was given.
	ErrTooLarge = errors.New("secret is larger than the limit")
)

// APIError is an error answer of the server.
type APIError struct {
	Status  int
	Message string

	// RetryAfter is how long the server asked the client to wait, from its Retry-After header, or
	// zero when it did not say.
	RetryAfter time.Duration
}

func (e *APIError) Error() string {
	return "server answered " + strconv.Itoa(e.Status) + ": " + e.Message
}

// Config is what GET /config returns. Durations are seconds, sizes are bytes.
type Config struct {
	Version       string    `json:"version"`
	MaxSecretSize int64     `json:"maxSecretSize"`
	TTL           TTLConfig `json:"ttl"`
}

type TTLConfig struct {
	Min     int64 `json:"min"`
	Default int64 `json:"default"`
	Max     int64 `json:"max"`
}

// Info is what Peek learns about a secret without consuming it.
type Info struct {
	ExpiresAt time.Time

	// Size is the size of the blob a Take would download, or -1 when the server does not say.
	Size int64
}

// Created is the answer to a stored secret.
type Created struct {
	ID        string    `json:"id"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type Client struct {
	apiURL    string
	userAgent string
	http      *http.Client
}

// New returns a client for the server at serverURL, an origin plus an optional base path.
func New(serverURL, version string) *Client {
	return &Client{
		apiURL:    strings.TrimRight(serverURL, "/") + "/api/v1",
		userAgent: "embrr/" + version,
		http:      newHTTPClient(),
	}
}

// newHTTPClient has no overall timeout, since an upload on a slow link legitimately takes
// minutes. The dial, TLS and header timeouts catch a server that is not there or has stalled, and
// the caller's context stops everything else.
func newHTTPClient() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DialContext = (&net.Dialer{Timeout: 15 * time.Second, KeepAlive: 30 * time.Second}).DialContext
	transport.TLSHandshakeTimeout = 15 * time.Second
	// Counts from the end of the request body, so it does not cap an upload.
	transport.ResponseHeaderTimeout = 2 * time.Minute

	return &http.Client{
		Transport: transport,
		// A redirect would resend the access token to wherever it points, and turn a POST into a GET.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// Config fetches the server's limits.
func (c *Client) Config(ctx context.Context) (Config, error) {
	resp, err := c.do(ctx, http.MethodGet, "/config", nil, nil, nil)
	if err != nil {
		return Config{}, err
	}
	defer resp.Body.Close()

	if err := checkStatus(resp, http.StatusOK); err != nil {
		return Config{}, err
	}

	var cfg Config
	if err := json.UnmarshalRead(io.LimitReader(resp.Body, maxErrorBody), &cfg); err != nil {
		return Config{}, errors.Wrap(err, "could not read the server's config, is this an embrr server")
	}

	return cfg, nil
}

// Create uploads a blob. A zero ttl leaves the lifetime to the server.
func (c *Client) Create(ctx context.Context, token secret.Token, blob []byte, ttl time.Duration) (Created, error) {
	var query url.Values
	if ttl > 0 {
		query = url.Values{"ttl": {strconv.FormatInt(int64(ttl/time.Second), 10)}}
	}

	body := bytes.NewReader(blob)

	// With 100-continue the server can refuse the upload, for a limit or a full store, before the
	// body is sent. Without it the refusal arrives while the client still sends, and the server
	// closes the connection under it.
	headers := http.Header{
		"Content-Type": {"application/octet-stream"},
		"Expect":       {"100-continue"},
	}

	resp, err := c.do(ctx, http.MethodPost, "/secrets", query, body, c.withToken(headers, token))
	if err != nil {
		return Created{}, err
	}
	defer resp.Body.Close()

	if err := checkStatus(resp, http.StatusCreated); err != nil {
		return Created{}, err
	}

	var created Created
	if err := json.UnmarshalRead(io.LimitReader(resp.Body, maxErrorBody), &created); err != nil {
		return Created{}, errors.Wrap(err, "could not read the server's answer")
	}

	if !secret.ValidID(created.ID) {
		return Created{}, errors.New("the server answered with an invalid secret id")
	}

	return created, nil
}

// Peek reports when a secret expires and how large it is, without consuming it.
func (c *Client) Peek(ctx context.Context, id string, token secret.Token) (Info, error) {
	resp, err := c.do(ctx, http.MethodHead, "/secrets/"+url.PathEscape(id), nil, nil, c.withToken(nil, token))
	if err != nil {
		return Info{}, err
	}
	defer resp.Body.Close()

	if err := checkSecretStatus(resp, http.StatusOK); err != nil {
		return Info{}, err
	}

	// net/http gives -1 for a HEAD answer without Content-Length, as from a server older than the
	// size in HEAD.
	return Info{ExpiresAt: parseExpiresAt(resp), Size: resp.ContentLength}, nil
}

// Take fetches a secret, which deletes it on the server. maxSize caps the blob, and
// DefaultMaxResponse stands in when it is zero.
func (c *Client) Take(ctx context.Context, id string, token secret.Token, maxSize int64) ([]byte, time.Time, error) {
	if maxSize <= 0 {
		maxSize = DefaultMaxResponse
	}

	resp, err := c.do(ctx, http.MethodGet, "/secrets/"+url.PathEscape(id), nil, nil, c.withToken(nil, token))
	if err != nil {
		return nil, time.Time{}, err
	}
	defer resp.Body.Close()

	if err := checkSecretStatus(resp, http.StatusOK); err != nil {
		return nil, time.Time{}, err
	}

	if resp.ContentLength > maxSize {
		return nil, time.Time{}, ErrTooLarge
	}

	// Memory grows with the bytes that arrive, not with the Content-Length the server announces.
	blob, err := io.ReadAll(io.LimitReader(resp.Body, maxSize+1))
	if err != nil {
		return nil, time.Time{}, errors.Wrap(err, "could not read the secret")
	}

	if int64(len(blob)) > maxSize {
		return nil, time.Time{}, ErrTooLarge
	}

	return blob, parseExpiresAt(resp), nil
}

func (c *Client) withToken(h http.Header, token secret.Token) http.Header {
	if h == nil {
		h = http.Header{}
	}

	h.Set(headerToken, token.String())

	return h
}

func (c *Client) do(ctx context.Context, method, path string, query url.Values, body io.Reader, headers http.Header) (*http.Response, error) {
	target := c.apiURL + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return nil, errors.Wrap(err, "could not build request")
	}

	for k, v := range headers {
		req.Header[k] = v
	}

	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.http.Do(req)
	if err != nil {
		// url.Error repeats the URL, which for a request is the id of a secret. Keep the cause only.
		var uerr *url.Error
		if errors.As(err, &uerr) {
			err = uerr.Err
		}

		return nil, errors.Wrap(err, "could not reach the server")
	}

	return resp, nil
}

func checkStatus(resp *http.Response, want int) error {
	if resp.StatusCode == want {
		return nil
	}

	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		return &APIError{Status: resp.StatusCode, Message: "redirected, check the server URL and its base path"}
	}

	retryAfter := parseRetryAfter(resp.Header.Get("Retry-After"), time.Now())

	message := http.StatusText(resp.StatusCode)

	var body struct {
		Error string `json:"error"`
	}

	if resp.Request.Method != http.MethodHead &&
		json.UnmarshalRead(io.LimitReader(resp.Body, maxErrorBody), &body) == nil {
		if clean := cleanMessage(body.Error); clean != "" {
			message = clean
		}
	}

	return &APIError{Status: resp.StatusCode, Message: message, RetryAfter: retryAfter}
}

// parseRetryAfter reads a Retry-After header, in seconds or as an HTTP date. A value that is
// neither, or in the past, is zero, and a wait longer than maxRetryAfter is cut to it.
func parseRetryAfter(value string, now time.Time) time.Duration {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0
	}

	var wait time.Duration

	if seconds, err := strconv.ParseInt(value, 10, 64); err == nil {
		wait = time.Duration(min(seconds, int64(maxRetryAfter/time.Second))) * time.Second
	} else if at, err := http.ParseTime(value); err == nil {
		wait = at.Sub(now).Round(time.Second)
	}

	return min(max(wait, 0), maxRetryAfter)
}

// cleanMessage makes the error text of a server safe to print. The server is whatever a link names,
// so whoever wrote the link picks this text, and a terminal acts on the escape sequences in it.
// Control characters, bidi controls and runs of whitespace become one space, and the text is cut
// to maxErrorMessage bytes.
func cleanMessage(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return ' '
		}

		return r
	}, strings.ToValidUTF8(s, "\uFFFD"))

	s = strings.Join(strings.Fields(s), " ")

	if len(s) <= maxErrorMessage {
		return s
	}

	n := maxErrorMessage
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}

	return s[:n] + "..."
}

// checkSecretStatus is checkStatus for the secret routes, where a 404 is a normal answer.
func checkSecretStatus(resp *http.Response, want int) error {
	if resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}

	return checkStatus(resp, want)
}

func parseExpiresAt(resp *http.Response) time.Time {
	t, err := time.Parse(time.RFC3339, resp.Header.Get(headerExpiresAt))
	if err != nil {
		return time.Time{}
	}

	return t
}
