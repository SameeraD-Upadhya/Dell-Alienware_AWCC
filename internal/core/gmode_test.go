package core

import (
	"errors"
	"testing"
	"time"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

func TestGModeEnterAndExit(t *testing.T) {
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	lim := NewLimiter(func() time.Time { return now })
	m := hal.NewMock()
	m.Profile = 0xA0
	m.GameShift = false

	saved, err := EnterGMode(m, m.Caps, lim, false)
	if err != nil {
		t.Fatalf("EnterGMode: %v", err)
	}
	if m.Profile != hal.ProfileGMode || !m.GameShift {
		t.Fatalf("expected G-Mode and GameShift on, got profile=0x%02X gs=%t", m.Profile, m.GameShift)
	}

	// Cooldown blocks immediate exit unless bypassed.
	if err := ExitGMode(m, m.Caps, saved, lim, false); err == nil {
		t.Fatal("expected cooldown error")
	}

	now = now.Add(3 * time.Second)
	if err := ExitGMode(m, m.Caps, saved, lim, false); err != nil {
		t.Fatalf("ExitGMode: %v", err)
	}
	if m.Profile != 0xA0 || m.GameShift {
		t.Fatalf("expected restored profile 0xA0 and GameShift off, got profile=0x%02X gs=%t", m.Profile, m.GameShift)
	}
}

func TestGModeEnterDoesNotDoubleToggle(t *testing.T) {
	m := hal.NewMock()
	m.Profile = 0xA0
	m.GameShift = true

	if _, err := EnterGMode(m, m.Caps, nil, true); err != nil {
		t.Fatalf("EnterGMode: %v", err)
	}
	if !m.GameShift {
		t.Fatal("expected GameShift to stay true when already on")
	}
}

func TestGModeEnterRollbackOnFailure(t *testing.T) {
	m := hal.NewMock()
	m.Profile = 0xA1
	m.GameShift = false
	m.FailGameShift = errors.New("toggle failed")

	if _, err := EnterGMode(m, m.Caps, nil, true); err == nil {
		t.Fatal("expected error when GameShift toggle fails")
	}
	if m.Profile != 0xA1 || m.GameShift {
		t.Fatalf("expected rollback to 0xA1 and gs=false, got 0x%02X gs=%t", m.Profile, m.GameShift)
	}
}
