package core

import "fmt"

// CurvePoint maps a temperature threshold (C) to a fan boost value (0..255).
type CurvePoint struct {
	TempC int  `json:"temp_c"`
	Boost byte `json:"boost"`
}

// Curve defines an opt-in fan boost curve applied on top of Custom profile (0x00).
type Curve struct {
	Enabled bool         `json:"enabled"`
	Points  []CurvePoint `json:"points"`
}

// DefaultCurve returns a conservative default curve aligned with the G15 5530 probe
// (G-Mode firmware boost=100).
func DefaultCurve() Curve {
	return Curve{
		Enabled: false,
		Points: []CurvePoint{
			{TempC: 45, Boost: 0},
			{TempC: 60, Boost: 25},
			{TempC: 75, Boost: 60},
			{TempC: 85, Boost: 100},
		},
	}
}

func (c Curve) Validate() error {
	if len(c.Points) < 2 {
		return fmt.Errorf("curve requires at least 2 points")
	}
	for i, p := range c.Points {
		if p.TempC < 20 || p.TempC > 110 {
			return fmt.Errorf("curve point %d temp_c %d out of range [20, 110]", i, p.TempC)
		}
		if i > 0 {
			prev := c.Points[i-1]
			if p.TempC <= prev.TempC {
				return fmt.Errorf("curve point %d temp_c %d must be greater than %d", i, p.TempC, prev.TempC)
			}
			if p.Boost < prev.Boost {
				return fmt.Errorf("curve point %d boost %d must not decrease below %d", i, p.Boost, prev.Boost)
			}
		}
	}
	return nil
}

// Evaluate linearly interpolates the boost value for tempC, clamping to endpoints.
func (c Curve) Evaluate(tempC int) byte {
	if len(c.Points) == 0 {
		return 0
	}
	if tempC <= c.Points[0].TempC {
		return c.Points[0].Boost
	}
	last := c.Points[len(c.Points)-1]
	if tempC >= last.TempC {
		return last.Boost
	}
	for i := 1; i < len(c.Points); i++ {
		lo := c.Points[i-1]
		hi := c.Points[i]
		if tempC <= hi.TempC {
			spanT := hi.TempC - lo.TempC
			spanB := int(hi.Boost) - int(lo.Boost)
			val := int(lo.Boost) + ((tempC-lo.TempC)*spanB)/spanT
			return ClampBoost(val)
		}
	}
	return last.Boost
}
