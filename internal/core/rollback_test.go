package core

import (
	"errors"
	"testing"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

func TestRunWithRollbackRestoresState(t *testing.T) {
	m := hal.NewMock()
	m.Profile = hal.ProfileCustom
	m.Boosts[0x32] = 60
	m.GameShift = false

	wantErr := errors.New("step failed")
	err := RunWithRollback(m, m.Caps, func() error {
		if err := m.SetProfile(hal.ProfileGMode); err != nil {
			return err
		}
		if err := m.SetBoost(0x32, 200); err != nil {
			return err
		}
		if err := m.ToggleGameShift(); err != nil {
			return err
		}
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected original error, got %v", err)
	}
	if m.Profile != hal.ProfileCustom {
		t.Fatalf("profile not rolled back: 0x%02X", m.Profile)
	}
	if m.Boosts[0x32] != 60 {
		t.Fatalf("boost not rolled back: %d", m.Boosts[0x32])
	}
	if m.GameShift {
		t.Fatal("gameshift not rolled back")
	}
}
