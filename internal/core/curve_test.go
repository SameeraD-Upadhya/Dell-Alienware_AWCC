package core

import "testing"

func TestCurveValidateAndEvaluate(t *testing.T) {
	c := DefaultCurve()
	if err := c.Validate(); err != nil {
		t.Fatalf("DefaultCurve invalid: %v", err)
	}
	if got := c.Evaluate(30); got != 0 {
		t.Fatalf("Evaluate(30) = %d, want 0", got)
	}
	if got := c.Evaluate(45); got != 0 {
		t.Fatalf("Evaluate(45) = %d, want 0", got)
	}
	// Midpoint between 60->25 and 75->60 is 67.5; 67 -> 25 + (7*35)/15 = 41.
	if got := c.Evaluate(67); got != 41 {
		t.Fatalf("Evaluate(67) = %d, want 41", got)
	}
	if got := c.Evaluate(95); got != 100 {
		t.Fatalf("Evaluate(95) = %d, want 100", got)
	}

	bad := []Curve{
		{Points: []CurvePoint{{TempC: 50, Boost: 0}}},
		{Points: []CurvePoint{{TempC: 10, Boost: 0}, {TempC: 60, Boost: 50}}},
		{Points: []CurvePoint{{TempC: 60, Boost: 0}, {TempC: 60, Boost: 50}}},
		{Points: []CurvePoint{{TempC: 50, Boost: 80}, {TempC: 70, Boost: 40}}},
	}
	for i, tc := range bad {
		if err := tc.Validate(); err == nil {
			t.Errorf("bad curve %d unexpectedly validated", i)
		}
	}
}
