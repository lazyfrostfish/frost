//go:build windows

package lsp

import (
	"strings"
	"syscall"
	"unsafe"
)

// expandShortPath resolves 8.3 path components to their long form via
// GetLongPathNameW. Failures return the input unchanged.
func expandShortPath(p string) string {
	if !strings.Contains(p, "~") {
		return p
	}
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	proc := kernel32.NewProc("GetLongPathNameW")
	p16, err := syscall.UTF16PtrFromString(p)
	if err != nil {
		return p
	}
	buf := make([]uint16, 32768)
	n, _, _ := proc.Call(uintptr(unsafe.Pointer(p16)), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 || n > uintptr(len(buf)) {
		return p
	}
	return syscall.UTF16ToString(buf[:n])
}
