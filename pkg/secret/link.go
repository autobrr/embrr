package secret

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/pkg/errors"
)

const (
	// IDSize is the length of a secret id.
	IDSize = 12

	// IDAlphabet is the alphabet of a secret id.
	IDAlphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

	linkPathPrefix = "/s/"
	langParam      = "lng"
)

var (
	ErrInvalidID   = errors.New("invalid secret id")
	ErrInvalidLink = errors.New("invalid share link")
	ErrInvalidLang = errors.New("invalid language")
)

// rxpLang matches a BCP 47 language tag in the loose form browsers and i18n libraries accept.
var rxpLang = regexp.MustCompile(`^[A-Za-z]{2,8}(-[A-Za-z0-9]{1,8})*$`)

// ValidID reports whether id is IDSize characters of IDAlphabet.
func ValidID(id string) bool {
	if len(id) != IDSize {
		return false
	}

	for i := range len(id) {
		if !strings.ContainsRune(IDAlphabet, rune(id[i])) {
			return false
		}
	}

	return true
}

// Link is a share link taken apart.
type Link struct {
	// Server is the origin plus the base path, without a trailing slash, like
	// https://example.com/embrr.
	Server string
	ID     string
	Key    Key
	// Lang is the language of the recipient's page. It is empty when the link sets none.
	Lang string
}

// NewLink returns the link to secret id on server. server is an http or https URL of the origin
// plus the base path, with or without a trailing slash. lang may be empty.
func NewLink(server, id string, key Key, lang string) (*Link, error) {
	base, err := normalizeServer(server)
	if err != nil {
		return nil, err
	}

	if !ValidID(id) {
		return nil, ErrInvalidID
	}

	if lang != "" && !rxpLang.MatchString(lang) {
		return nil, ErrInvalidLang
	}

	return &Link{Server: base, ID: id, Key: key, Lang: lang}, nil
}

// ParseLink takes a share link apart. It rejects a link without a valid id or key. An invalid
// language is dropped, since the link opens without one.
func ParseLink(link string) (*Link, error) {
	u, err := url.Parse(strings.TrimSpace(link))
	if err != nil {
		return nil, errors.Wrap(ErrInvalidLink, err.Error())
	}

	base, id, ok := strings.CutLast(u.Path, linkPathPrefix)
	if !ok {
		return nil, errors.Wrap(ErrInvalidLink, "no /s/ path")
	}

	if !ValidID(id) {
		return nil, ErrInvalidID
	}

	if u.Fragment == "" {
		return nil, errors.Wrap(ErrInvalidLink, "no key, the part after # is missing")
	}

	key, err := ParseKey(u.Fragment)
	if err != nil {
		return nil, err
	}

	server, err := normalizeServer((&url.URL{Scheme: u.Scheme, Host: u.Host, Path: base}).String())
	if err != nil {
		return nil, err
	}

	lang := u.Query().Get(langParam)
	if !rxpLang.MatchString(lang) {
		lang = ""
	}

	return &Link{Server: server, ID: id, Key: key, Lang: lang}, nil
}

// String returns the share link.
func (l Link) String() string {
	var b strings.Builder

	b.WriteString(l.Server)
	b.WriteString(linkPathPrefix)
	b.WriteString(l.ID)

	if l.Lang != "" {
		b.WriteString("?" + langParam + "=")
		b.WriteString(url.QueryEscape(l.Lang))
	}

	b.WriteString("#")
	b.WriteString(l.Key.String())

	return b.String()
}

// APIURL returns the base of the HTTP API the link's secret is stored on.
func (l Link) APIURL() string {
	return l.Server + "/api/v1"
}

// NormalizeServer validates a server URL, an http or https origin plus an optional base path, and
// returns it without a trailing slash. It is the form NewLink and Link.Server use.
func NormalizeServer(server string) (string, error) {
	return normalizeServer(server)
}

func normalizeServer(server string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(server))
	if err != nil {
		return "", errors.Wrap(ErrInvalidLink, err.Error())
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return "", errors.Wrap(ErrInvalidLink, "server URL must be http or https")
	}

	if u.Host == "" {
		return "", errors.Wrap(ErrInvalidLink, "server URL has no host")
	}

	if u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", errors.Wrap(ErrInvalidLink, "server URL must be an origin and a path only")
	}

	return (&url.URL{Scheme: u.Scheme, Host: u.Host, Path: strings.TrimRight(u.Path, "/")}).String(), nil
}
