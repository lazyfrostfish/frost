package term

import (
	"os"
	"strings"

	"orbit/internal/orbit"
)

// ShellCommand turns a shell selector into a ConPTY command line. It shares
// orbit's launcher so PowerShell sessions get the starship prompt init.
func ShellCommand(shell string) string {
	return orbit.TerminalCommand(strings.TrimSpace(shell))
}

// ShellEnv is the environment for a PTY session: the process environment
// plus starship's config variables when the prompt binary is available.
func ShellEnv() []string {
	env := append([]string(nil), os.Environ()...)
	return append(env, orbit.Env()...)
}
