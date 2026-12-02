package secret

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKey_RoundTrip(t *testing.T) {
	t.Parallel()

	k := NewKey()
	assert.NotEqual(t, Key{}, k)
	assert.NotEqual(t, k, NewKey())
	assert.Len(t, k.String(), EncodedKeySize)

	parsed, err := ParseKey(k.String())
	require.NoError(t, err)
	assert.Equal(t, k, parsed)

	token := k.AccessToken()
	parsedToken, err := ParseToken(token.String())
	require.NoError(t, err)
	assert.Equal(t, token, parsedToken)
}

func TestKey_Derive(t *testing.T) {
	t.Parallel()

	k := NewKey()
	encKey := k.EncryptionKey()
	token := k.AccessToken()

	assert.NotEqual(t, encKey[:], token[:], "the two derivations differ")
	assert.NotEqual(t, k[:], encKey[:])
	assert.Equal(t, encKey, k.EncryptionKey(), "derivation is deterministic")
}

func TestParseKey_Invalid(t *testing.T) {
	t.Parallel()

	valid := NewKey().String()

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "short", input: valid[:42]},
		{name: "long", input: valid + "A"},
		{name: "padded", input: valid + "="},
		{name: "std_alphabet", input: "+" + valid[1:]},
		{name: "whitespace", input: " " + valid[1:]},
		{name: "non_canonical", input: strings.Repeat("A", 42) + "B"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseKey(tt.input)
			assert.ErrorIs(t, err, ErrInvalidKey)

			_, err = ParseToken(tt.input)
			assert.ErrorIs(t, err, ErrInvalidToken)
		})
	}
}

func TestSeal_Open(t *testing.T) {
	t.Parallel()

	k := NewKey()
	envelope := []byte("\x00hello")

	blob, err := Seal(k, envelope)
	require.NoError(t, err)
	assert.Len(t, blob, len(envelope)+Overhead)
	assert.Equal(t, Version, blob[0])
	assert.True(t, ValidBlobHeader(blob))

	other, err := Seal(k, envelope)
	require.NoError(t, err)
	assert.NotEqual(t, blob[1:1+NonceSize], other[1:1+NonceSize], "every seal picks a new nonce")

	plain, err := Open(k, blob)
	require.NoError(t, err)
	assert.Equal(t, envelope, plain)

	_, err = Open(NewKey(), blob)
	assert.ErrorIs(t, err, ErrDecrypt, "wrong key")
}

func TestOpen_Tampered(t *testing.T) {
	t.Parallel()

	k := NewKey()
	blob, err := Seal(k, []byte("\x00tamper me"))
	require.NoError(t, err)

	for i := range blob {
		changed := bytes.Clone(blob)
		changed[i] ^= 0x01

		_, err := Open(k, changed)
		assert.Errorf(t, err, "byte %d flipped", i)
	}

	for n := range len(blob) {
		_, err := Open(k, blob[:n])
		assert.Errorf(t, err, "truncated to %d bytes", n)
	}

	_, err = Open(k, append(bytes.Clone(blob), 0))
	assert.ErrorIs(t, err, ErrDecrypt, "byte appended")

	changed := bytes.Clone(blob)
	changed[0] = 0x02
	_, err = Open(k, changed)
	assert.ErrorIs(t, err, ErrUnsupportedVersion)
}

func TestValidBlobHeader(t *testing.T) {
	t.Parallel()

	assert.False(t, ValidBlobHeader(nil))
	assert.False(t, ValidBlobHeader([]byte{Version}))
	assert.False(t, ValidBlobHeader(append([]byte{Version}, make([]byte, MinBlobSize-2)...)))
	assert.True(t, ValidBlobHeader(append([]byte{Version}, make([]byte, MinBlobSize-1)...)))
	assert.False(t, ValidBlobHeader(append([]byte{0x02}, make([]byte, MinBlobSize-1)...)))
}

