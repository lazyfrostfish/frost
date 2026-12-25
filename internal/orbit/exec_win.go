//go:build windows

package orbit

import (
	"os/exec"
	"syscall"
)

// hideWindow keeps console programs started by Orbit (cmd, git, go, …) from
// flashing a black console window: the process gets no console at all.
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}
