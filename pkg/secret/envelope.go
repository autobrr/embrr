package secret

import (
	"encoding/binary"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/pkg/errors"
)

const (
	envelopeText     byte = 0x00
	envelopeTextFile byte = 0x01

	// MaxNameSize and MaxMIMESize are in bytes.
	MaxNameSize = 255
	MaxMIMESize = 255

	DefaultMIME = "application/octet-stream"

	// fallbackName is the base of a file name that has nothing left after sanitising.
	fallbackName = "secret"
)

var (
	ErrEmptySecret     = errors.New("secret has neither text nor a file")
	ErrInvalidEnvelope = errors.New("invalid envelope")
)

// Envelope is the plaintext of a secret: text, and optionally one file.
type Envelope struct {
	Text string
	File *File
}

// File is a file in an envelope.
type File struct {
	// Name is a base name. Decode sanitises it, so it is safe to use as a file name.
	Name string
	// MIME is the media type, DefaultMIME when unknown.
	MIME string
	Data []byte
}

// Encode returns the envelope in its wire form. It rejects an envelope a reader could not take, or
// one with neither text nor a file.
func (e Envelope) Encode() ([]byte, error) {
	if !utf8.ValidString(e.Text) {
		return nil, errors.Wrap(ErrInvalidEnvelope, "text is not valid UTF-8")
	}

	if e.File == nil {
		if e.Text == "" {
			return nil, ErrEmptySecret
		}

		out := make([]byte, 0, 1+len(e.Text))
		out = append(out, envelopeText)
		out = append(out, e.Text...)

		return out, nil
	}

	if uint64(len(e.Text)) > math.MaxUint32 {
		return nil, errors.Wrap(ErrInvalidEnvelope, "text is too long")
	}

	name := SanitizeName(e.File.Name, e.File.MIME)
	if len(name) > MaxNameSize {
		return nil, errors.Wrapf(ErrInvalidEnvelope, "file name is longer than %d bytes", MaxNameSize)
	}

	mime := e.File.MIME
	if mime == "" {
		mime = DefaultMIME
	}

	if len(mime) > MaxMIMESize || !isPrintableASCII(mime) {
		return nil, errors.Wrap(ErrInvalidEnvelope, "mime type is not printable ASCII of at most 255 bytes")
	}

	out := make([]byte, 0, 1+4+len(e.Text)+2+len(name)+1+len(mime)+len(e.File.Data))
	out = append(out, envelopeTextFile)
	out = binary.BigEndian.AppendUint32(out, uint32(len(e.Text)))
	out = append(out, e.Text...)
	out = binary.BigEndian.AppendUint16(out, uint16(len(name)))
	out = append(out, name...)
	out = append(out, byte(len(mime)))
	out = append(out, mime...)
	out = append(out, e.File.Data...)

	return out, nil
}

// DecodeEnvelope parses an envelope. It rejects only what cannot be parsed: an unknown type byte or
// a length that runs past the end. Everything else is repaired, because the secret is gone from the
// server by the time it is decoded and a rejection would lose it: the file name is sanitised and a
// MIME type that is empty or not printable ASCII becomes DefaultMIME.
func DecodeEnvelope(data []byte) (Envelope, error) {
	if len(data) == 0 {
		return Envelope{}, errors.Wrap(ErrInvalidEnvelope, "empty")
	}

	r := envelopeReader{data: data[1:]}

	switch data[0] {
	case envelopeText:
		return Envelope{Text: string(r.data)}, nil

	case envelopeTextFile:
		textLen, ok := r.uint32()
		if !ok {
			return Envelope{}, errors.Wrap(ErrInvalidEnvelope, "truncated text length")
		}

		text, ok := r.bytes(uint64(textLen))
		if !ok {
			return Envelope{}, errors.Wrap(ErrInvalidEnvelope, "text runs past the end")
		}

		nameLen, ok := r.uint16()
		if !ok {
			return Envelope{}, errors.Wrap(ErrInvalidEnvelope, "truncated name length")
		}

		name, ok := r.bytes(uint64(nameLen))
		if !ok {
			return Envelope{}, errors.Wrap(ErrInvalidEnvelope, "name runs past the end")
		}

		mimeLen, ok := r.uint8()
		if !ok {
			return Envelope{}, errors.Wrap(ErrInvalidEnvelope, "truncated mime length")
		}

		mime, ok := r.bytes(uint64(mimeLen))
		if !ok {
			return Envelope{}, errors.Wrap(ErrInvalidEnvelope, "mime type runs past the end")
		}

		mimeType := string(mime)
		if mimeType == "" || !isPrintableASCII(mimeType) {
			mimeType = DefaultMIME
		}

		return Envelope{
			Text: string(text),
			File: &File{
				Name: SanitizeName(string(name), mimeType),
				MIME: mimeType,
				Data: r.data,
			},
		}, nil
	}

	return Envelope{}, errors.Wrapf(ErrInvalidEnvelope, "unknown type 0x%02x", data[0])
}

