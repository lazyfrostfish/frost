package appui

import (
	"strings"
	"testing"

	"orbit/internal/orbit"
	"orbit/internal/term"

	"github.com/egoist/mygo/ui"
)

func TestRunPtySessionLifecycleHelpers(t *testing.T) {
	// Session writeRaw/resize/close are safe without a PTY or widget.
	s := &runPtySession{seq: 7}
	if n, err := s.writeRaw([]byte("hello")); err != nil || n != 5 {
		t.Fatalf("writeRaw without pty = %d, %v", n, err)
	}
	if err := s.writeInput("line"); err != nil {
		t.Fatalf("writeInput without pty = %v", err)
	}
	s.closeInput() // must not panic without a PTY
	s.resize(10, 2)
	s.resize(100, 24)
	s.close()

	w := term.NewWidget(40, 8, nil)
	w.Feed([]byte("prompt"))
	if !strings.Contains(w.Screen().Text(), "prompt") {
		t.Fatalf("widget screen = %q, want prompt", w.Screen().Text())
	}
	s.mu.Lock()
	s.widget = w
	s.mu.Unlock()
	// With a widget but no PTY attached, writeInput/writeRaw stay no-ops.
	if err := s.writeInput("hello"); err != nil {
		t.Fatalf("writeInput with widget = %v", err)
	}
	if n, err := s.writeRaw([]byte("x")); err != nil || n != 1 {
		t.Fatalf("writeRaw without PTY = %d, %v", n, err)
	}
	s.resize(100, 24) // no PTY: resize only updates the widget
}

func TestRunConsoleCurrentSessionCleared(t *testing.T) {
	a := &App{}
	s1 := a.startRunConsole(1)
	if got := a.currentRunConsole(); got != s1 {
		t.Fatal("currentRunConsole did not return the started session")
	}
	s2 := a.startRunConsole(2)
	if got := a.currentRunConsole(); got != s2 {
		t.Fatal("startRunConsole should replace the active session")
	}
	// Ending an older sequence must not clear the newer session.
	a.endRunConsole(1)
	if got := a.currentRunConsole(); got != s2 {
		t.Fatal("endRunConsole of an old sequence cleared the active session")
	}
	a.endRunConsole(2)
	if got := a.currentRunConsole(); got != nil {
		t.Fatal("endRunConsole did not clear the active session")
	}
	// Starting a new session closes the previous one.
	s3 := a.startRunConsole(3)
	a.startRunConsole(4)
	s3.mu.Lock()
	closedPty := s3.pty
	s3.mu.Unlock()
	if closedPty != nil {
		t.Fatal("replaced session should have closed its PTY")
	}
	a.endRunConsole(4)
}

func TestRunEntryLabelFallsBackToConfig(t *testing.T) {
	a := &App{
		project:   ui.NewSignal[*orbit.Project](nil),
		runConfig: ui.NewSignal(""),
		tabs:      ui.NewSignalFunc([]*tab{}, func(a, b []*tab) bool { return len(a) == len(b) }),
		active:    ui.NewSignal(0),
	}
	if got := a.runEntryLabel(); got != "运行" {
		t.Errorf("empty label = %q, want 运行", got)
	}
	a.runConfig.Set("go run .")
	if got := a.runEntryLabel(); got != "go run ." {
		t.Errorf("config label = %q, want go run .", got)
	}
	root := t.TempDir()
	mainGo := runTab(root, "main.go", "package main\nfunc main(){}\n")
	a.project.Set(&orbit.Project{Root: root})
	a.tabs.Set([]*tab{mainGo})
	a.active.Set(0)
	if got := a.runEntryLabel(); got != "main.go" {
		t.Errorf("file label = %q, want main.go", got)
	}
}

func TestRunPtyCommandWrapsShell(t *testing.T) {
	cmd := runPtyCommand("go run .")
	if !strings.Contains(cmd, "go run .") {
		t.Errorf("runPtyCommand = %q, want the original command", cmd)
	}
	if strings.Contains(cmd, "\n") {
		t.Errorf("runPtyCommand should be a single line: %q", cmd)
	}
}

func TestCopyRunLinesTextTrimming(t *testing.T) {
	// The line-buffered path joins lines with newlines and trims trailing
	// newlines. This mirrors the text-building part of copyRunOutput
	// without touching the native clipboard.
	a := &App{
		runVersion: ui.NewSignal(0),
		project:    ui.NewSignal[*orbit.Project](nil),
	}
	a.output = []orbit.RunLine{
		{Stream: "stdout", Text: "first"},
		{Stream: "stdout", Text: ""},
		{Stream: "stderr", Text: "second  "},
	}
	lines := a.runLines()
	var b strings.Builder
	for _, l := range lines {
		b.WriteString(l.Text)
		b.WriteByte('\n')
	}
	got := strings.TrimRight(b.String(), "\n")
	want := "first\n\nsecond  "
	if got != want {
		t.Fatalf("collected run text = %q, want %q", got, want)
	}
	if n := len(a.runLines()); n != 3 {
		t.Fatalf("runLines count = %d, want 3", n)
	}
	// addRunLineSeq ignores lines from an older run sequence.
	a.runSeq = 5
	a.addRunLineSeq(4, orbit.RunLine{Stream: "stdout", Text: "stale"})
	if n := len(a.runLines()); n != 3 {
		t.Fatalf("stale sequence line was appended: %d lines", n)
	}
	a.addRunLineSeq(5, orbit.RunLine{Stream: "stdout", Text: "fresh"})
	lines = a.runLines()
	if len(lines) != 4 || lines[3].Text != "fresh" {
		t.Fatalf("current sequence line missing: %+v", lines)
	}
	// runLines returns a copy: mutating it must not affect the App.
	lines[0].Text = "mutated"
	if a.runLines()[0].Text != "first" {
		t.Fatal("runLines did not return a copy")
	}
}

func TestTermScreenTextTrimmingForClipboard(t *testing.T) {
	// Mirror the PTY path of copyRunOutput: the live terminal screen text
	// has trailing spaces/blank rows trimmed.
	w := term.NewWidget(40, 6, nil)
	w.Feed([]byte("hello world\r\nsecond line   \r\n"))
	text := strings.TrimRight(w.Screen().Text(), " \n")
	for strings.HasSuffix(text, "\n") || strings.HasSuffix(text, " \n") {
		text = strings.TrimRight(strings.TrimRight(text, "\n"), " ")
	}
	if text != "hello world\nsecond line" {
		t.Fatalf("trimmed screen text = %q", text)
	}

	// An all-blank screen produces no text to copy (copyRunOutput skips the
	// clipboard and toast in that case).
	blank := term.NewWidget(20, 4, nil)
	text = strings.TrimRight(blank.Screen().Text(), " \n")
	if text != "" {
		t.Fatalf("blank screen text = %q, want empty", text)
	}
}
