//go:build windows

package core

import (
	"io"
	"strings"

	"github.com/UserExistsError/conpty"
)

// PTY is a Windows ConPTY session running an interactive shell.
type PTY struct {
	c    *conpty.ConPty
	done chan struct{}
}

// StartPTY launches command in a pseudo console of the given size. Every chunk
// of terminal output is passed to onData until the session ends.
func StartPTY(command string, dir string, cols, rows int, onData func([]byte)) (*PTY, error) {
	if strings.TrimSpace(command) == "" {
		command = "powershell.exe -NoLogo -NoProfile"
	}
	if cols < 20 {
		cols = 120
	}
	if rows < 5 {
		rows = 30
	}
	opts := []conpty.ConPtyOption{conpty.ConPtyDimensions(cols, rows)}
	if dir != "" {
		opts = append(opts, conpty.ConPtyWorkDir(dir))
	}
	c, err := conpty.Start(command, opts...)
	if err != nil {
		return nil, err
	}
	p := &PTY{c: c, done: make(chan struct{})}
	go p.readLoop(onData)
	return p, nil
}

func (p *PTY) readLoop(onData func([]byte)) {
	defer close(p.done)
	buf := make([]byte, 32*1024)
	for {
		n, err := p.c.Read(buf)
		if n > 0 {
			chunk := make([]byte, n)
			copy(chunk, buf[:n])
			onData(chunk)
		}
		if err != nil {
			if err != io.EOF && err != io.ErrClosedPipe {
				onData([]byte("\r\n[终端会话已结束]\r\n"))
			}
			return
		}
	}
}

// Done is closed when the shell exits.
func (p *PTY) Done() <-chan struct{} { return p.done }

// Write sends keyboard input to the shell.
func (p *PTY) Write(b []byte) error {
	if len(b) == 0 {
		return nil
	}
	_, err := p.c.Write(b)
	return err
}

// Resize changes the pseudo console dimensions.
func (p *PTY) Resize(cols, rows int) error {
	if cols < 2 || rows < 2 {
		return nil
	}
	return p.c.Resize(cols, rows)
}

// Close terminates the shell and releases the console.
func (p *PTY) Close() error {
	select {
	case <-p.done:
	default:
	}
	return p.c.Close()
}
