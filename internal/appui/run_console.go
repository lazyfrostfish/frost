package appui

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"orbit/internal/core"
	"orbit/internal/orbit"
	"orbit/internal/term"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// runPtySession is the interactive console of the Run tool window: the
// command runs inside a real pseudo terminal (ConPTY on Windows) so the
// program sees a terminal on stdin/stdout, and typing goes straight into
// the panel. This is what makes interactive programs (prompts, REPLs,
// line readers that echo or wait on a TTY) work by clicking the Run output
// and typing, as in a real IDE console, instead of having to type into a
// separate single-line input box.
type runPtySession struct {
	seq uint64

	mu       sync.Mutex
	pty      *core.PTY
	widget   *term.Widget
	finished bool
	exitCode int
}

// ptyWriter lets the Run console feed typed text (or the fallback stdin
// input line) into the running program.
type ptyWriter struct{ s *runPtySession }

func (w ptyWriter) Write(p []byte) (n int, err error) {
	return w.s.writeRaw(p)
}

func (s *runPtySession) writeRaw(p []byte) (int, error) {
	s.mu.Lock()
	p2 := s.pty
	s.mu.Unlock()
	if p2 == nil {
		return len(p), nil
	}
	if err := p2.Write(p); err != nil {
		return 0, err
	}
	return len(p), nil
}

// writeInput forwards one typed line (sent from the fallback input field)
// to the running program's terminal, ending it with a carriage return.
func (s *runPtySession) writeInput(text string) error {
	if _, err := s.writeRaw([]byte(text + "\r")); err != nil {
		return err
	}
	return nil
}

// Clear asks the running program to clear its terminal screen (ED 2, ED 3
// to drop the scrollback, then home the cursor). It writes the standard
// escape sequences to the PTY; a full-screen program such as vim redraws on
// the next frame instead of repainting its stale buffer.
func (s *runPtySession) clear() error {
	_, err := s.writeRaw([]byte("\x1b[2J\x1b[3J\x1b[H"))
	return err
}

// closeInput sends the console's end-of-input sequence (Ctrl+D).
func (s *runPtySession) closeInput() {
	_, _ = s.writeRaw([]byte{4})
}

func (s *runPtySession) resize(cols, rows int) {
	if cols < 20 || rows < 4 {
		return
	}
	s.mu.Lock()
	p := s.pty
	w := s.widget
	s.mu.Unlock()
	if w != nil {
		w.Resize(cols, rows)
	}
	if p != nil {
		_ = p.Resize(cols, rows)
	}
}

func (s *runPtySession) close() {
	s.mu.Lock()
	p := s.pty
	s.pty = nil
	s.mu.Unlock()
	if p != nil {
		_ = p.Close()
	}
}

// runSessMu guards the current interactive run console.
var (
	runSessMu sync.Mutex
	runSess   *runPtySession
)

// startRunConsole replaces the active run console with a fresh session for
// seq (which keeps the console bound to the newest run).
func (a *App) startRunConsole(seq uint64) *runPtySession {
	s := &runPtySession{seq: seq}
	runSessMu.Lock()
	old := runSess
	runSess = s
	runSessMu.Unlock()
	if old != nil {
		old.close()
	}
	return s
}

// currentRunConsole returns the active run console session, if any.
func (a *App) currentRunConsole() *runPtySession {
	runSessMu.Lock()
	defer runSessMu.Unlock()
	return runSess
}

// endRunConsole clears the active run console when it belongs to seq.
func (a *App) endRunConsole(seq uint64) {
	runSessMu.Lock()
	s := runSess
	if s != nil && s.seq == seq {
		runSess = nil
	}
	runSessMu.Unlock()
	if s != nil {
		s.close()
	}
}

// runPtyEnv is the environment of a run console: the process environment
// plus Orbit's terminal variables (starship), like a terminal session.
func runPtyEnv() []string {
	return append(os.Environ(), orbit.Env()...)
}

// startRunPty launches command for the Run console in dir (the project root
// when empty), filling s with the live PTY and its terminal grid. It
// returns an error when no terminal could be created; the caller then
// falls back to the plain line-pipe run.
// runPtyCommand wraps a run command so the pseudo terminal starts a shell
// that interprets it: CreateProcess does not expand shell operators like
// && or .exe lookup, so the raw command string would be parsed as a program
// name and fail with GetFileAttributesEx / cannot find the file.
func runPtyCommand(command string) string {
	if runtime.GOOS == "windows" {
		return `cmd.exe /C ` + command
	}
	return `/bin/sh -c ` + shellQuote(command)
}

