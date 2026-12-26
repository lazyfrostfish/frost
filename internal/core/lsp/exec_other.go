//go:build !windows

package lsp

import "os/exec"

// hideConsoleWindow is a no-op outside Windows.
func hideConsoleWindow(cmd *exec.Cmd) {}