type envelopeReader struct {
	data []byte
}

func (r *envelopeReader) bytes(n uint64) ([]byte, bool) {
	if n > uint64(len(r.data)) {
		return nil, false
	}

	out := r.data[:n]
	r.data = r.data[n:]

	return out, true
}

func (r *envelopeReader) uint8() (uint8, bool) {
	b, ok := r.bytes(1)
	if !ok {
		return 0, false
	}

	return b[0], true
}

func (r *envelopeReader) uint16() (uint16, bool) {
	b, ok := r.bytes(2)
	if !ok {
		return 0, false
	}

	return binary.BigEndian.Uint16(b), true
}

func (r *envelopeReader) uint32() (uint32, bool) {
	b, ok := r.bytes(4)
	if !ok {
		return 0, false
	}

	return binary.BigEndian.Uint32(b), true
}

// SanitizeName returns name as a file name that is safe to save: invalid UTF-8 becomes U+FFFD,
// everything up to the last / or \ is dropped, control characters and bidi controls become _, and
// surrounding spaces are trimmed. When nothing usable is left, it returns "secret" with an
// extension for mime.
func SanitizeName(name, mime string) string {
	name = strings.ToValidUTF8(name, "�")

	if i := strings.LastIndexAny(name, `/\`); i >= 0 {
		name = name[i+1:]
	}

	name = strings.Map(func(r rune) rune {
		if unsafeInName(r) {
			return '_'
		}

		return r
	}, name)

	name = strings.TrimSpace(name)

	if name == "" || name == "." || name == ".." {
		return fallbackName + extensionFor(mime)
	}

	return name
}

// unsafeInName reports the characters a name must not keep. C0, DEL and C1 are controls, and U+009B
// is CSI on a terminal that honours C1. The bidi controls reorder what is shown, so
// "invoice\u202efdp.sh" reads as invoicehs.pdf.
func unsafeInName(r rune) bool {
	switch {
	case r < 0x20, r >= 0x7f && r <= 0x9f:
		return true

	case r == 0x061c, r == 0x200e, r == 0x200f, r >= 0x202a && r <= 0x202e, r >= 0x2066 && r <= 0x2069:
		return true
	}

	return false
}

// mimeExtensions is fixed rather than taken from the mime package, which reads the system's tables
// and would name a file differently from one machine to the next.
var mimeExtensions = map[string]string{
	"application/gzip":       ".gz",
	"application/json":       ".json",
	"application/pdf":        ".pdf",
	"application/zip":        ".zip",
	"image/gif":              ".gif",
	"image/jpeg":             ".jpg",
	"image/png":              ".png",
	"image/svg+xml":          ".svg",
	"image/webp":             ".webp",
	"text/csv":               ".csv",
	"text/markdown":          ".md",
	"text/plain":             ".txt",
	"application/x-tar":      ".tar",
	"application/x-pem-file": ".pem",
}

func extensionFor(mime string) string {
	base, _, _ := strings.Cut(mime, ";")

	if ext, ok := mimeExtensions[strings.ToLower(strings.TrimSpace(base))]; ok {
		return ext
	}

	return ".bin"
}

func isPrintableASCII(s string) bool {
	for i := range len(s) {
		if s[i] < 0x20 || s[i] > 0x7e {
			return false
		}
	}

	return true
}
