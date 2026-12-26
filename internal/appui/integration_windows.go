//go:build windows

package appui

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/windows/registry"
)

var integrationExtensions = []string{
	".go", ".rs", ".py", ".pyw", ".ts", ".tsx", ".js", ".jsx", ".mjs", ".cjs", ".json", ".jsonc",
	".md", ".markdown", ".txt", ".c", ".h", ".cpp", ".cc", ".cxx", ".hpp", ".hh", ".java", ".kt", ".kts",
	".cs", ".fs", ".html", ".htm", ".css", ".scss", ".less", ".yaml", ".yml", ".toml", ".xml",
	".sql", ".sh", ".bash", ".ps1", ".rb", ".php", ".lua", ".dart", ".swift", ".zig", ".ex", ".exs",
	".hs", ".jl", ".r", ".scala", ".d", ".nix", ".tex", ".proto", ".graphql", ".vue", ".svelte", ".astro",
}

const orbitProgID = "Orbit.SourceFile"

// integrationExe returns the running Orbit executable used in shell commands.
func integrationExe() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		return resolved, nil
	}
	return exe, nil
}

func setRegString(root registry.Key, path, name, value string) error {
	k, _, err := registry.CreateKey(root, path, registry.WRITE)
	if err != nil {
		return err
	}
	defer k.Close()
	return k.SetStringValue(name, value)
}

func deleteRegTree(root registry.Key, path string) error {
	k, err := registry.OpenKey(root, path, registry.ENUMERATE_SUB_KEYS|registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		return err
	}
	subs, _ := k.ReadSubKeyNames(-1)
	_ = k.Close()
	for _, sub := range subs {
		if err := deleteRegTree(root, path+`\`+sub); err != nil {
			return err
		}
	}
	if err := registry.DeleteKey(root, path); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	return nil
}

func installExplorerMenu() error {
	exe, err := integrationExe()
	if err != nil {
		return err
	}
	cmd := `"` + exe + `" "%1"`
	if err := setRegString(registry.CURRENT_USER, `Software\Classes\*\shell\Orbit`, "", "用 Orbit 打开"); err != nil {
		return err
	}
	if err := setRegString(registry.CURRENT_USER, `Software\Classes\*\shell\Orbit`, "Icon", exe+",0"); err != nil {
		return err
	}
	if err := setRegString(registry.CURRENT_USER, `Software\Classes\*\shell\Orbit\command`, "", cmd); err != nil {
		return err
	}
	if err := setRegString(registry.CURRENT_USER, `Software\Classes\Directory\shell\Orbit`, "", "用 Orbit 打开"); err != nil {
		return err
	}
	if err := setRegString(registry.CURRENT_USER, `Software\Classes\Directory\shell\Orbit`, "Icon", exe+",0"); err != nil {
		return err
	}
	if err := setRegString(registry.CURRENT_USER, `Software\Classes\Directory\shell\Orbit\command`, "", `"`+exe+`" "%V"`); err != nil {
		return err
	}
	// Open With list entry (Applications\orbit.exe).
	if err := setRegString(registry.CURRENT_USER, `Software\Classes\Applications\orbit.exe`, "FriendlyAppName", "Orbit"); err != nil {
		return err
	}
	return setRegString(registry.CURRENT_USER, `Software\Classes\Applications\orbit.exe\shell\open\command`, "", cmd)
}

func removeExplorerMenu() error {
	var firstErr error
	for _, p := range []string{
		`Software\Classes\*\shell\Orbit`,
		`Software\Classes\Directory\shell\Orbit`,
		`Software\Classes\Applications\orbit.exe`,
	} {
		if err := deleteRegTree(registry.CURRENT_USER, p); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if firstErr != nil && !errors.Is(firstErr, registry.ErrNotExist) {
		return firstErr
	}
	return nil
}

func explorerMenuInstalled() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Classes\*\shell\Orbit\command`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	v, _, err := k.GetStringValue("")
	return err == nil && v != ""
}

func installFileAssociations() error {
	exe, err := integrationExe()
	if err != nil {
		return err
	}
	if err := setRegString(registry.CURRENT_USER, `Software\Classes\`+orbitProgID, "", "Orbit Source File"); err != nil {
		return err
	}
	if err := setRegString(registry.CURRENT_USER, `Software\Classes\`+orbitProgID+`\DefaultIcon`, "", exe+",0"); err != nil {
		return err
	}
	if err := setRegString(registry.CURRENT_USER, `Software\Classes\`+orbitProgID+`\shell\open\command`, "", `"`+exe+`" "%1"`); err != nil {
		return err
	}
	if err := setRegString(registry.CURRENT_USER, `Software\Classes\Applications\orbit.exe`, "FriendlyAppName", "Orbit"); err != nil {
		return err
	}
	if err := setRegString(registry.CURRENT_USER, `Software\Classes\Applications\orbit.exe\shell\open\command`, "", `"`+exe+`" "%1"`); err != nil {
		return err
	}
	for _, ext := range integrationExtensions {
		key := `Software\Classes\` + ext + `\OpenWithProgids`
		if err := setRegString(registry.CURRENT_USER, key, orbitProgID, ""); err != nil {
			return err
		}
	}
	_ = setRegString(registry.CURRENT_USER, `Software\RegisteredApplications`, "Orbit", `Software\Orbit\Capabilities`)
	_ = setRegString(registry.CURRENT_USER, `Software\Orbit\Capabilities`, "ApplicationName", "Orbit")
	_ = setRegString(registry.CURRENT_USER, `Software\Orbit\Capabilities`, "ApplicationDescription", "Orbit 原生 IDE")
	_ = setRegString(registry.CURRENT_USER, `Software\Orbit\Capabilities`, "ApplicationIcon", exe+",0")
	return nil
}

func removeFileAssociations() error {
	var firstErr error
	for _, ext := range integrationExtensions {
		key := `Software\Classes\` + ext + `\OpenWithProgids`
		k, err := registry.OpenKey(registry.CURRENT_USER, key, registry.SET_VALUE)
		if err != nil {
			continue
		}
		err = k.DeleteValue(orbitProgID)
		_ = k.Close()
		if err != nil && firstErr == nil && !errors.Is(err, registry.ErrNotExist) {
			firstErr = err
		}
	}
	for _, p := range []string{`Software\Classes\` + orbitProgID, `Software\Classes\Applications\orbit.exe`, `Software\Orbit\Capabilities`} {
		if err := deleteRegTree(registry.CURRENT_USER, p); err != nil && firstErr == nil && !errors.Is(err, registry.ErrNotExist) {
			firstErr = err
		}
	}
	if k, err := registry.OpenKey(registry.CURRENT_USER, `Software\RegisteredApplications`, registry.SET_VALUE); err == nil {
		_ = k.DeleteValue("Orbit")
		_ = k.Close()
	}
	return firstErr
}

func fileAssociationsInstalled() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Classes\`+orbitProgID+`\shell\open\command`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	v, _, err := k.GetStringValue("")
	return err == nil && v != ""
}

func openSystemDefaultApps() error {
	cmd := exec.Command("cmd.exe", "/C", "start", "", "ms-settings:defaultapps")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	return cmd.Start()
}
