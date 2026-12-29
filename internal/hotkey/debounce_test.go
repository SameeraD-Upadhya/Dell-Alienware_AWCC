package hotkey

import (
	"testing"
	"time"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/core"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

func TestDebounceSingleToggle(t *testing.T) {
	now := time.Date(2026, 12, 29, 11, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	m := hal.NewMock()
	ctrl := NewToggleController(m, m.Caps, core.NewMachine(), core.NewLimiter(clock), NewDebouncer(DefaultDebounceInterval, clock))

	// Burst of 5 rapid key-repeat events within 200ms gives exactly 1 toggle.
	toggles := 0
	for i := 0; i < 5; i++ {
		_, ok, err := ctrl.HandlePress()
		if err != nil {
			t.Fatalf("press %d: %v", i, err)
		}
		if ok {
			toggles++
		}
		now = now.Add(50 * time.Millisecond)
	}
	if toggles != 1 {
		t.Fatalf("expected 1 toggle from repeat burst, got %d", toggles)
	}
	if m.Profile != hal.ProfileGMode || !m.GameShift {
		t.Fatalf("expected G-Mode and GameShift on, got 0x%02X gs=%t", m.Profile, m.GameShift)
	}
}

func TestTwentyPressesGiveTwentyToggles(t *testing.T) {
	now := time.Date(2026, 12, 29, 11, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	m := hal.NewMock()
	m.Profile = 0xA0
	ctrl := NewToggleController(m, m.Caps, core.NewMachine(), core.NewLimiter(clock), NewDebouncer(DefaultDebounceInterval, clock))

	for i := 1; i <= 20; i++ {
		entered, toggled, err := ctrl.HandlePress()
		if err != nil {
			t.Fatalf("press %d: %v", i, err)
		}
		if !toggled {
			t.Fatalf("press %d was unexpectedly ignored", i)
		}
		wantGMode := i%2 == 1
		if entered != wantGMode {
			t.Fatalf("press %d: entered=%t, want %t", i, entered, wantGMode)
		}
		if wantGMode && (m.Profile != hal.ProfileGMode || !m.GameShift) {
			t.Fatalf("press %d: expected G-Mode on, got 0x%02X gs=%t", i, m.Profile, m.GameShift)
		}
		if !wantGMode && (m.Profile != 0xA0 || m.GameShift) {
			t.Fatalf("press %d: expected restored 0xA0 and gs=false, got 0x%02X gs=%t", i, m.Profile, m.GameShift)
		}
		now = now.Add(3 * time.Second)
	}
}
