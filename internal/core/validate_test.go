package core

import (
	"testing"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

func TestClampBoost(t *testing.T) {
	if got := ClampBoost(-10); got != 0 {
		t.Fatalf("ClampBoost(-10) = %d, want 0", got)
	}
	if got := ClampBoost(300); got != 255 {
		t.Fatalf("ClampBoost(300) = %d, want 255", got)
	}
	if got := ClampBoost(128); got != 128 {
		t.Fatalf("ClampBoost(128) = %d, want 128", got)
	}
}

func TestValidateIDs(t *testing.T) {
	// Matches verified Dell G15 5530 probe discovery.
	caps := hal.Capabilities{
		Fans:       []hal.Fan{{ID: 0x32}, {ID: 0x33}},
		Sensors:    []hal.Sensor{{ID: 0x01}, {ID: 0x06}},
		Profiles:   []hal.Profile{{ID: 0xA0}, {ID: 0xA1}, {ID: 0xA5}, {ID: 0xA3}},
		BalancedID: 0xA0,
	}

	for _, id := range []byte{hal.ProfileCustom, hal.ProfileGMode, 0xA0, 0xA1, 0xA5, 0xA3} {
		if err := ValidateProfile(caps, id); err != nil {
			t.Errorf("expected profile 0x%02X valid, got %v", id, err)
		}
	}
	if err := ValidateProfile(caps, 0xFE); err == nil {
		t.Error("expected profile 0xFE invalid")
	}

	if err := ValidateFan(caps, 0x32); err != nil {
		t.Errorf("expected fan 0x32 valid, got %v", err)
	}
	if err := ValidateFan(caps, 0x99); err == nil {
		t.Error("expected fan 0x99 invalid")
	}

	if err := ValidateSensor(caps, 0x06); err != nil {
		t.Errorf("expected sensor 0x06 valid, got %v", err)
	}
	if err := ValidateSensor(caps, 0x99); err == nil {
		t.Error("expected sensor 0x99 invalid")
	}
}
