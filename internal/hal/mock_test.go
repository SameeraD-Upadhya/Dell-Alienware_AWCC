package hal

import (
	"errors"
	"testing"
)

func TestMockReadWrite(t *testing.T) {
	m := NewMock()

	caps, err := m.Discover()
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	if len(caps.Fans) != 2 || len(caps.Sensors) != 2 {
		t.Fatalf("unexpected caps: %+v", caps)
	}

	temp, err := m.ReadTemp(0x01)
	if err != nil || temp != 45 {
		t.Fatalf("ReadTemp = (%d, %v), want (45, nil)", temp, err)
	}
	if _, err := m.ReadTemp(0xFF); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	if err := m.SetProfile(ProfileCustom); err != nil {
		t.Fatalf("SetProfile: %v", err)
	}
	if p, _ := m.ReadProfile(); p != ProfileCustom {
		t.Fatalf("ReadProfile = 0x%X, want 0x%X", p, ProfileCustom)
	}

	if err := m.SetBoost(0x32, 128); err != nil {
		t.Fatalf("SetBoost: %v", err)
	}
	if b, _ := m.ReadBoost(0x32); b != 128 {
		t.Fatalf("ReadBoost = %d, want 128", b)
	}

	if err := m.ToggleGameShift(); err != nil {
		t.Fatalf("ToggleGameShift: %v", err)
	}
	if gs, _ := m.ReadGameShift(); !gs {
		t.Fatalf("expected GameShift true")
	}
}

func TestMockReadOnly(t *testing.T) {
	m := NewMock()
	m.ReadOnly = true

	if err := m.SetProfile(ProfileGMode); !errors.Is(err, ErrReadOnly) {
		t.Fatalf("expected ErrReadOnly, got %v", err)
	}
	if err := m.SetBoost(0x32, 50); !errors.Is(err, ErrReadOnly) {
		t.Fatalf("expected ErrReadOnly, got %v", err)
	}
	if err := m.ToggleGameShift(); !errors.Is(err, ErrReadOnly) {
		t.Fatalf("expected ErrReadOnly, got %v", err)
	}
}
