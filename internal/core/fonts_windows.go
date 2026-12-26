//go:build windows

// fonts.go installs the bundled JetBrainsMono Nerd Font per-user so that
// terminals and the native UI can render prompt glyphs (, , ) without
// requiring a system-wide font install.
package core

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

var (
	modgdi32  = syscall.NewLazyDLL("gdi32.dll")
	procAddFR = modgdi32.NewProc("AddFontResourceExW")
)

// frPrivate/frNotEnum mark a font as private to the loading process
// (FR_PRIVATE=0x10, FR_NOT_ENUM=0x20). Private fonts need no admin rights
// and no reboot, but only the loading process sees them. We copy to
// %LOCALAPPDATA%\Microsoft\Fonts for persistence and register per-session.
const (
	frPrivate = 0x10
	frNotEnum = 0x20
)

// FontFile is one embedded font resource.
type FontFile struct {
	Name string // file name, e.g. JetBrainsMonoNerdFont-Regular.ttf
	Data []byte
}

// InstallUserFont writes data under the per-user font directory and loads it
// for the current session. It returns the file path and a nil error on
// success. Already-installed fonts are overwritten in place.
func InstallUserFont(name string, data []byte) (string, error) {
	dir, err := userFontDir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", err
	}
	if err := loadFontResource(path); err != nil {
		return path, fmt.Errorf("font installed but not loaded for this session: %w", err)
	}
	return path, nil
}

// userFontDir returns %LOCALAPPDATA%\Microsoft\Fonts, the standard per-user
// font location on Windows 10 1809+.
func userFontDir() (string, error) {
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		local = filepath.Join(home, "AppData", "Local")
	}
	return filepath.Join(local, "Microsoft", "Fonts"), nil
}

// loadFontResource asks gdi32 to make the font file available.
func loadFontResource(path string) error {
	p16, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	// FL_PRIVATE scope: font is visible to this process only.
	r, _, _ := procAddFR.Call(
		uintptr(unsafe.Pointer(p16)),
		uintptr(frPrivate|frNotEnum),
		0,
	)
	if r == 0 {
		return fmt.Errorf("AddFontResourceExW failed for %s", path)
	}
	return nil
}
