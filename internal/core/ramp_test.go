package core

import "testing"

func TestRampLimiter(t *testing.T) {
	r := NewRampLimiter(10)

	if got := r.Apply(80); got != 80 {
		t.Fatalf("first Apply(80) = %d, want 80", got)
	}
	if got := r.Apply(100); got != 100 {
		t.Fatalf("rising Apply(100) = %d, want 100", got)
	}
	if got := r.Apply(50); got != 90 {
		t.Fatalf("falling Apply(50) = %d, want 90", got)
	}
	if got := r.Apply(85); got != 85 {
		t.Fatalf("small drop Apply(85) = %d, want 85", got)
	}
}
