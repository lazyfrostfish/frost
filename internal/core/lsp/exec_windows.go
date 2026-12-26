//go:build windows

package lsp

import (
	"os/exec"
	"syscall"
)

// hideConsoleWindow prevents the language-server process from flashing a
// console window when spawned from a GUI app on Windows.
func hideConsoleWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}
}