func startRunPty(s *runPtySession, dir, command string, onExit func(code int)) error {
	if s == nil || strings.TrimSpace(command) == "" {
		return fmt.Errorf("empty run console command")
	}
	const cols, rows = 100, 24
	var pty *core.PTY
	w := term.NewWidget(cols, rows, func(b []byte) {
		if pty != nil {
			_ = pty.Write(b)
		}
	})
	pty, err := core.StartPTY(runPtyCommand(command), dir, cols, rows, runPtyEnv(), func(b []byte) {
		defer func() { _ = recover() }()
		w.Feed(b)
	})
	if err != nil {
		return err
	}
	w.SetResize(func(c, r int) { _ = pty.Resize(c, r) })
	s.mu.Lock()
	s.pty = pty
	s.widget = w
	s.mu.Unlock()
	safeGo("appui goroutine", func() {
		code := pty.Wait()
		s.mu.Lock()
		s.finished = true
		s.exitCode = code
		s.mu.Unlock()
		if onExit != nil {
			onExit(code)
		}
	})
	return nil
}

// runViewKey is the visual configuration of the run console widget: theme,
// palette, font and size. The widget element is rebuilt only when this
// changes, so a theme change elsewhere in the window does not rebuild the
// console element and lose its keyboard focus.
type runViewKey struct {
	theme   int
	console string
	dark    bool
	family  string
	size    float32
	bg      s.Color
	fg      s.Color
	ansi    [16]uint32
}

// runConsoleView renders the live terminal of the Run console inside the
// Run tool window body. Typing goes straight to the program once the
// console has focus; clicking the console focuses it.
func (a *App) runConsoleView(sess *runPtySession) {
	sess.mu.Lock()
	w := sess.widget
	sess.mu.Unlock()
	if w == nil {
		return
	}
	// The widget is kept across theme changes: switching the theme rebuilds
	// the view, but the console keeps its focus and can still be typed into.
	ui.DynamicOn(func() runViewKey {
		family := terminalFont()
		size := float32(setTerminalSize.Get())
		fg, ansi := terminalPalette(setConsoleTheme.Get(), isDarkTheme())
		return runViewKey{
			theme:   themeVersion.Get(),
			console: setConsoleTheme.Get(),
			dark:    isDarkTheme(),
			family:  family,
			size:    size,
			bg:      editorBg(),
			fg:      fg,
			ansi:    ansi,
		}
	}, func(k runViewKey) {
		family := k.family
		if family == "" {
			family = fontTerm
		}
		w.ViewOnTheme(family, k.size, k.bg, k.fg, k.ansi).
			Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.Cursor(s.CursorText)).
			OnClick(func() { a.focusRunConsole() })
	})
	// Ask for focus after the console element is built so the user can type
	// immediately after starting a run, without clicking the output first.
	safeEffect(func() {
		ui.Untrack(func() struct{} {
			ui.Current().After(30*time.Millisecond, func() {
				if a.currentRunConsole() == sess {
					sess.mu.Lock()
					ww := sess.widget
					sess.mu.Unlock()
					if ww != nil {
						ww.Focus()
					}
				}
			})
			return struct{}{}
		})
	})
}

// focusRunConsole sends keyboard focus to the run console widget so the
// user can type directly after clicking the output.
func (a *App) focusRunConsole() {
	s := a.currentRunConsole()
	if s == nil {
		return
	}
	s.mu.Lock()
	w := s.widget
	s.mu.Unlock()
	if w != nil {
		w.Focus()
	}
}

// runEntryLabel returns the human label of the current run target for the
// panel title (e.g. "main.go" or the run config name).
func (a *App) runEntryLabel() string {
	if t := a.activeTab(); t != nil {
		if entry, _, ok := fileRunEntry(t, a.currentProjectRoot()); ok && entry.Target != "" {
			return entry.Target
		}
	}
	if cfg := strings.TrimSpace(a.runConfig.Peek()); cfg != "" {
		return cfg
	}
	return "运行"
}
