package core

import "testing"

func TestHysteresis(t *testing.T) {
	h := NewHysteresis(DefaultHysteresisC)

	if got := h.Apply(60); got != 60 {
		t.Fatalf("Apply(60) = %d, want 60", got)
	}
	if got := h.Apply(70); got != 70 {
		t.Fatalf("rising Apply(70) = %d, want 70", got)
	}
	if got := h.Apply(68); got != 70 {
		t.Fatalf("small drop Apply(68) = %d, want held 70", got)
	}
	if got := h.Apply(67); got != 67 {
		t.Fatalf("band drop Apply(67) = %d, want 67", got)
	}
}
