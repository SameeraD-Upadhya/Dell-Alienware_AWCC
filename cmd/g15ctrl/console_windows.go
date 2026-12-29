//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

var (
	kernel32DLL              = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleProcessLst = kernel32DLL.NewProc("GetConsoleProcessList")
	procFreeConsole          = kernel32DLL.NewProc("FreeConsole")
)

// detachIfStandaloneConsole detaches from the console when g15ctrl.exe is the
// only attached process (i.e. double-clicked from Windows Explorer rather than
// run inside an existing PowerShell/CMD window).
func detachIfStandaloneConsole() bool {
	var pids [2]uint32
	count, _, _ := procGetConsoleProcessLst.Call(
		uintptr(unsafe.Pointer(&pids[0])),
		uintptr(len(pids)),
	)
	if count == 1 {
		_, _, _ = procFreeConsole.Call()
		return true
	}
	return false
}
