package app

import (
	"strings"
	"unicode/utf8"
)

// SanitizeText removes terminal control sequences and control characters that
// could drive the terminal (CSI, OSC, DCS, C0, C1, DEL). It preserves
// printable text, valid UTF-8, '\n' and '\t'.
//
// Log lines are the raw stdout/stderr of package managers and their postinstall
// scripts, and registry descriptions come from remote JSON, so neither can be
// trusted. A hostile or merely broken line can move the cursor, recolour the
// UI, or carry an OSC 52 payload that rewrites the user's clipboard when the
// app runs in a web terminal. Everything is therefore filtered at the render
// boundary.
func SanitizeText(s string) string {
	var b strings.Builder
	b.Grow(len(s))

	for i := 0; i < len(s); {
		c := s[i]

		if c == 0x1b { // ESC starts an escape sequence
			i = skipEscape(s, i)
			continue
		}
		if c < 0x20 { // C0 controls
			if c == '\n' || c == '\t' {
				b.WriteByte(c)
			}
			i++
			continue
		}
		if c == 0x7f { // DEL
			i++
			continue
		}
		if c < 0x80 { // printable ASCII
			b.WriteByte(c)
			i++
			continue
		}

		// Multibyte UTF-8: keep valid, printable runes; drop stray bytes
		// (which include raw 8-bit C1) and encoded control runes.
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			i++
			continue
		}
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) {
			i += size
			continue
		}
		b.WriteString(s[i : i+size])
		i += size
	}

	return b.String()
}

// SanitizeLine is SanitizeText for one line: also drops '\r' and '\n',
// keeping only the text before the first line ending.
func SanitizeLine(s string) string {
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		s = s[:i]
	}
	return SanitizeText(s)
}

// skipEscape returns the index just past the escape sequence starting at s[i],
// where s[i] is ESC. Unterminated sequences consume the rest of the input.
func skipEscape(s string, i int) int {
	j := i + 1
	if j >= len(s) {
		return len(s)
	}

	switch s[j] {
	case '[': // CSI: ESC [ ... final byte 0x40-0x7E
		j++
		for j < len(s) {
			c := s[j]
			if c >= 0x40 && c <= 0x7e {
				return j + 1
			}
			if c < 0x20 || c > 0x7e { // malformed, resume at this byte
				return j
			}
			j++
		}
		return len(s)

	case ']': // OSC: ESC ] ... BEL or ST
		j++
		for j < len(s) {
			if s[j] == 0x07 {
				return j + 1
			}
			if s[j] == 0x1b && j+1 < len(s) && s[j+1] == '\\' {
				return j + 2
			}
			j++
		}
		return len(s)

	case 'P', 'X', '^', '_': // DCS, SOS, PM, APC: ... ST
		j++
		for j < len(s) {
			if s[j] == 0x1b && j+1 < len(s) && s[j+1] == '\\' {
				return j + 2
			}
			j++
		}
		return len(s)

	default: // single-character escape (including a lone ST)
		return j + 1
	}
}
