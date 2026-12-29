package core

import (
	"errors"
	"testing"
	"time"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

func TestFaultInjectionRollbackReportsJoinedErrors(t *testing.T) {
	m := hal.NewMock()
	m.Profile = 0xA0
	m.GameShift = false

	stepErr := errors.New("write step failed")
	rbErr := errors.New("restore profile failed")

	err := RunWithRollback(m, m.Caps, func() error {
		m.FailSetProfile = rbErr
		return stepErr
	})
	if !errors.Is(err, stepErr) {
		t.Fatalf("expected original step error in %v", err)
	}
	if !errors.Is(err, rbErr) {
		t.Fatalf("expected rollback error in %v", err)
	}
}

func TestFaultInjectionSafeResetAlwaysAttemptsBalanced(t *testing.T) {
	m := hal.NewMock()
	m.Profile = hal.ProfileGMode
	m.GameShift = true
	m.Boosts[0x32] = 100
	m.FailGameShift = errors.New("gameshift stuck")
	m.FailSetBoost = errors.New("boost write failed")

	err := SafeReset(m, m.Caps)
	if err == nil {
		t.Fatal("expected joined error when earlier reset steps fail")
	}
	if m.Profile != m.Caps.BalancedID {
		t.Fatalf("expected Balanced profile 0x%02X even after earlier failures, got 0x%02X", m.Caps.BalancedID, m.Profile)
	}
}

func TestFaultInjectionReadOnlyAndStaleSensors(t *testing.T) {
	m := hal.NewMock()
	m.ReadOnly = true

	if err := SafeReset(m, m.Caps); !errors.Is(err, hal.ErrReadOnly) {
		t.Fatalf("expected ErrReadOnly from SafeReset on read-only backend, got %v", err)
	}

	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	st := NewStaleTracker(DefaultStaleTimeout, func() time.Time { return now })
	filter := NewTempFilter(DefaultMaxTempJump)
	mach := NewMachine()

	if err := mach.Transition(StateCustomBoost); err != nil {
		t.Fatal(err)
	}

	// Simulate repeated invalid readings until stale timeout triggers.
	for i := 0; i < 3; i++ {
		if _, _, err := filter.Push(0); !errors.Is(err, ErrInvalidTemp) {
			t.Fatalf("expected ErrInvalidTemp, got %v", err)
		}
		now = now.Add(2 * time.Second)
	}
	if !st.IsStale() {
		t.Fatal("expected stale sensor after 6s of invalid readings")
	}
	if err := mach.Transition(StateReadOnly); err != nil {
		t.Fatal(err)
	}
	if err := mach.Transition(StateProfile); err == nil {
		t.Fatal("expected read-only machine to block further write states")
	}
}
