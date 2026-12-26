package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// useTempErrorLog points the shared error log at a temp directory for the
// duration of the test and returns the log path.
func useTempErrorLog(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("ORBIT_LOG_DIR", dir)
	return filepath.Join(dir, "error.log")
}

func readLog(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read error log %s: %v", path, err)
	}
	return string(b)
}

func TestLogPanicWritesTimestampedEntry(t *testing.T) {
	logPath := useTempErrorLog(t)
	func() {
		defer func() {
			if r := recover(); r != nil {
				LogPanic("test: boom", r)
			}
		}()
		panic("widget exploded")
	}()
	got := readLog(t, logPath)
	if !strings.Contains(got, "test: boom") || !strings.Contains(got, "widget exploded") {
		t.Fatalf("log missing panic details:\n%s", got)
	}
	if !strings.Contains(got, "goroutine ") {
		t.Fatalf("log missing stack trace:\n%s", got)
	}
	// Timestamp prefix "[YYYY-MM-DD HH:MM:SS.mmm] ".
	if len(got) < 25 || got[0] != '[' || got[11] != ' ' || got[24] != ']' {
		t.Fatalf("log entry is not timestamped: %q", got)
	}
}

func TestLogPanicAppends(t *testing.T) {
	logPath := useTempErrorLog(t)
	LogError("first", "one")
	LogError("second", "two")
	got := readLog(t, logPath)
	lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("want 2 log lines (append), got %d:\n%s", len(lines), got)
	}
	if !strings.Contains(lines[0], "first one") || !strings.Contains(lines[1], "second two") {
		t.Fatalf("unexpected log lines:\n%s", got)
	}
}

func TestLogErrorSilentOnUnwritablePath(t *testing.T) {
	// A regular file where the directory should be: MkdirAll fails and the
	// logger must fail silently instead of panicking.
	dir := t.TempDir()
	blocker := filepath.Join(dir, "logs")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ORBIT_LOG_DIR", blocker)
	LogError("quiet", "must not panic")
}

func TestGoAndRunRecoverPanics(t *testing.T) {
	logPath := useTempErrorLog(t)
	done := make(chan struct{})
	Go("test: goro", func() {
		defer close(done)
		panic("goroutine panic")
	})
	<-done
	Run("test: run", func() { panic("inline panic") })
	got := readLog(t, logPath)
	for _, want := range []string{"test: goro", "goroutine panic", "test: run", "inline panic"} {
		if !strings.Contains(got, want) {
			t.Fatalf("log missing %q:\n%s", want, got)
		}
	}
}

func TestErrorLogPathDefault(t *testing.T) {
	t.Setenv("ORBIT_LOG_DIR", "")
	p := ErrorLogPath()
	if p == "" {
		t.Skip("no per-user config directory on this machine")
	}
	if !strings.HasSuffix(p, filepath.Join("Orbit", "logs", "error.log")) {
		t.Fatalf("ErrorLogPath = %q", p)
	}
}
