// Package core contains small process-level helpers shared by the orbit
// service and the terminal emulator.
package core

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"time"
)

// errorLogMu serializes appends to the shared error log so concurrent
// recoveries from different goroutines do not interleave their stacks.
var errorLogMu sync.Mutex

// ErrorLogPath returns the path of Orbit's error log:
// %APPDATA%\Orbit\logs\error.log on Windows (os.UserConfigDir) and the
// equivalent per-user config directory elsewhere. It returns "" when no
// per-user directory can be determined.
func ErrorLogPath() string {
	if dir := strings.TrimSpace(os.Getenv("ORBIT_LOG_DIR")); dir != "" {
		return filepath.Join(dir, "error.log")
	}
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		return ""
	}
	return filepath.Join(base, "Orbit", "logs", "error.log")
}

// LogPanic records a recovered panic value and its stack trace in the error
// log. It never panics: any failure to write the log is ignored.
func LogPanic(where string, r any) {
	LogError(where, fmt.Sprintf("panic: %v\n%s", r, debug.Stack()))
}

// LogError appends one timestamped entry to the error log, creating the
// log directory when needed. Write failures are silent.
func LogError(where, msg string) {
	path := ErrorLogPath()
	if path == "" {
		return
	}
	errorLogMu.Lock()
	defer errorLogMu.Unlock()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	ts := time.Now().Format("2006-01-02 15:04:05.000")
	_, _ = fmt.Fprintf(f, "[%s] %s %s\n", ts, where, strings.TrimRight(msg, "\n"))
}

// Go runs fn in a new goroutine with panic recovery, recording a recovered
// panic in the error log instead of crashing the process.
func Go(where string, fn func()) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				LogPanic(where, r)
			}
		}()
		fn()
	}()
}

// Run calls fn and recovers any panic it raises, recording it in the error
// log. It is meant for callbacks invoked from foreign goroutines (PTY
// readers, LSP readers, UI queues) where one bad callback must not take the
// whole process down.
func Run(where string, fn func()) {
	defer func() {
		if r := recover(); r != nil {
			LogPanic(where, r)
		}
	}()
	fn()
}
