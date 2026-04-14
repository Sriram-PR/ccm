//go:build windows

package cmd

import (
	"syscall"
	"unsafe"
)

var (
	kernel32                   = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleProcessList  = kernel32.NewProc("GetConsoleProcessList")
)

// isDoubleClicked detects if the process was launched by double-clicking
// in Explorer rather than from an existing terminal. When double-clicked,
// Windows allocates a new console with only this process attached.
func isDoubleClicked() bool {
	var pids [2]uint32
	r, _, _ := procGetConsoleProcessList.Call(
		uintptr(unsafe.Pointer(&pids[0])),
		2,
	)
	return r <= 1
}
