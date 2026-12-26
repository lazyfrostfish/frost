package term

import (
	"sync"
	"sync/atomic"

	"orbit/internal/core"
)

// Session is one live terminal: a ConPTY shell wired to a Widget.
type Session struct {
	w       *Widget
	pty     *core.PTY
	Shell   string // the shell selector it was started with
	mu      sync.Mutex
	once    sync.Once
	done    chan struct{}
	closing atomic.Bool
}

// StartSession launches a shell (ConPTY on Windows) wired to a new Widget of
// the given grid size. onData-driven output feeds the widget; keys feed the
// PTY. dir is the working directory; shell is a selector like "powershell",
// "cmd", "wsl" or "ssh:host".
func StartSession(dir, shell string, cols, rows int) (*Session, error) {
	return startSession(dir, ShellCommand(shell), shell, cols, rows)
}

// StartCommandSession launches a one-off command in an interactive terminal
// session, titled title in the tab strip. It backs integrations such as
// Television that need a real TUI terminal.
func StartCommandSession(dir, command, title string, cols, rows int) (*Session, error) {
	return startSession(dir, command, title, cols, rows)
}

func startSession(dir, command, shell string, cols, rows int) (*Session, error) {
	w := NewWidget(cols, rows, nil)
	sess := &Session{w: w, Shell: shell, done: make(chan struct{})}
	pty, err := core.StartPTY(command, dir, cols, rows, ShellEnv(), func(b []byte) {
		if sess.closing.Load() {
			return
		}
		// Output can still arrive while the session is tearing down; never
		// let a late PTY callback panic the app.
		defer func() {
			if r := recover(); r != nil {
				core.LogPanic("term: PTY output", r)
			}
		}()
		w.Feed(b)
	})
	if err != nil {
		return nil, err
	}
	sess.pty = pty
	w.write = func(b []byte) { _ = pty.Write(b) }
	w.onResize = sess.Resize
	go func() {
		select {
		case <-pty.Done():
		case <-sess.done:
		}
		sess.finish()
	}()
	return sess, nil
}

// Widget returns the terminal's view model.
func (s *Session) Widget() *Widget { return s.w }

// Resize resizes both the grid and the PTY.
func (s *Session) Resize(cols, rows int) {
	if s == nil || s.closing.Load() {
		return
	}
	s.w.Resize(cols, rows)
	if s.pty != nil {
		_ = s.pty.Resize(cols, rows)
	}
}

// Done is closed when the shell exits.
func (s *Session) Done() <-chan struct{} { return s.done }

// finish closes done exactly once, whether the shell exits on its own or
// Close is called from the UI.
func (s *Session) finish() {
	s.closing.Store(true)
	if s.w != nil {
		s.w.close()
	}
	s.once.Do(func() {
		if s.done != nil {
			close(s.done)
		}
	})
}

// Close terminates the shell.
func (s *Session) Close() error {
	s.closing.Store(true)
	if s.w != nil {
		s.w.close()
	}
	// Close the PTY first so its reader stops before done is signalled.
	var err error
	if s.pty != nil {
		err = s.pty.Close()
	}
	s.finish()
	return err
}

// Text returns the visible screen text (tests, debugging).
func (s *Session) Text() string { return s.w.scr.Text() }
