//go:build windows

package safety

import (
	"errors"

	"golang.org/x/sys/windows"
)

const defaultLockName = `Local\G15CtrlInstanceLock`

// InstanceLock holds a named Windows mutex preventing duplicate instances.
type InstanceLock struct {
	handle windows.Handle
}

// AcquireLock acquires a named Windows mutex. If name is empty, defaultLockName is used.
func AcquireLock(name string) (*InstanceLock, error) {
	if name == "" {
		name = defaultLockName
	}
	ptr, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateMutex(nil, false, ptr)
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		if h != 0 {
			_ = windows.CloseHandle(h)
		}
		return nil, ErrAlreadyRunning
	}
	if err != nil {
		return nil, err
	}
	return &InstanceLock{handle: h}, nil
}

func (l *InstanceLock) Release() error {
	if l == nil || l.handle == 0 {
		return nil
	}
	err := windows.CloseHandle(l.handle)
	l.handle = 0
	return err
}
