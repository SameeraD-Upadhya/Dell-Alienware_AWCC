package safety

import "testing"

func TestHandlePowerEvent(t *testing.T) {
	var suspended, resumed int
	HandlePowerEvent(PowerSuspend, func() { suspended++ }, func() { resumed++ })
	HandlePowerEvent(PowerResume, func() { suspended++ }, func() { resumed++ })
	HandlePowerEvent(PowerEvent(99), func() { suspended++ }, func() { resumed++ })

	if suspended != 1 || resumed != 1 {
		t.Fatalf("got suspended=%d resumed=%d, want 1 and 1", suspended, resumed)
	}
}
