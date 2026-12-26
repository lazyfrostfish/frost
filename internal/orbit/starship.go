// starship.go wires the starship prompt into Orbit's terminals: it ships the
// embedded config, installs it into the user's app-data directory and hands
// out the init snippet / environment needed for new PTY sessions to pick it
// up.
package orbit

import (
	"embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

//go:embed starship.toml
var configFS embed.FS

// configName is the embedded default config shipped with Orbit.
const configName = "starship.toml"

var (
	mu      sync.Mutex
	baseDir string
)

// base returns the Orbit app-data directory that holds starship.exe and
// starship.toml (created on demand).
func base() string {
	mu.Lock()
	defer mu.Unlock()
	if baseDir != "" {
		return baseDir
	}
	if home, err := os.UserHomeDir(); err == nil {
		baseDir = filepath.Join(home, "AppData", "Local", "Orbit")
	} else {
		baseDir = ".orbit"
	}
	return baseDir
}

// binPath is the bundled starship executable path.
func binPath() string { return filepath.Join(base(), "bin", exeName()) }

// ConfigPath is where Orbit keeps its starship.toml.
func ConfigPath() string { return filepath.Join(base(), configName) }

// exeName adapts to the platform.
func exeName() string {
	if runtime.GOOS == "windows" {
		return "starship.exe"
	}
	return "starship"
}

// Ensure writes the embedded config if missing and reports whether the
// starship binary is available (bundled, next to the Orbit executable, or
// already on PATH). It never fails: prompt beautification is best-effort.
func Ensure() Available {
	dir := base()
	_ = os.MkdirAll(filepath.Join(dir, "bin"), 0o755)

	cfg := ConfigPath()
	if _, err := os.Stat(cfg); err != nil {
		if data, err := configFS.ReadFile(configName); err == nil {
			_ = os.WriteFile(cfg, data, 0o644)
		}
	}

	avail := Available{ConfigPath: cfg}
	if _, err := os.Stat(binPath()); err == nil {
		avail.Bundled = true
		avail.Path = binPath()
	} else if exe, err := exeOnPath(); err == nil && exe != "" {
		avail.OnPath = true
		avail.Path = exe
	}
	return avail
}

// Available describes how starship will be provided to terminals.
type Available struct {
	Bundled    bool   `json:"bundled"`    // binary found in Orbit's app-data dir
	OnPath     bool   `json:"onPath"`     // binary found on PATH
	Path       string `json:"path"`       // resolved executable path ("" = absent)
	ConfigPath string `json:"configPath"` // active starship.toml
}

// Ready reports whether a starship binary was found.
func (a Available) Ready() bool { return a.Path != "" }

// exeOnPath looks for starship next to the Orbit executable, then on PATH.
func exeOnPath() (string, error) {
	if exe, err := os.Executable(); err == nil {
		candidate := filepath.Join(filepath.Dir(exe), exeName())
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}
	return exec.LookPath(exeName())
}

// Env returns the environment variables a PTY should add so that the shell
// picks up Orbit's starship. It returns nil when starship is not available.
func Env() []string {
	avail := Ensure()
	if !avail.Ready() {
		return nil
	}
	return []string{
		"STARSHIP_CONFIG=" + avail.ConfigPath,
		"STARSHIP_SHELL=" + shellKind(""),
	}
}

// PowerShellInit returns a PowerShell snippet that initialises starship for
// an interactive session: dot-sourced via -Command when the PTY starts. It
// returns "" when starship is unavailable.
func PowerShellInit() string {
	avail := Ensure()
	if !avail.Ready() {
		return ""
	}
	return fmt.Sprintf(
		`Invoke-Expression (%s init powershell --print-full-init | Out-String)`,
		escapeArg(avail.Path),
	)
}

// escapeArg quotes a Windows executable path for PowerShell use.
func escapeArg(p string) string {
	if len(p) >= 2 && p[0] == '"' {
		return p
	}
	return `"` + p + `"`
}

// TrimReport is a tiny helper kept for future status reporting.
func TrimReport(s string) string { return strings.TrimSpace(s) }

// shellKind normalises a shell selector into an engine family.
func shellKind(shell string) string {
	switch {
	case shell == "" || shell == "powershell":
		return "powershell"
	case shell == "cmd":
		return "cmd"
	case shell == "wsl":
		return "wsl"
	case strings.HasPrefix(shell, "ssh:"):
		return "ssh"
	default:
		return "bash"
	}
}
