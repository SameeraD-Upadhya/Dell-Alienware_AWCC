//go:build windows

package safety

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"syscall"

	"golang.org/x/sys/windows"
)

// CleanExitEvent wraps a named manual-reset Windows event signaled on clean exit.
type CleanExitEvent struct {
	name   string
	handle windows.Handle
}

func NewCleanExitEvent(name string) (*CleanExitEvent, error) {
	if name == "" {
		name = fmt.Sprintf(`Local\G15CtrlCleanExit-%d`, os.Getpid())
	}
	ptr, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateEvent(nil, 1, 0, ptr)
	if err != nil {
		return nil, err
	}
	return &CleanExitEvent{name: name, handle: h}, nil
}

func (e *CleanExitEvent) Name() string {
	return e.name
}

func (e *CleanExitEvent) Signal() error {
	if e == nil || e.handle == 0 {
		return nil
	}
	return windows.SetEvent(e.handle)
}

func (e *CleanExitEvent) Close() error {
	if e == nil || e.handle == 0 {
		return nil
	}
	err := windows.CloseHandle(e.handle)
	e.handle = 0
	return err
}

// SpawnWatchdog launches a detached watchdog copy of this executable watching parentPID.
func SpawnWatchdog(parentPID int, eventName string) (*exec.Cmd, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(exe, "watchdog", "--pid", strconv.Itoa(parentPID), "--event", eventName)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: windows.CREATE_NO_WINDOW,
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return cmd, nil
}

// WaitParentAndCheckClean blocks until pid exits, then checks whether eventName was signaled.
func WaitParentAndCheckClean(pid int, eventName string) (bool, error) {
	var ev windows.Handle
	if eventName != "" {
		if ptr, err := windows.UTF16PtrFromString(eventName); err == nil {
			if h, err := windows.OpenEvent(windows.SYNCHRONIZE, false, ptr); err == nil {
				ev = h
				defer windows.CloseHandle(ev)
			}
		}
	}

	proc, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		// Parent already exited before watchdog opened handle; check clean event.
		if ev != 0 {
			st, werr := windows.WaitForSingleObject(ev, 0)
			if werr == nil && st == windows.WAIT_OBJECT_0 {
				return true, nil
			}
		}
		return false, nil
	}
	defer windows.CloseHandle(proc)

	if _, err := windows.WaitForSingleObject(proc, windows.INFINITE); err != nil {
		return false, err
	}
	if ev == 0 {
		return false, nil
	}
	st, err := windows.WaitForSingleObject(ev, 0)
	if err != nil {
		return false, err
	}
	return st == windows.WAIT_OBJECT_0, nil
}
