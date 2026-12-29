//go:build windows

package safety

import (
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	procRegisterClassExW = user32.NewProc("RegisterClassExW")
	procCreateWindowExW  = user32.NewProc("CreateWindowExW")
	procDefWindowProcW   = user32.NewProc("DefWindowProcW")
	procGetMessageW      = user32.NewProc("GetMessageW")
	procTranslateMessage = user32.NewProc("TranslateMessage")
	procDispatchMessageW = user32.NewProc("DispatchMessageW")
	procPostMessageW     = user32.NewProc("PostMessageW")
	procPostQuitMessage  = user32.NewProc("PostQuitMessage")
	procDestroyWindow    = user32.NewProc("DestroyWindow")
	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
)

const (
	wmClose              = 0x0010
	wmDestroy            = 0x0002
	wmPowerBroadcast     = 0x0218
	pbtAPMSuspend        = 0x0004
	pbtAPMResumeSuspend  = 0x0007
	pbtAPMResumeAuto     = 0x0012
	wsOverlapped         = 0x00000000
	powerWindowClassName = "G15CtrlPowerMonitor"
)

type wndClassExW struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type point struct {
	x, y int32
}

type winMsg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      point
}

var (
	powerMu        sync.Mutex
	powerOnSuspend func()
	powerOnResume  func()
)

func powerWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmPowerBroadcast:
		powerMu.Lock()
		sus, res := powerOnSuspend, powerOnResume
		powerMu.Unlock()
		switch wParam {
		case pbtAPMSuspend:
			HandlePowerEvent(PowerSuspend, sus, res)
		case pbtAPMResumeAuto, pbtAPMResumeSuspend:
			HandlePowerEvent(PowerResume, sus, res)
		}
		return 1
	case wmClose:
		_, _, _ = procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		_, _, _ = procPostQuitMessage.Call(0)
		return 0
	default:
		ret, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
		return ret
	}
}

// StartPowerMonitor creates a hidden top-level window on a locked OS thread to
// receive WM_POWERBROADCAST suspend/resume notifications.
func StartPowerMonitor(onSuspend, onResume func()) (func(), error) {
	powerMu.Lock()
	powerOnSuspend = onSuspend
	powerOnResume = onResume
	powerMu.Unlock()

	ready := make(chan struct {
		hwnd uintptr
		err  error
	}, 1)
	done := make(chan struct{})

	go func() {
		defer close(done)
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		hInst, _, _ := procGetModuleHandleW.Call(0)
		className, err := syscall.UTF16PtrFromString(powerWindowClassName)
		if err != nil {
			ready <- struct {
				hwnd uintptr
				err  error
			}{err: err}
			return
		}

		wc := wndClassExW{
			cbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
			lpfnWndProc:   syscall.NewCallback(powerWndProc),
			hInstance:     hInst,
			lpszClassName: className,
		}
		// Ignore ERROR_CLASS_ALREADY_EXISTS if StartPowerMonitor is called more than once.
		_, _, _ = procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

		// Hidden top-level WS_OVERLAPPED window (not HWND_MESSAGE) so broadcasts are delivered.
		hwnd, _, callErr := procCreateWindowExW.Call(
			0,
			uintptr(unsafe.Pointer(className)),
			uintptr(unsafe.Pointer(className)),
			wsOverlapped,
			0, 0, 0, 0,
			0, 0, hInst, 0,
		)
		if hwnd == 0 {
			ready <- struct {
				hwnd uintptr
				err  error
			}{err: callErr}
			return
		}

		ready <- struct {
			hwnd uintptr
			err  error
		}{hwnd: hwnd}

		var m winMsg
		for {
			ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(ret) <= 0 {
				return
			}
			_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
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
			_, _, _ = procPostMessageW.Call(res.hwnd, wmClose, 0, 0)
			<-done
		})
	}, nil
}
