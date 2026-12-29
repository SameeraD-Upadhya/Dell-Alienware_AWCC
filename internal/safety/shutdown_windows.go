//go:build windows

package safety

import "syscall"

var (
	kernel32                  = syscall.NewLazyDLL("kernel32.dll")
	procSetConsoleCtrlHandler = kernel32.NewProc("SetConsoleCtrlHandler")
)

const (
	ctrlCEvent        = 0
	ctrlBreakEvent    = 1
	ctrlCloseEvent    = 2
	ctrlLogoffEvent   = 5
	ctrlShutdownEvent = 6
)

func registerConsoleCloseHandler(trigger func()) func() {
	cb := syscall.NewCallback(func(ctrlType uint32) uintptr {
		switch ctrlType {
		case ctrlCEvent, ctrlBreakEvent, ctrlCloseEvent, ctrlLogoffEvent, ctrlShutdownEvent:
			trigger()
			return 1
		default:
			return 0
		}
	})
	_, _, _ = procSetConsoleCtrlHandler.Call(cb, 1)
	return func() {
		_, _, _ = procSetConsoleCtrlHandler.Call(cb, 0)
	}
}
