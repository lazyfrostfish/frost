//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

var (
	kernel32                  = syscall.NewLazyDLL("kernel32.dll")
	user32                    = syscall.NewLazyDLL("user32.dll")
	procGetConsoleWindow      = kernel32.NewProc("GetConsoleWindow")
	procGetConsoleProcessList = kernel32.NewProc("GetConsoleProcessList")
	procFreeConsole           = kernel32.NewProc("FreeConsole")
	procShowWindow            = user32.NewProc("ShowWindow")
)

// hideOwnConsole removes the black console window Windows creates for a
// console-subsystem Go binary launched from Explorer. When Orbit inherits an
// existing terminal (started from cmd/PowerShell) the console belongs to the
// caller too, so it is left alone.
func hideOwnConsole() {
	hwnd, _, _ := procGetConsoleWindow.Call()
	if hwnd == 0 {
		return
	}
	var ids [4]uint32
	n, _, _ := procGetConsoleProcessList.Call(uintptr(unsafe.Pointer(&ids[0])), uintptr(len(ids)))
	if n == 1 {
		// SW_HIDE = 0
		_, _, _ = procShowWindow.Call(hwnd, 0)
		_, _, _ = procFreeConsole.Call()
	}
}
