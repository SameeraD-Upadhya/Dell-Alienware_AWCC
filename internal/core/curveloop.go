package core

import (
	"errors"
	"fmt"
	"time"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

// CurveLoop applies TempFilter, StaleTracker, Hysteresis, Curve.Evaluate, and
// RampLimiter to control fan boost over hal.Backend.
type CurveLoop struct {
	curve   Curve
	filters map[byte]*TempFilter
	hyst    map[byte]*Hysteresis
	ramps   map[byte]*RampLimiter
	stale   *StaleTracker
}

func NewCurveLoop(curve Curve, caps hal.Capabilities, now func() time.Time) *CurveLoop {
	l := &CurveLoop{
		curve:   curve,
		filters: make(map[byte]*TempFilter, len(caps.Sensors)),
		hyst:    make(map[byte]*Hysteresis, len(caps.Fans)),
		ramps:   make(map[byte]*RampLimiter, len(caps.Fans)),
		stale:   NewStaleTracker(DefaultStaleTimeout, now),
	}
	for _, s := range caps.Sensors {
		l.filters[s.ID] = NewTempFilter(DefaultMaxTempJump)
	}
	for _, f := range caps.Fans {
		l.hyst[f.ID] = NewHysteresis(DefaultHysteresisC)
		l.ramps[f.ID] = NewRampLimiter(DefaultMaxRampDown)
	}
	return l
}

func (l *CurveLoop) SetCurve(c Curve) error {
	if err := c.Validate(); err != nil {
		return err
	}
	l.curve = c
	return nil
}

func (l *CurveLoop) Curve() Curve {
	return l.curve
}

// Step processes one poll of raw sensor temperatures. If no valid reading has
// arrived within the stale timeout, it runs SafeReset and returns staleReset=true.
func (l *CurveLoop) Step(b hal.Backend, caps hal.Capabilities, rawTemps map[byte]int) (map[byte]byte, bool, error) {
	filtered := make(map[byte]int, len(rawTemps))
	anyValid := false

	for id, raw := range rawTemps {
		f, ok := l.filters[id]
		if !ok {
			f = NewTempFilter(DefaultMaxTempJump)
			l.filters[id] = f
		}
		v, _, err := f.Push(raw)
		if err != nil {
			continue
		}
		filtered[id] = v
		anyValid = true
	}

	if anyValid {
		l.stale.MarkValid()
	}
	if l.stale.IsStale() {
		if err := SafeReset(b, caps); err != nil {
			return nil, true, fmt.Errorf("stale sensor safe reset: %w", err)
		}
		l.stale.MarkValid()
		return nil, true, nil
	}

	if !l.curve.Enabled || !caps.HasBoost || !anyValid {
		return nil, false, nil
	}

	prof, err := b.ReadProfile()
	if err != nil {
		return nil, false, err
	}
	if prof != hal.ProfileCustom {
		if err := b.SetProfile(hal.ProfileCustom); err != nil {
			return nil, false, fmt.Errorf("switch to Custom before boost: %w", err)
		}
	}

	applied := make(map[byte]byte, len(caps.Fans))
	for _, fan := range caps.Fans {
		tempC, ok := maxSensorTemp(fan, filtered)
		if !ok {
			continue
		}
		h, exists := l.hyst[fan.ID]
		if !exists {
			h = NewHysteresis(DefaultHysteresisC)
			l.hyst[fan.ID] = h
		}
		r, exists := l.ramps[fan.ID]
		if !exists {
			r = NewRampLimiter(DefaultMaxRampDown)
			l.ramps[fan.ID] = r
		}
		target := r.Apply(l.curve.Evaluate(h.Apply(tempC)))
		if err := b.SetBoost(fan.ID, target); err != nil {
			if errors.Is(err, hal.ErrUnsupported) {
				continue
			}
			return applied, false, fmt.Errorf("set boost fan 0x%02X=%d: %w", fan.ID, target, err)
		}
		applied[fan.ID] = target
	}
	return applied, false, nil
}

func maxSensorTemp(fan hal.Fan, filtered map[byte]int) (int, bool) {
	found := false
	maxT := 0
	for _, sid := range fan.Sensors {
		if v, ok := filtered[sid]; ok {
			if !found || v > maxT {
				maxT = v
				found = true
			}
		}
	}
	if found {
		return maxT, true
	}
	for _, v := range filtered {
		if !found || v > maxT {
			maxT = v
			found = true
		}
	}
	return maxT, found
}
