//go:build !windows

package orbit

import "os/exec"

func hideWindow(*exec.Cmd) {}

// killProcessTree stops cmd and its process group.
func killProcessTree(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	_ = cmd.Process.Kill()
}
