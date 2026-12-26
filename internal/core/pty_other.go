//go:build !windows

package core

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
)

// PTY is a Unix shell session backed by pipes. It gives scripts and line
// oriented commands a working terminal on Linux/macOS (Windows uses ConPTY
// for full terminal emulation); window resizing is a no-op because there is
// no pseudo-terminal to resize.
type PTY struct {
	cmd  *exec.Cmd
	in   io.WriteCloser
	out  *os.File
	done chan struct{}
	once sync.Once
}

// StartPTY launches command in the given directory. Every chunk of output is
// passed to onData until the session ends. env, when non-nil, replaces the
// child environment.
func StartPTY(command, dir string, cols, rows int, env []string, onData func([]byte)) (*PTY, error) {
	command = strings.TrimSpace(command)
	low := strings.ToLower(command)
	if command == "" || low == "powershell" || low == "powershell.exe" || low == "cmd" || low == "cmd.exe" || low == "wsl" || low == "wsl.exe" {
		command = os.Getenv("SHELL")
		if command == "" {
			command = "/bin/sh"
		}
	}
	cmd := exec.Command("/bin/sh", "-c", command)
	if dir != "" {
		cmd.Dir = dir
	}
	if len(env) > 0 {
		cmd.Env = env
	}
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	r, w, err := os.Pipe()
	if err != nil {
		_ = in.Close()
		return nil, err
	}
	cmd.Stdout = w
	cmd.Stderr = w
	if err := cmd.Start(); err != nil {
		_ = in.Close()
		_ = r.Close()
		_ = w.Close()
		return nil, err
	}
	// The child owns the write end now.
	_ = w.Close()
	p := &PTY{cmd: cmd, in: in, out: r, done: make(chan struct{})}
	go func() {
		defer close(p.done)
		defer func() {
			if r := recover(); r != nil {
				LogPanic("core: PTY read loop", r)
			}
		}()
		emit := func(b []byte) {
			if onData == nil {
				return
			}
			defer func() {
				if r := recover(); r != nil {
					LogPanic("core: PTY onData", r)
				}
			}()
			onData(b)
		}
		buf := make([]byte, 32*1024)
		for {
			n, rerr := r.Read(buf)
			if n > 0 {
				chunk := make([]byte, n)
				copy(chunk, buf[:n])
				emit(chunk)
			}
			if rerr != nil {
				if rerr != io.EOF && !errors.Is(rerr, os.ErrClosed) {
					emit([]byte("\r\n[终端会话已结束]\r\n"))
				}
				break
			}
		}
		_ = r.Close()
		_ = cmd.Wait()
	}()
	return p, nil
}

// Done is closed when the shell exits.
func (p *PTY) Done() <-chan struct{} { return p.done }

// Wait blocks until the command exits and returns its exit code.
func (p *PTY) Wait() int {
	if p == nil {
		return -1
	}
	<-p.done
	if p.cmd != nil && p.cmd.ProcessState != nil {
		return p.cmd.ProcessState.ExitCode()
	}
	return -1
}

// Write sends keyboard input to the shell.
func (p *PTY) Write(b []byte) error {
	if len(b) == 0 {
		return nil
	}
	_, err := p.in.Write(b)
	return err
}

// Resize changes the console dimensions. Pipe-backed Unix sessions have no
// pseudo-terminal, so this is a no-op.
func (p *PTY) Resize(cols, rows int) error { return nil }

// Close terminates the shell and releases its pipes.
func (p *PTY) Close() error {
	p.once.Do(func() {
		_ = p.in.Close()
		if p.cmd.Process != nil {
			_ = p.cmd.Process.Kill()
		}
		_ = p.out.Close()
	})
	return nil
}
