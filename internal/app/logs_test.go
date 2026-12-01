package app

import (
	"strings"
	"testing"

	"devpkgs/internal/pm"
)

func TestLogLineIsSanitizedOnIngest(t *testing.T) {
	m := New()
	hostile := "installing \x1b]52;c;SGVsbG8=\x07done"

	next, _ := m.Update(pm.LogLineMsg{Line: hostile})
	m = next.(Model)

	if len(m.logLines) != 1 {
		t.Fatalf("expected one log line, got %d", len(m.logLines))
	}
	got := m.logLines[0]
	if strings.ContainsAny(got, "\x1b\x07") {
		t.Fatalf("control bytes survived ingest: %q", got)
	}
	if strings.Contains(got, "SGVsbG8=") {
		t.Fatalf("OSC payload survived ingest: %q", got)
	}
	if !strings.Contains(got, "installing") || !strings.Contains(got, "done") {
		t.Fatalf("printable text lost: %q", got)
	}
}

func TestLogOverlayDropsHostilePayload(t *testing.T) {
	m := New()
	m.width = 120
	m.height = 40
	// View() renders the loader until every tab has settled.
	for i := range m.states {
		m.states[i].loading = false
	}
	m.logLines = []string{"\x1b]52;c;SGVsbG8=\x07clipboard attempt", "\x1b[2Jcleared"}
	m.logOverlay = true

	out := m.View()
	if strings.Contains(out, "SGVsbG8=") {
		t.Fatal("OSC payload reached the rendered frame")
	}
	if !strings.Contains(out, "clipboard attempt") {
		t.Fatal("printable log text missing from the overlay")
	}
}

func TestLogBufferIsCapped(t *testing.T) {
	m := New()
	for i := 0; i < maxLogLines+137; i++ {
		m.appendLog("line")
	}

	if len(m.logLines) != maxLogLines {
		t.Fatalf("log buffer = %d lines, want cap %d", len(m.logLines), maxLogLines)
	}

	// The newest line must survive the trim.
	m.appendLog("newest")
	if m.logLines[len(m.logLines)-1] != "newest" {
		t.Fatal("newest line was dropped by the cap")
	}
}

func TestStartLogStreamReleasesOldListener(t *testing.T) {
	m := New()
	old := m.logChan
	m.logActive = false // previous action finished

	m.startLogStream()

	if m.logChan == old {
		t.Fatal("startLogStream reused the old channel")
	}
	select {
	case _, ok := <-old:
		if ok {
			t.Fatal("old channel delivered a message instead of closing")
		}
	default:
		t.Fatal("old channel was not closed, its listener stays parked forever")
	}
	if !m.logActive {
		t.Fatal("new stream should be marked active")
	}
}

func TestSanitizeNpmAndPipIngest(t *testing.T) {
	npm := sanitizeNpmDetails(map[string]*pm.NpmDetailData{
		"x": {Name: "x", Description: "\x1b[31mred\x1b[0m text", Homepage: "\x1b]8;;http://evil\x07link"},
	})
	if got := npm["x"].Description; strings.ContainsAny(got, "\x1b\x07") {
		t.Fatalf("npm description not sanitized: %q", got)
	}
	if got := npm["x"].Homepage; strings.ContainsAny(got, "\x1b\x07") {
		t.Fatalf("npm homepage not sanitized: %q", got)
	}

	pip := sanitizePipDetails(map[string]*pm.PipDetailData{
		"y": {Summary: "ok \x1b[2Jclear", Author: "\x07bell"},
	})
	if got := pip["y"].Summary; strings.ContainsAny(got, "\x1b\x07") {
		t.Fatalf("pip summary not sanitized: %q", got)
	}

	results := sanitizeSearchResults([]pm.SearchResult{{Name: "a\x1bb", Description: "d\x1b[0m"}})
	if strings.ContainsAny(results[0].Name+results[0].Description, "\x1b") {
		t.Fatalf("search result not sanitized: %+v", results[0])
	}
}

func TestRenderSectionDoesNotBreakStyledTruncation(t *testing.T) {
	applyTheme(themes[0])
	long := strings.Repeat("word ", 60)
	out := renderSection(40, "Description", long)

	// The clamp must cut plain text, never an escape sequence: every ESC must
	// still be followed by a complete CSI sequence terminated by a letter.
	for i := 0; i < len(out); i++ {
		if out[i] != 0x1b {
			continue
		}
		if i+1 >= len(out) || out[i+1] != '[' {
			t.Fatalf("dangling escape at %d in %q", i, out)
		}
	}
	lines := strings.Split(out, "\n")
	if len(lines) != 4 { // title + 3 clamped lines
		t.Fatalf("expected 4 lines, got %d: %q", len(lines), out)
	}
	if !strings.HasSuffix(lines[3], "...") {
		t.Fatalf("clamped line missing ellipsis: %q", lines[3])
	}
}
