//go:build linux

package safety

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
)

const defaultLockPath = "/run/g15ctrl/g15ctrl.lock"

// InstanceLock holds an exclusive non-blocking flock preventing duplicate instances.
type InstanceLock struct {
	file *os.File
}

// AcquireLock acquires an exclusive flock on path. If path is empty, defaultLockPath is used.
func AcquireLock(path string) (*InstanceLock, error) {
	if path == "" {
		path = defaultLockPath
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
			return nil, ErrAlreadyRunning
		}
		return nil, err
	}
	return &InstanceLock{file: f}, nil
}

func (l *InstanceLock) Release() error {
	if l == nil || l.file == nil {
		return nil
	}
	_ = syscall.Flock(int(l.file.Fd()), syscall.LOCK_UN)
	err := l.file.Close()
	l.file = nil
	return err
}