func TestEnvelope_RoundTrip(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		envelope Envelope
		want     Envelope
	}{
		{
			name:     "text",
			envelope: Envelope{Text: "hello ✓"},
			want:     Envelope{Text: "hello ✓"},
		},
		{
			name:     "text_and_file",
			envelope: Envelope{Text: "see attached", File: &File{Name: "a.pdf", MIME: "application/pdf", Data: []byte("%PDF")}},
			want:     Envelope{Text: "see attached", File: &File{Name: "a.pdf", MIME: "application/pdf", Data: []byte("%PDF")}},
		},
		{
			name:     "file_only_defaults",
			envelope: Envelope{File: &File{Name: "/tmp/x/../key.pem", Data: []byte{}}},
			want:     Envelope{File: &File{Name: "key.pem", MIME: DefaultMIME, Data: []byte{}}},
		},
		{
			name:     "empty_name",
			envelope: Envelope{File: &File{Name: "", MIME: "image/png", Data: []byte{1}}},
			want:     Envelope{File: &File{Name: "secret.png", MIME: "image/png", Data: []byte{1}}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := tt.envelope.Encode()
			require.NoError(t, err)

			got, err := DecodeEnvelope(data)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestEnvelope_Encode_Invalid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		envelope Envelope
		err      error
	}{
		{name: "empty", envelope: Envelope{}, err: ErrEmptySecret},
		{name: "invalid_utf8", envelope: Envelope{Text: "\xff"}, err: ErrInvalidEnvelope},
		{name: "long_name", envelope: Envelope{File: &File{Name: strings.Repeat("a", 256)}}, err: ErrInvalidEnvelope},
		{name: "long_mime", envelope: Envelope{File: &File{Name: "a", MIME: strings.Repeat("a", 256)}}, err: ErrInvalidEnvelope},
		{name: "non_ascii_mime", envelope: Envelope{File: &File{Name: "a", MIME: "text/plaín"}}, err: ErrInvalidEnvelope},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.envelope.Encode()
			assert.ErrorIs(t, err, tt.err)
		})
	}
}

func TestDecodeEnvelope_Truncated(t *testing.T) {
	t.Parallel()

	data, err := Envelope{Text: "abc", File: &File{Name: "n.txt", MIME: "text/plain", Data: []byte("data")}}.Encode()
	require.NoError(t, err)

	// Every prefix that cuts into the header fails. The file runs to the end, so a prefix that
	// only shortens it still decodes.
	headerLen := len(data) - len("data")
	for n := range headerLen {
		_, err := DecodeEnvelope(data[:n])
		assert.ErrorIsf(t, err, ErrInvalidEnvelope, "prefix of %d bytes", n)
	}

	got, err := DecodeEnvelope(data[:headerLen])
	require.NoError(t, err)
	assert.Empty(t, got.File.Data)
}

func TestDecodeEnvelope_Repairs(t *testing.T) {
	t.Parallel()

	data := []byte{envelopeTextFile, 0, 0, 0, 0, 0, 4}
	data = append(data, "a\x00/b"...)
	data = append(data, 3)
	data = append(data, "\xffx\x01"...)

	got, err := DecodeEnvelope(data)
	require.NoError(t, err)
	assert.Equal(t, "b", got.File.Name)
	assert.Equal(t, DefaultMIME, got.File.MIME)
}

func TestSanitizeName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		mime string
		want string
	}{
		{name: "plain.txt", mime: "text/plain", want: "plain.txt"},
		{name: "a/b/c.txt", mime: "text/plain", want: "c.txt"},
		{name: `a\b\c.txt`, mime: "text/plain", want: "c.txt"},
		{name: "../..", mime: "application/pdf", want: "secret.pdf"},
		{name: ".", mime: "", want: "secret.bin"},
		{name: "a\x00b", mime: "", want: "a_b"},
		{name: "a\x7fb\u0080c\u009bd", mime: "", want: "a_b_c_d"},
		{name: "invoice\u202efdp.sh", mime: "application/pdf", want: "invoice_fdp.sh"},
		{name: "\u2067a\u2069\u061cb\u200e\u200f.txt", mime: "", want: "_a__b__.txt"},
		{name: "\u00a0é\u00ff\u200d.txt", mime: "", want: "é\u00ff\u200d.txt"},
		{name: "  x  ", mime: "", want: "x"},
		{name: "", mime: "TEXT/Plain; charset=utf-8", want: "secret.txt"},
		{name: "\xff.txt", mime: "", want: "�.txt"},
		{name: ".hidden", mime: "", want: ".hidden"},
	}
	for _, tt := range tests {
		assert.Equalf(t, tt.want, SanitizeName(tt.name, tt.mime), "SanitizeName(%q, %q)", tt.name, tt.mime)
	}
}

