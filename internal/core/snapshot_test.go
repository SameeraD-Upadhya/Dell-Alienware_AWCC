package core

import (
	"testing"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

func TestCaptureSnapshot(t *testing.T) {
	m := hal.NewMock()
	m.Profile = 0xA1
	m.Boosts[0x32] = 40
	m.Boosts[0x33] = 80
	m.GameShift = true

	snap, err := CaptureSnapshot(m, m.Caps)
	if err != nil {
		t.Fatalf("CaptureSnapshot: %v", err)
	}
	if snap.ProfileID != 0xA1 || !snap.GameShift {
		t.Fatalf("unexpected snapshot: %+v", snap)
	}
	if snap.Boosts[0x32] != 40 || snap.Boosts[0x33] != 80 {
		t.Fatalf("unexpected boosts: %+v", snap.Boosts)
	}
}
