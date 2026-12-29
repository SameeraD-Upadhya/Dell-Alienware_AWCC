package core

const DefaultHysteresisC = 3

// Hysteresis passes rising temperatures through immediately and holds the peak
// until the raw reading drops by at least bandC degrees.
type Hysteresis struct {
	bandC   int
	hasHeld bool
	held    int
}

func NewHysteresis(bandC int) *Hysteresis {
	if bandC < 0 {
		bandC = DefaultHysteresisC
	}
	return &Hysteresis{bandC: bandC}
}

func (h *Hysteresis) Apply(rawC int) int {
	if !h.hasHeld || rawC >= h.held || rawC <= h.held-h.bandC {
		h.held = rawC
		h.hasHeld = true
	}
	return h.held
}
