//go:build linux

package hotkey

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"time"
)

const (
	evKey            uint16 = 1
	inputEventSize64 int    = 24
)

// CaptureKeys opens /dev/input/event* non-exclusively (no EVIOCGRAB) and prints
// key press codes (e.g. KEY_PERFORMANCE = 701) for duration.
func CaptureKeys(out io.Writer, duration time.Duration) error {
	paths, err := filepath.Glob("/dev/input/event*")
	if err != nil {
		return err
	}
	if len(paths) == 0 {
		return fmt.Errorf("no /dev/input/event* devices found")
	}

	fmt.Fprintf(out, "Listening on %d input devices for %s (press Fn+F9 now)...\n", len(paths), duration)
	deadline := time.Now().Add(duration)
	var mu sync.Mutex
	var wg sync.WaitGroup
	opened := 0

	for _, p := range paths {
		f, err := os.OpenFile(p, os.O_RDONLY|syscall.O_NONBLOCK, 0)
		if err != nil {
			continue
		}
		opened++
		wg.Add(1)
		go func(name string, f *os.File) {
			defer wg.Done()
			defer f.Close()
			buf := make([]byte, inputEventSize64)
			for time.Now().Before(deadline) {
				n, err := f.Read(buf)
				if err != nil || n != inputEventSize64 {
					time.Sleep(15 * time.Millisecond)
					continue
				}
				evType := binary.LittleEndian.Uint16(buf[16:18])
				code := binary.LittleEndian.Uint16(buf[18:20])
				val := int32(binary.LittleEndian.Uint32(buf[20:24]))
				if evType == evKey && val == 1 {
					mu.Lock()
					fmt.Fprintf(out, "key down: device=%s code=%d\n", name, code)
					mu.Unlock()
				}
			}
		}(filepath.Base(p), f)
	}

	if opened == 0 {
		return fmt.Errorf("could not open any /dev/input/event* device (run as root or input group)")
	}
	wg.Wait()
	fmt.Fprintln(out, "Key capture finished.")
	return nil
}