func TestValidID(t *testing.T) {
	t.Parallel()

	assert.True(t, ValidID("Kx7mP2nQa81Z"))
	assert.True(t, ValidID("000000000000"))
	assert.False(t, ValidID(""))
	assert.False(t, ValidID("Kx7mP2nQa81"))
	assert.False(t, ValidID("Kx7mP2nQa81Z0"))
	assert.False(t, ValidID("Kx7mP2nQa81-"))
	assert.False(t, ValidID("Kx7mP2nQa81_"))
	assert.False(t, ValidID("Kx7mP2nQa81é"))
}

func TestNewLink(t *testing.T) {
	t.Parallel()

	key := Key(sequence(0, KeySize))

	tests := []struct {
		name    string
		server  string
		lang    string
		want    string
		wantErr bool
	}{
		{name: "root", server: "https://example.com", want: "https://example.com/s/Kx7mP2nQa81Z#" + key.String()},
		{name: "root_slash", server: "https://example.com/", want: "https://example.com/s/Kx7mP2nQa81Z#" + key.String()},
		{name: "base", server: "https://example.com/embrr", want: "https://example.com/embrr/s/Kx7mP2nQa81Z#" + key.String()},
		{name: "base_slash", server: "https://example.com/embrr/", want: "https://example.com/embrr/s/Kx7mP2nQa81Z#" + key.String()},
		{name: "port_lang", server: "http://127.0.0.1:7478", lang: "de", want: "http://127.0.0.1:7478/s/Kx7mP2nQa81Z?lng=de#" + key.String()},
		{name: "bad_scheme", server: "ftp://example.com", wantErr: true},
		{name: "no_host", server: "https:///embrr", wantErr: true},
		{name: "query", server: "https://example.com/?a=b", wantErr: true},
		{name: "bad_lang", server: "https://example.com", lang: "en US", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			link, err := NewLink(tt.server, "Kx7mP2nQa81Z", key, tt.lang)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want, link.String())

			parsed, err := ParseLink(link.String())
			require.NoError(t, err)
			assert.Equal(t, link, parsed)
		})
	}

	_, err := NewLink("https://example.com", "short", key, "")
	assert.ErrorIs(t, err, ErrInvalidID)
}

func TestParseLink(t *testing.T) {
	t.Parallel()

	key := Key(sequence(0, KeySize))

	link, err := ParseLink("https://example.com/a/b/s/Kx7mP2nQa81Z?lng=fr&x=1#" + key.String())
	require.NoError(t, err)
	assert.Equal(t, &Link{Server: "https://example.com/a/b", ID: "Kx7mP2nQa81Z", Key: key, Lang: "fr"}, link)
	assert.Equal(t, "https://example.com/a/b/api/v1", link.APIURL())

	link, err = ParseLink("https://example.com/s/Kx7mP2nQa81Z?lng=<script>#" + key.String())
	require.NoError(t, err)
	assert.Empty(t, link.Lang, "an invalid language is dropped")

	_, err = ParseLink("https://example.com/s/Kx7mP2nQa81Z#" + key.String()[:42])
	assert.ErrorIs(t, err, ErrInvalidKey)

	_, err = ParseLink("https://example.com/s/Kx7mP2nQa81!#" + key.String())
	assert.ErrorIs(t, err, ErrInvalidID)

	_, err = ParseLink("https://example.com/s/Kx7mP2nQa81Z")
	assert.ErrorIs(t, err, ErrInvalidLink)
}

func TestNormalizeServer(t *testing.T) {
	for in, want := range map[string]string{
		"https://example.com":         "https://example.com",
		" https://example.com/embrr/": "https://example.com/embrr",
		"http://127.0.0.1:7478/":      "http://127.0.0.1:7478",
	} {
		got, err := NormalizeServer(in)
		require.NoError(t, err, in)
		assert.Equal(t, want, got, in)
	}

	for _, in := range []string{"", "example.com", "ftp://example.com", "https://", "https://u:p@example.com", "https://example.com?x=1", "https://example.com/#k"} {
		_, err := NormalizeServer(in)
		assert.ErrorIs(t, err, ErrInvalidLink, in)
	}
}
