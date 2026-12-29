//go:build linux

package hotkey

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"time"
)

// ListenLinux opens /dev/input/event* non-exclusively (no EVIOCGRAB) and calls
// onPress on key-down (value == 1) for the given evdev code, ignoring repeats (2)
// and releases (0).
func ListenLinux(code uint16, onPress func()) (func(), error) {
	if code == 0 {
		code = DefaultLinuxCode
	}
	paths, err := filepath.Glob("/dev/input/event*")
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("no /dev/input/event* devices found")
	}

	done := make(chan struct{})
	var wg sync.WaitGroup
	opened := 0

	for _, p := range paths {
		f, err := os.OpenFile(p, os.O_RDONLY|syscall.O_NONBLOCK, 0)
		if err != nil {
			continue
		}
		opened++
		wg.Add(1)
		go func(f *os.File) {
			defer wg.Done()
			defer f.Close()
			buf := make([]byte, inputEventSize64)
			for {
				select {
				case <-done:
					return
				default:
				}
				n, err := f.Read(buf)
				if err != nil || n != inputEventSize64 {
					time.Sleep(15 * time.Millisecond)
					continue
				}
				evType := binary.LittleEndian.Uint16(buf[16:18])
				evCode := binary.LittleEndian.Uint16(buf[18:20])
				val := int32(binary.LittleEndian.Uint32(buf[20:24]))
				if evType == evKey && evCode == code && val == 1 && onPress != nil {
					onPress()
				}
			}
		}(f)
	}

	if opened == 0 {
		return nil, fmt.Errorf("could not open any /dev/input/event* device (run as root or input group)")
	}

	var stopOnce sync.Once
	return func() {
		stopOnce.Do(func() {
			close(done)
			wg.Wait()
		})
	}, nil
}
