//go:build windows

package hotkey

import (
	"fmt"
	"io"
	"syscall"
	"time"
)

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	procGetAsyncKeyState = user32.NewProc("GetAsyncKeyState")
)

// CaptureKeys polls Windows virtual key states for duration without grabbing input
// and writes each newly pressed VK code (e.g. 0x80 for F17) to out.
func CaptureKeys(out io.Writer, duration time.Duration) error {
	fmt.Fprintf(out, "Listening for key presses for %s (press Fn+F9 now)...\n", duration)
	deadline := time.Now().Add(duration)
	prev := make([]bool, 256)

	for time.Now().Before(deadline) {
		for vk := 0x08; vk <= 0xFE; vk++ {
			ret, _, _ := procGetAsyncKeyState.Call(uintptr(vk))
			down := (ret & 0x8000) != 0
			if down && !prev[vk] {
				fmt.Fprintf(out, "key down: vk=0x%02X (%d)\n", vk, vk)
			}
			prev[vk] = down
		}
		time.Sleep(15 * time.Millisecond)
	}
	fmt.Fprintln(out, "Key capture finished.")
	return nil
}
