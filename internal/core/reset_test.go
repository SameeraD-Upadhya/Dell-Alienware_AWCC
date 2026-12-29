package core

import (
	"testing"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

func TestSafeReset(t *testing.T) {
	m := hal.NewMock()
	m.Profile = hal.ProfileGMode
	m.GameShift = true
	m.Boosts[0x32] = 150
	m.Boosts[0x33] = 80

	if err := SafeReset(m, m.Caps); err != nil {
		t.Fatalf("SafeReset: %v", err)
	}
	if m.GameShift {
		t.Fatal("expected GameShift off")
	}
	if m.Boosts[0x32] != 0 || m.Boosts[0x33] != 0 {
		t.Fatalf("expected boosts cleared, got %+v", m.Boosts)
	}
	if m.Profile != m.Caps.BalancedID {
		t.Fatalf("expected Balanced profile 0x%02X, got 0x%02X", m.Caps.BalancedID, m.Profile)
	}
}

func TestSafeResetBoostUnsupportedNonFatal(t *testing.T) {
	m := hal.NewMock()
	m.Profile = hal.ProfileGMode
	m.GameShift = true
	m.FailSetBoost = hal.ErrUnsupported

	if err := SafeReset(m, m.Caps); err != nil {
		t.Fatalf("expected nil error when SetBoost returns ErrUnsupported, got %v", err)
	}
	if m.Profile != m.Caps.BalancedID || m.GameShift {
		t.Fatalf("expected Balanced and GameShift off, got profile=0x%02X gs=%t", m.Profile, m.GameShift)
	}
}
