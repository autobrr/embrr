package secret

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"

	"github.com/pkg/errors"
)

const (
	// Version is the blob version this package writes and reads.
	Version byte = 0x01

	NonceSize = 12
	TagSize   = 16

	// Overhead is what a blob adds to its envelope: the version, the nonce and the GCM tag.
	Overhead = 1 + NonceSize + TagSize

	// MinBlobSize is the size of a blob around the smallest envelope, a lone type byte.
	MinBlobSize = Overhead + 1
)

var (
	ErrUnsupportedVersion = errors.New("unsupported blob version")
	ErrMalformedBlob      = errors.New("malformed blob")
	ErrDecrypt            = errors.New("could not decrypt blob")
)

// ValidBlobHeader reports whether blob can be a version 1 blob, from its version byte and length.
// It needs no key, so a server can turn away what no client could open.
func ValidBlobHeader(blob []byte) bool {
	return len(blob) >= MinBlobSize && blob[0] == Version
}

// Seal encrypts envelope under the encryption key derived from key and returns the blob.
func Seal(key Key, envelope []byte) ([]byte, error) {
	var nonce [NonceSize]byte
	rand.Read(nonce[:])

	return seal(key, nonce, envelope)
}

func seal(key Key, nonce [NonceSize]byte, envelope []byte) ([]byte, error) {
	aead, err := newAEAD(key)
	if err != nil {
		return nil, err
	}

	blob := make([]byte, 0, Overhead+len(envelope))
	blob = append(blob, Version)
	blob = append(blob, nonce[:]...)

	return aead.Seal(blob, nonce[:], envelope, []byte{Version}), nil
}

// Open checks and decrypts blob with the encryption key derived from key and returns the envelope.
func Open(key Key, blob []byte) ([]byte, error) {
	if len(blob) == 0 {
		return nil, ErrMalformedBlob
	}

	if blob[0] != Version {
		return nil, ErrUnsupportedVersion
	}

	if len(blob) < MinBlobSize {
		return nil, ErrMalformedBlob
	}

	aead, err := newAEAD(key)
	if err != nil {
		return nil, err
	}

	nonce := blob[1 : 1+NonceSize]

	envelope, err := aead.Open(nil, nonce, blob[1+NonceSize:], blob[:1])
	if err != nil {
		return nil, ErrDecrypt
	}

	return envelope, nil
}

func newAEAD(key Key) (cipher.AEAD, error) {
	encKey := key.EncryptionKey()

	block, err := aes.NewCipher(encKey[:])
	if err != nil {
		return nil, errors.Wrap(err, "could not create cipher")
	}

	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, errors.Wrap(err, "could not create gcm")
	}

	return aead, nil
}
