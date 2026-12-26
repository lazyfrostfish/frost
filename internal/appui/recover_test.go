package appui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"orbit/internal/core"
	"orbit/internal/orbit"

	"github.com/egoist/mygo/ui"
)

// useTempErrorLog points the shared error log at a temp directory for the
// test and returns the log path.
func useTempErrorLog(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("ORBIT_LOG_DIR", dir)
	return filepath.Join(dir, "error.log")
}

func readAppLog(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read error log %s: %v", path, err)
	}
	return string(b)
}

// TestPostUIWithoutContextQueuesAndRecovers verifies a callback posted before
// the window exists is held (never panics) and a panic in that callback on the
// UI thread is logged instead of crashing.
func TestPostUIWithoutContextQueuesAndRecovers(t *testing.T) {
	logPath := useTempErrorLog(t)
	postMu.Lock()
	oldCtx := appCtx
	oldQueue := postQueue
	appCtx = nil
	postQueue = nil
	postMu.Unlock()
	defer func() {
		postMu.Lock()
		appCtx = oldCtx
		postQueue = oldQueue
		postMu.Unlock()
	}()

	ran := false
	postUI(func() {
		ran = true
		panic("ui callback boom")
	})
	if ran {
		t.Fatal("callback ran before a window context existed")
	}
	postMu.Lock()
	queued := len(postQueue)
	postMu.Unlock()
	if queued != 1 {
		t.Fatalf("queued callbacks = %d, want 1", queued)
	}

	// Simulate the UI thread running the queued callback: it must not panic
	// and the panic must land in the error log.
	pending := postQueue[0]
	postMu.Lock()
	postQueue = nil
	postMu.Unlock()
	pending()
	if !ran {
		t.Fatal("queued callback did not run")
	}
	got := readAppLog(t, logPath)
	if !strings.Contains(got, "appui post") || !strings.Contains(got, "ui callback boom") {
		t.Fatalf("panic was not logged:\n%s", got)
	}
}

func TestSetAppCtxNilKeepsQueue(t *testing.T) {
	postMu.Lock()
	oldCtx := appCtx
	oldQueue := postQueue
	appCtx = nil
	postQueue = nil
	postMu.Unlock()
	defer func() {
		postMu.Lock()
		appCtx = oldCtx
		postQueue = oldQueue
		postMu.Unlock()
	}()

	postUI(func() {})
	postUI(func() {})
	setAppCtx(nil)
	postMu.Lock()
	n := len(postQueue)
	postMu.Unlock()
	if n != 2 {
		t.Fatalf("queue length after setAppCtx(nil) = %d, want 2", n)
	}
}

func TestSafeRunLogsPanic(t *testing.T) {
	logPath := useTempErrorLog(t)
	safeRun(func() { panic("effect boom") })
	got := readAppLog(t, logPath)
	if !strings.Contains(got, "appui effect boom") && !strings.Contains(got, "effect boom") {
		t.Fatalf("panic was not logged:\n%s", got)
	}
}

func TestSafeGoAndCoreRunLogPanic(t *testing.T) {
	logPath := useTempErrorLog(t)
	done := make(chan struct{})
	safeGo("appui test goroutine", func() {
		defer close(done)
		panic("goroutine boom")
	})
	<-done
	core.Run("appui test inline", func() { panic("inline boom") })
	got := readAppLog(t, logPath)
	for _, want := range []string{"goroutine boom", "inline boom"} {
		if !strings.Contains(got, want) {
			t.Fatalf("log missing %q:\n%s", want, got)
		}
	}
}

// TestCopyRunOutputEmptyConsoleToasts ensures the copy button gives feedback
// even when there is no output yet and never panics without a window.
func TestCopyRunOutputEmptyConsoleToasts(t *testing.T) {
	a := &App{}
	runMu := &a.runMu
	runMu.Lock()
	a.output = nil
	runMu.Unlock()
	// No PTY session: falls through to the line-buffer path and should only
	// toast (which is a no-op without a window, never a panic).
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("copyRunOutput panicked without a window: %v", r)
			}
		}()
		a.copyRunOutput()
	}()
}

// TestClearRunEmptyLines verifies clearRun drops collected output and stays
// safe without a window when no PTY console is active.
func TestClearRunEmptyLines(t *testing.T) {
	a := &App{runVersion: ui.NewSignal(0)}
	a.runMu.Lock()
	a.output = []orbit.RunLine{{Stream: "stdout", Text: "hello"}}
	a.runMu.Unlock()
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("clearRun panicked without a window: %v", r)
			}
		}()
		a.clearRun()
	}()
	if lines := a.runLines(); len(lines) != 0 {
		t.Fatalf("clearRun left %d lines", len(lines))
	}
}
