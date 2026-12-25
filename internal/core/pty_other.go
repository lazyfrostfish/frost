//go:build !windows

package core

import "errors"

// PTY is unavailable outside Windows in this build.
type PTY struct{}

// StartPTY reports that interactive terminals are only supported on Windows.
func StartPTY(command, dir string, cols, rows int, onData func([]byte)) (*PTY, error) {
	return nil, errors.New("interactive terminal is only available on Windows")
}

func (p *PTY) Done() <-chan struct{}       { return nil }
func (p *PTY) Write(b []byte) error        { return errors.New("no terminal") }
func (p *PTY) Resize(cols, rows int) error { return nil }
func (p *PTY) Close() error                { return nil }
