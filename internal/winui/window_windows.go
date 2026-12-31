//go:build windows

package winui

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"github.com/go-ole/go-ole"
	"github.com/jchv/go-webview2"
)

const (
	dwmwaUseImmersiveDarkMode   = 20
	dwmwaUseImmersiveDarkModeV1 = 19
	swRestore                   = 9
	swpFrameChangedFlags        = 0x0027 // SWP_NOSIZE | SWP_NOMOVE | SWP_NOZORDER | SWP_FRAMECHANGED
	mbOK                        = 0x00000000
	mbIconWarning               = 0x00000030
)

var (
	dwmapiDLL               = syscall.NewLazyDLL("dwmapi.dll")
	procDwmSetWindowAttr    = dwmapiDLL.NewProc("DwmSetWindowAttribute")
	user32DLL               = syscall.NewLazyDLL("user32.dll")
	procShowWindow          = user32DLL.NewProc("ShowWindow")
	procSetForegroundWindow = user32DLL.NewProc("SetForegroundWindow")
	procSetWindowPos        = user32DLL.NewProc("SetWindowPos")
	procMessageBoxW         = user32DLL.NewProc("MessageBoxW")
)

// Window hosts the G15Ctrl UI inside a native Win32 WebView2 desktop window.
// Closing the window destroys only the WebView2 instance so the tray applet
// stays lightweight (~10 MB) while keeping hotkeys and thermal safety active.
type Window struct {
	mu             sync.Mutex
	open           bool
	closeRequested bool
	hwnd           uintptr
	wv             webview2.WebView
	title          string
	width          uint
	height         uint
	minW           int
	minH           int
	closing        chan struct{}
}

// NewWindow creates a reusable controller for the native G15Ctrl window.
func NewWindow(title string, width, height uint, minW, minH int) *Window {
	return &Window{
		title:  title,
		width:  width,
		height: height,
		minW:   minW,
		minH:   minH,
	}
}

// Open opens url in a native WebView2 window, or brings the existing window to
// the foreground if already open. onClosed runs when the window exits.
func (win *Window) Open(url string, onClosed func()) bool {
	win.mu.Lock()
	if win.open {
		hwnd := win.hwnd
		win.mu.Unlock()
		if hwnd != 0 {
			_, _, _ = procShowWindow.Call(hwnd, swRestore)
			_, _, _ = procSetForegroundWindow.Call(hwnd)
		}
		return false
	}
	win.open = true
	win.closeRequested = false
	done := make(chan struct{})
	win.closing = done
	win.mu.Unlock()

	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		if err := ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED); err == nil {
			defer ole.CoUninitialize()
		} else {
			var oleErr *ole.OleError
			if errors.As(err, &oleErr) && uint32(oleErr.Code()) == 0x00000001 {
				defer ole.CoUninitialize()
			}
		}
		defer func() {
			win.mu.Lock()
			win.open = false
			win.closeRequested = false
			win.hwnd = 0
			win.wv = nil
			win.closing = nil
			win.mu.Unlock()
			close(done)
			if onClosed != nil {
				onClosed()
			}
		}()

		dataDir := webviewDataDir()
		_ = os.MkdirAll(dataDir, 0o700)

		w := webview2.NewWithOptions(webview2.WebViewOptions{
			Debug:     false,
			AutoFocus: true,
			DataPath:  dataDir,
			WindowOptions: webview2.WindowOptions{
				Title:  win.title,
				Width:  win.width,
				Height: win.height,
				IconId: 1,
				Center: true,
			},
		})
		if w == nil {
			showMessageBox(win.title, "Microsoft Edge WebView2 Runtime is required to open the G15Ctrl window.\n\nPlease install the Evergreen WebView2 Runtime from Microsoft, or use the G15Ctrl system tray / CLI commands.")
			return
		}

		hwnd := uintptr(w.Window())
		enableDarkTitleBar(hwnd)
		if win.minW > 0 && win.minH > 0 {
			w.SetSize(win.minW, win.minH, webview2.HintMin)
		}

		win.mu.Lock()
		win.hwnd = hwnd
		win.wv = w
		shouldClose := win.closeRequested
		win.mu.Unlock()

		if shouldClose {
			w.Destroy()
			return
		}

		w.Navigate(url)
		w.Run()
	}()
	return true
}

// IsOpen reports whether the native window is currently active.
func (win *Window) IsOpen() bool {
	win.mu.Lock()
	defer win.mu.Unlock()
	return win.open
}

// Close closes the native window if open (posts WM_CLOSE to the window HWND).
func (win *Window) Close() {
	win.mu.Lock()
	win.closeRequested = true
	w := win.wv
	done := win.closing
	win.mu.Unlock()
	if w != nil {
		w.Destroy()
	}
	if done != nil {
		<-done
	}
}

func enableDarkTitleBar(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	enabled := int32(1)
	r, _, _ := procDwmSetWindowAttr.Call(
		hwnd,
		dwmwaUseImmersiveDarkMode,
		uintptr(unsafe.Pointer(&enabled)),
		unsafe.Sizeof(enabled),
	)
	if r != 0 {
		_, _, _ = procDwmSetWindowAttr.Call(
			hwnd,
			dwmwaUseImmersiveDarkModeV1,
			uintptr(unsafe.Pointer(&enabled)),
			unsafe.Sizeof(enabled),
		)
	}
	_, _, _ = procSetWindowPos.Call(hwnd, 0, 0, 0, 0, 0, swpFrameChangedFlags)
}

func showMessageBox(title, body string) {
	tPtr, _ := syscall.UTF16PtrFromString(title)
	bPtr, _ := syscall.UTF16PtrFromString(body)
	_, _, _ = procMessageBoxW.Call(0, uintptr(unsafe.Pointer(bPtr)), uintptr(unsafe.Pointer(tPtr)), mbOK|mbIconWarning)
}

func webviewDataDir() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base = os.TempDir()
	}
	return filepath.Join(base, "G15Ctrl", "WebView2")
}
