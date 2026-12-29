package core

import (
	"testing"
	"time"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

func TestCurveLoopSwitchesToCustomAndAppliesBoost(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	m := hal.NewMock()
	c := DefaultCurve()
	c.Enabled = true
	loop := NewCurveLoop(c, m.Caps, func() time.Time { return now })

	applied, stale, err := loop.Step(m, m.Caps, map[byte]int{0x01: 85, 0x06: 60})
	if err != nil || stale {
		t.Fatalf("Step: err=%v stale=%t", err, stale)
	}
	if m.Profile != hal.ProfileCustom {
		t.Fatalf("expected Custom profile before boost, got 0x%02X", m.Profile)
	}
	if applied[0x32] != 100 || applied[0x33] != 25 {
		t.Fatalf("unexpected boosts: %+v", applied)
	}

	// Sudden drop clamps by ramp-down limiter (max 10 per step) and hysteresis.
	applied, _, err = loop.Step(m, m.Caps, map[byte]int{0x01: 75, 0x06: 60})
	if err != nil {
		t.Fatalf("Step drop: %v", err)
	}
	if applied[0x32] != 90 {
		t.Fatalf("expected ramp-limited boost 90 for fan 0x32, got %d", applied[0x32])
	}
}

func TestCurveLoopStaleSensorTriggersSafeReset(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	m := hal.NewMock()
	m.Profile = hal.ProfileCustom
	m.Boosts[0x32] = 80
	c := DefaultCurve()
	c.Enabled = true
	loop := NewCurveLoop(c, m.Caps, func() time.Time { return now })

	now = now.Add(6 * time.Second)
	_, stale, err := loop.Step(m, m.Caps, map[byte]int{0x01: 0, 0x06: -5})
	if err != nil || !stale {
		t.Fatalf("expected stale reset, got stale=%t err=%v", stale, err)
	}
	if m.Profile != m.Caps.BalancedID || m.Boosts[0x32] != 0 {
		t.Fatalf("expected Balanced and boost=0, got prof=0x%02X boost=%d", m.Profile, m.Boosts[0x32])
	}
}
