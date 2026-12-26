//go:build windows

package orbit

import (
	"os/exec"
	"strconv"
	"syscall"
)

// hideWindow keeps console programs started by Orbit (cmd, git, go, …) from
// flashing a black console window: the process gets no console at all.
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}

// killProcessTree stops cmd and every child it spawned. cmd.exe /C wrappers
// (go run, npm, cargo) otherwise leave the grandchild running after the
// wrapper is cancelled, which kept the run panel stuck on "running".
func killProcessTree(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	kill := exec.Command("taskkill", "/PID", strconv.Itoa(cmd.Process.Pid), "/T", "/F")
	hideWindow(kill)
	_ = kill.Run()
	_ = cmd.Process.Kill()
}
