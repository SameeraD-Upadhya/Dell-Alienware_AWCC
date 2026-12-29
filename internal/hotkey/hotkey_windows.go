//go:build windows

package hotkey

import (
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

var (
	kernel32               = syscall.NewLazyDLL("kernel32.dll")
	procGetCurrentThreadID = kernel32.NewProc("GetCurrentThreadId")
	procRegisterHotKey     = user32.NewProc("RegisterHotKey")
	procUnregisterHotKey   = user32.NewProc("UnregisterHotKey")
	procGetMessageW        = user32.NewProc("GetMessageW")
	procPostThreadMessageW = user32.NewProc("PostThreadMessageW")
)

const (
	hotkeyID    = 1
	modNoRepeat = 0x4000
	wmHotkey    = 0x0312
	wmQuit      = 0x0012
)

type winPoint struct {
	x, y int32
}

type winMsg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      winPoint
}

// ListenWindows registers a global hotkey for vk (e.g. 0x80 for F17) with
// MOD_NOREPEAT on a dedicated locked OS thread and calls onPress on each WM_HOTKEY.
func ListenWindows(vk uint32, onPress func()) (func(), error) {
	if vk == 0 {
		vk = DefaultWindowsVK
	}
	ready := make(chan struct {
		tid uint32
		err error
	}, 1)
	done := make(chan struct{})

	go func() {
		defer close(done)
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		tidRaw, _, _ := procGetCurrentThreadID.Call()
		tid := uint32(tidRaw)

		ret, _, callErr := procRegisterHotKey.Call(0, hotkeyID, modNoRepeat, uintptr(vk))
		if ret == 0 {
			ready <- struct {
				tid uint32
				err error
			}{err: fmt.Errorf("failed to register hotkey vk=0x%02X (another program may own it): %w", vk, callErr)}
			return
		}
		defer procUnregisterHotKey.Call(0, hotkeyID)

		ready <- struct {
			tid uint32
			err error
		}{tid: tid}

		var m winMsg
		for {
			r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(r) <= 0 {
				return
			}
			if m.message == wmHotkey && onPress != nil {
				onPress()
			}
		}
	}()

	res := <-ready
	if res.err != nil {
		<-done
		return nil, res.err
	}

	var stopOnce sync.Once
	return func() {
		stopOnce.Do(func() {
			_, _, _ = procPostThreadMessageW.Call(uintptr(res.tid), wmQuit, 0, 0)
			<-done
		})
	}, nil
}
