package core

import (
	"errors"
	"testing"
)

func TestTempFilter(t *testing.T) {
	f := NewTempFilter(15)

	for _, bad := range []int{-5, 0, 121, 999} {
		if _, _, err := f.Push(bad); !errors.Is(err, ErrInvalidTemp) {
			t.Errorf("Push(%d): expected ErrInvalidTemp, got %v", bad, err)
		}
	}

	// First valid reading accepted immediately.
	if v, ok, err := f.Push(50); err != nil || !ok || v != 50 {
		t.Fatalf("Push(50) = (%d, %t, %v), want (50, true, nil)", v, ok, err)
	}

	// Normal change accepted.
	if v, ok, err := f.Push(60); err != nil || !ok || v != 60 {
		t.Fatalf("Push(60) = (%d, %t, %v), want (60, true, nil)", v, ok, err)
	}

	// Single spike held back until confirmed.
	if v, ok, err := f.Push(90); err != nil || ok || v != 60 {
		t.Fatalf("Push(90) spike = (%d, %t, %v), want (60, false, nil)", v, ok, err)
	}

	// Confirming sample accepts the jump.
	if v, ok, err := f.Push(92); err != nil || !ok || v != 92 {
		t.Fatalf("Push(92) confirm = (%d, %t, %v), want (92, true, nil)", v, ok, err)
	}

	// Transient spike followed by return to normal discards pending spike.
	if v, ok, err := f.Push(40); err != nil || ok || v != 92 {
		t.Fatalf("Push(40) spike = (%d, %t, %v), want (92, false, nil)", v, ok, err)
	}
	if v, ok, err := f.Push(90); err != nil || !ok || v != 90 {
		t.Fatalf("Push(90) normal = (%d, %t, %v), want (90, true, nil)", v, ok, err)
	}
}
