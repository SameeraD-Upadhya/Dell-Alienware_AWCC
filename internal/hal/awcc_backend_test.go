package hal

import (
	"errors"
	"testing"
)

func TestAWCCBackendSetProfile(t *testing.T) {
	var gotMethod string
	var gotArg2 uint32
	b := NewAWCCBackend(func(method string, arg2 uint32) (uint32, error) {
		gotMethod = method
		gotArg2 = arg2
		return 0, nil
	}, nil)

	if err := b.SetProfile(0xA1); err != nil {
		t.Fatalf("SetProfile: %v", err)
	}
	if gotMethod != MethodThermalControl || gotArg2 != EncodeArg2(0x01, 0xA1, 0) {
		t.Fatalf("unexpected call: %s 0x%08X", gotMethod, gotArg2)
	}

	if err := b.SetBoost(0x32, 100); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("expected ErrUnsupported for SetBoost, got %v", err)
	}
	if err := b.ToggleGameShift(); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("expected ErrUnsupported for ToggleGameShift, got %v", err)
	}

	b.SetReadOnly(true)
	if err := b.SetProfile(0xA0); !errors.Is(err, ErrReadOnly) {
		t.Fatalf("expected ErrReadOnly, got %v", err)
	}
}
