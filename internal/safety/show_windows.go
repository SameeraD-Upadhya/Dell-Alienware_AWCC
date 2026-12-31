//go:build windows

package safety

import (
	"sync"

	"golang.org/x/sys/windows"
)

const showWindowEventName = `Local\G15CtrlShowWindow`

// SignalShowWindow notifies an already-running G15Ctrl instance to focus or
// reopen its native desktop window. Returns true if an instance was signaled.
func SignalShowWindow() bool {
	ptr, err := windows.UTF16PtrFromString(showWindowEventName)
	if err != nil {
		return false
	}
	h, err := windows.OpenEvent(windows.EVENT_MODIFY_STATE, false, ptr)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	return windows.SetEvent(h) == nil
}

// WatchShowWindow creates the named auto-reset event and invokes onShow every
// time another G15Ctrl launch signals it.
func WatchShowWindow(onShow func()) (func(), error) {
	ptr, err := windows.UTF16PtrFromString(showWindowEventName)
	if err != nil {
		return nil, err
	}
	showEv, err := windows.CreateEvent(nil, 0, 0, ptr)
	if err != nil {
		return nil, err
	}
	stopEv, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		_ = windows.CloseHandle(showEv)
		return nil, err
	}

	var once sync.Once
	done := make(chan struct{})
	go func() {
		defer close(done)
		handles := []windows.Handle{showEv, stopEv}
		for {
			rc, err := windows.WaitForMultipleObjects(handles, false, windows.INFINITE)
			if err != nil || rc == windows.WAIT_OBJECT_0+1 {
				return
			}
			if rc == windows.WAIT_OBJECT_0 && onShow != nil {
				go onShow()
			}
		}
	}()

	return func() {
		once.Do(func() {
			_ = windows.SetEvent(stopEv)
			<-done
			_ = windows.CloseHandle(showEv)
			_ = windows.CloseHandle(stopEv)
		})
	}, nil
}
