package app

import "testing"

func TestSanitizeText(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"plain text", "plain text", "plain text"},
		{"osc52 clipboard payload", "\x1b]52;c;SGVsbG8=\x07", ""},
		{"csi colour codes", "pkg \x1b[31mred\x1b[0m done", "pkg red done"},
		{"csi clear screen", "a\x1b[2Jb", "ab"},
		{"c0 nul and bel", "a\x00b\x07c", "abc"},
		{"crlf keeps newline", "line\r\nnext", "line\nnext"},
		{"utf8, emoji, cjk, box drawing", "日本語 😀 ╭─╮ e\u0301", "日本語 😀 ╭─╮ e\u0301"},
		{"unterminated osc", "tail\x1b]0;unterminated", "tail"},
		{"unterminated csi", "tail\x1b[31", "tail"},
		{"osc terminated by st", "a\x1b]0;title\x1b\\b", "ab"},
		{"dcs sequence", "a\x1bPq#0;2;0;0;0\x1b\\b", "ab"},
		{"single char escape", "a\x1bcb", "ab"},
		{"del and raw c1", "a\x7fb\x9bc", "abc"},
		{"encoded c1 rune", "a\u009bb", "ab"},
		{"tab is preserved", "a\tb", "a\tb"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SanitizeText(tt.in); got != tt.want {
				t.Fatalf("SanitizeText(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestSanitizeTextIdempotent(t *testing.T) {
	inputs := []string{
		"plain text",
		"pkg \x1b[31mred\x1b[0m done",
		"\x1b]52;c;SGVsbG8=\x07",
		"line\r\nnext",
		"a\x1bPdata\x1b\\b",
		"tail\x1b]0;unterminated",
		"日本語 😀 ╭─╮",
	}

	for _, in := range inputs {
		once := SanitizeText(in)
		twice := SanitizeText(once)
		if twice != once {
			t.Fatalf("SanitizeText not idempotent for %q: %q then %q", in, once, twice)
		}
	}
}

func TestSanitizeLine(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"plain text", "plain text", "plain text"},
		{"drops cr and lf", "line\r\nnext", "line"},
		{"drops bare lf", "one\ntwo", "one"},
		{"strips escape sequences", "\x1b[32mok\x1b[0m\n", "ok"},
		{"strips osc52", "\x1b]52;c;SGVsbG8=\x07", ""},
		{"keeps unicode", "日本語 😀 ╭─╮", "日本語 😀 ╭─╮"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SanitizeLine(tt.in); got != tt.want {
				t.Fatalf("SanitizeLine(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
