package safety

import (
	"errors"
	"testing"
)

func TestRunWatchdogCleanExit(t *testing.T) {
	var crashed bool
	err := RunWatchdog(
		func() error { return nil },
		func() bool { return true },
		func() error { crashed = true; return nil },
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if crashed {
		t.Fatal("onCrash must not run on clean exit")
	}
}

func TestRunWatchdogCrashAndWaitError(t *testing.T) {
	var calls int
	if err := RunWatchdog(
		func() error { return nil },
		func() bool { return false },
		func() error { calls++; return nil },
	); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected 1 onCrash call, got %d", calls)
	}

	if err := RunWatchdog(
		func() error { return errors.New("wait failed") },
		func() bool { return true },
		func() error { calls++; return nil },
	); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if calls != 2 {
		t.Fatalf("expected onCrash when wait fails, got %d calls", calls)
	}
}
