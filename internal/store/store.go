// Package store keeps secrets until they are read or expire. The adapters live in the memory and
// redis packages below it.
package store

import (
	"context"
	"crypto/sha256"
	"time"

	"github.com/pkg/errors"
)

var (
	// ErrNotFound is the answer for a secret that is not there, expired, or asked for with the
	// wrong token. The caller cannot tell these apart, on purpose.
	ErrNotFound = errors.New("secret not found")

	// ErrExists means the id is taken. The caller retries with a new id.
	ErrExists = errors.New("secret id exists")

	// ErrFull means the store has no room for the secret.
	ErrFull = errors.New("store is full")
)

// TokenHash is the SHA-256 of an access token.
type TokenHash = [sha256.Size]byte

// Secret is what a store keeps for one id.
type Secret struct {
	TokenHash TokenHash
	Blob      []byte
	ExpiresAt time.Time
}

// Info is what Peek reports about a secret without reading its blob.
type Info struct {
	ExpiresAt time.Time

	// Size is the length of the blob in bytes, so a caller can make room for it before Take.
	Size int64
}

// Store keeps secrets. Every method is safe for concurrent use.
type Store interface {
	// Store saves secret under id until secret.ExpiresAt. It returns ErrExists when id is taken by
	// another secret. Storing the same secret under id again, as a retry does, is not an error.
	Store(ctx context.Context, id string, secret Secret) error

	// Peek returns when the secret expires and its size, without consuming it.
	Peek(ctx context.Context, id string, tokenHash TokenHash) (Info, error)

	// Take returns the secret and deletes it, so of two callers racing for one secret exactly one
	// gets it. A wrong token leaves the secret in place.
	Take(ctx context.Context, id string, tokenHash TokenHash) (*Secret, error)

	Ping(ctx context.Context) error
	Close() error
}
