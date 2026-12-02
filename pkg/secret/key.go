// Package secret is the Go side of the embrr protocol in docs/protocol.md: the master key and what
// is derived from it, the blob, the envelope and the share link.
package secret

import (
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"

	"github.com/pkg/errors"
)

const (
	// KeySize is the size of the master key, the encryption key and the access token.
	KeySize = 32

	// EncodedKeySize is the length of a master key or an access token as unpadded base64url.
	EncodedKeySize = 43

	infoEncryption = "embrr/v1/encryption"
	infoAccess     = "embrr/v1/access"
)

var (
	ErrInvalidKey   = errors.New("invalid key")
	ErrInvalidToken = errors.New("invalid access token")
)

// Strict rejects an encoding whose unused trailing bits are not zero, so every key has exactly one
// string form and a link cannot be altered without changing the key.
var keyEncoding = base64.RawURLEncoding.Strict()

// Key is the master key of a secret. It travels in the fragment of the share link and nowhere else.
type Key [KeySize]byte

// NewKey returns a random master key.
func NewKey() Key {
	var k Key
	rand.Read(k[:])

	return k
}

// ParseKey parses a master key from its unpadded base64url form.
func ParseKey(s string) (Key, error) {
	var k Key
	if err := decodeFixed(s, k[:]); err != nil {
		return Key{}, ErrInvalidKey
	}

	return k, nil
}

func (k Key) String() string {
	return keyEncoding.EncodeToString(k[:])
}

// EncryptionKey returns the AES-256-GCM key for the envelope.
func (k Key) EncryptionKey() [KeySize]byte {
	return [KeySize]byte(derive(k, infoEncryption))
}

// AccessToken returns the token that proves to the server that the link is in hand.
func (k Key) AccessToken() Token {
	return Token(derive(k, infoAccess))
}

func derive(k Key, info string) []byte {
	out, err := hkdf.Key(sha256.New, k[:], nil, info, KeySize)
	if err != nil {
		// hkdf.Key fails only for an output longer than 255 hashes.
		panic(err)
	}

	return out
}

// Token is the access token of a secret, sent in the X-Embrr-Token header.
type Token [KeySize]byte

// ParseToken parses an access token from its unpadded base64url form.
func ParseToken(s string) (Token, error) {
	var t Token
	if err := decodeFixed(s, t[:]); err != nil {
		return Token{}, ErrInvalidToken
	}

	return t, nil
}

func (t Token) String() string {
	return keyEncoding.EncodeToString(t[:])
}

// Hash returns the SHA-256 of the token, the only form of it a server keeps.
func (t Token) Hash() [sha256.Size]byte {
	return sha256.Sum256(t[:])
}

func decodeFixed(s string, dst []byte) error {
	if len(s) != EncodedKeySize {
		return errors.New("wrong length")
	}

	n, err := keyEncoding.Decode(dst, []byte(s))
	if err != nil {
		return err
	}

	if n != len(dst) {
		return errors.New("wrong length")
	}

	return nil
}
