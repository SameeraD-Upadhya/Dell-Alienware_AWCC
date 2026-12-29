package core

const DefaultMaxRampDown byte = 10

// RampLimiter lets fan boost rise immediately and limits how fast it drops per step.
type RampLimiter struct {
	maxDrop byte
	hasLast bool
	last    byte
}

func NewRampLimiter(maxDrop byte) *RampLimiter {
	if maxDrop == 0 {
		maxDrop = DefaultMaxRampDown
	}
	return &RampLimiter{maxDrop: maxDrop}
}

func (r *RampLimiter) Apply(target byte) byte {
	if !r.hasLast || target >= r.last {
		r.last = target
		r.hasLast = true
		return target
	}
	if int(r.last)-int(target) > int(r.maxDrop) {
		r.last -= r.maxDrop
	} else {
		r.last = target
	}
	return r.last
}
