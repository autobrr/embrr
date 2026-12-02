package clientcmd

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// escapedNotice follows text that escapeControls changed. The sender picks the text, and a
// terminal acts on what it reads: OSC 52 writes the clipboard, CSI moves the cursor and erases
// what was shown.
const escapedNotice = "The text holds control characters, shown escaped so the terminal does not act on them. Pipe or redirect the output for the exact bytes."

// escapeControls returns s with every character a terminal would act on written as an escape, and
// whether there was one. That is C0 except \n and \t, a \r that is not part of \r\n, DEL, C1
// (U+0080 to U+009F) and any byte that is not valid UTF-8, which an 8-bit terminal reads as C1.
func escapeControls(s string) (string, bool) {
	var (
		b       strings.Builder
		escaped bool
	)

	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])

		var esc string

		switch {
		case r == utf8.RuneError && size == 1:
			esc = fmt.Sprintf(`\x%02x`, s[i])

		case r == '\n', r == '\t', r == '\r' && strings.HasPrefix(s[i+size:], "\n"):
			// Line breaks and tabs are what text is made of, and a terminal only moves on them.

		case r == '\r':
			esc = `\r`

		case r < 0x20, r == 0x7f:
			esc = fmt.Sprintf(`\x%02x`, r)

		case r >= 0x80 && r <= 0x9f:
			esc = fmt.Sprintf(`\u%04x`, r)
		}

		if esc != "" {
			if !escaped {
				b.Grow(len(s) + 16)
				b.WriteString(s[:i])
				escaped = true
			}

			b.WriteString(esc)
		} else if escaped {
			b.WriteString(s[i : i+size])
		}

		i += size
	}

	if !escaped {
		return s, false
	}

	return b.String(), true
}

// escapeJSONControls writes DEL and C1 in encoded JSON as \u escapes for a terminal. The encoder
// escapes C0 already, and an escape inside a JSON string decodes to the same character, so what a
// program reads from the output does not change.
func escapeJSONControls(data []byte) []byte {
	var out []byte

	for i := 0; i < len(data); {
		r, size := utf8.DecodeRune(data[i:])

		if r == 0x7f || (r >= 0x80 && r <= 0x9f) {
			if out == nil {
				out = append(make([]byte, 0, len(data)+16), data[:i]...)
			}

			out = fmt.Appendf(out, `\u%04x`, r)
		} else if out != nil {
			out = append(out, data[i:i+size]...)
		}

		i += size
	}

	if out == nil {
		return data
	}

	return out
}
