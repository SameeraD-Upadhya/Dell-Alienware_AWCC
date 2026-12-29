package safety

import (
	"errors"
	"path/filepath"
	"runtime"
	"testing"
)

func TestInstanceLock(t *testing.T) {
	var target string
	if runtime.GOOS == "windows" {
		target = `Local\G15CtrlTestLock-` + filepath.Base(t.TempDir())
	} else {
		target = filepath.Join(t.TempDir(), "g15ctrl.lock")
	}

	first, err := AcquireLock(target)
	if err != nil {
		t.Fatalf("first AcquireLock: %v", err)
	}

	if second, err := AcquireLock(target); !errors.Is(err, ErrAlreadyRunning) {
		if second != nil {
			_ = second.Release()
		}
		t.Fatalf("expected ErrAlreadyRunning, got %v", err)
	}

	if err := first.Release(); err != nil {
		t.Fatalf("Release: %v", err)
	}

	third, err := AcquireLock(target)
	if err != nil {
		t.Fatalf("re-acquire after Release: %v", err)
	}
	defer third.Release()
}
