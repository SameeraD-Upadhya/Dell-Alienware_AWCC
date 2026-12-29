package hal

import (
	"errors"
	"testing"
)

func TestAWCCBackendSetProfile(t *testing.T) {
	active := byte(0xA0)
	var gotMethod string
	var gotArg2 uint32
	b := NewAWCCBackend(func(method string, arg2 uint32) (uint32, error) {
		if method == MethodThermalControl {
			gotMethod = method
			gotArg2 = arg2
			active = byte((arg2 >> 8) & 0xFF)
			return 0, nil
		}
		if method == MethodThermalInfo && byte(arg2&0xFF) == 0x0B {
			return uint32(active), nil
		}
		return 0xFFFFFFFF, nil
	}, nil)

	if err := b.SetProfile(0xA1); err != nil {
		t.Fatalf("SetProfile: %v", err)
	}
	if gotMethod != MethodThermalControl || gotArg2 != EncodeArg2(0x01, 0xA1, 0) {
		t.Fatalf("unexpected call: %s 0x%08X", gotMethod, gotArg2)
	}

	b.SetReadOnly(true)
	if err := b.SetProfile(0xA0); !errors.Is(err, ErrReadOnly) {
		t.Fatalf("expected ErrReadOnly, got %v", err)
	}
	if err := b.SetBoost(0x32, 100); !errors.Is(err, ErrReadOnly) {
		t.Fatalf("expected ErrReadOnly for SetBoost, got %v", err)
	}
	if err := b.ToggleGameShift(); !errors.Is(err, ErrReadOnly) {
		t.Fatalf("expected ErrReadOnly for ToggleGameShift, got %v", err)
	}
}

func TestAWCCBackendSetBoost(t *testing.T) {
	boosts := map[byte]byte{0x32: 0}
	b := NewAWCCBackend(func(method string, arg2 uint32) (uint32, error) {
		op := byte(arg2 & 0xFF)
		a1 := byte((arg2 >> 8) & 0xFF)
		a2 := byte((arg2 >> 16) & 0xFF)
		if method == MethodThermalControl && op == 0x02 {
			boosts[a1] = a2
			return 0, nil
		}
		if method == MethodThermalInfo && op == 0x0C {
			return uint32(boosts[a1]), nil
		}
		return 0xFFFFFFFF, nil
	}, nil)

	if err := b.SetBoost(0x32, 60); err != nil {
		t.Fatalf("SetBoost: %v", err)
	}
	if boosts[0x32] != 60 {
		t.Fatalf("expected boost 60, got %d", boosts[0x32])
	}

	stuck := NewAWCCBackend(func(method string, arg2 uint32) (uint32, error) {
		if method == MethodThermalControl {
			return 0, nil
		}
		if method == MethodThermalInfo {
			return 0, nil
		}
		return 0xFFFFFFFF, nil
	}, nil)
	if err := stuck.SetBoost(0x32, 60); err == nil {
		t.Fatal("expected read-back mismatch error")
	}
}

func TestAWCCBackendToggleGameShift(t *testing.T) {
	var gs uint32
	b := NewAWCCBackend(func(method string, arg2 uint32) (uint32, error) {
		if method == MethodGameShiftStatus {
			switch byte(arg2 & 0xFF) {
			case 0x02:
				return gs, nil
			case 0x01:
				if gs == 0 {
					gs = 1
				} else {
					gs = 0
				}
				return 0, nil
			}
		}
		return 0xFFFFFFFF, nil
	}, nil)

	if err := b.ToggleGameShift(); err != nil {
		t.Fatalf("ToggleGameShift on: %v", err)
	}
	if got, _ := b.ReadGameShift(); !got {
		t.Fatal("expected GameShift true")
	}

	// Simulate firmware ignoring toggle.
	stuck := NewAWCCBackend(func(method string, arg2 uint32) (uint32, error) {
		if method == MethodGameShiftStatus {
			return 0, nil
		}
		return 0xFFFFFFFF, nil
	}, nil)
	if err := stuck.ToggleGameShift(); err == nil {
		t.Fatal("expected read-back mismatch error when GameShift does not flip")
	}
}

func TestAWCCBackendSetProfileMismatch(t *testing.T) {
	b := NewAWCCBackend(func(method string, arg2 uint32) (uint32, error) {
		if method == MethodThermalControl {
			return 0, nil
		}
		if method == MethodThermalInfo && byte(arg2&0xFF) == 0x0B {
			return 0xA0, nil // firmware ignored write
		}
		return 0xFFFFFFFF, nil
	}, nil)

	if err := b.SetProfile(0xA5); err == nil {
		t.Fatal("expected read-back mismatch error")
	}
}
