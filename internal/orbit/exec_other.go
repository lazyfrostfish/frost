//go:build !windows

package orbit

import "os/exec"

func hideWindow(*exec.Cmd) {}
