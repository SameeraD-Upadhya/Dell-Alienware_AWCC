package core

import "errors"

var ErrInvalidTemp = errors.New("temperature reading out of valid range (1..120 C)")

const (
	DefaultMaxTempJump = 15
	minValidTempC      = 1
	maxValidTempC      = 120
)

// TempFilter rejects invalid readings (<=0 or >120 C) and requires a second
// confirming sample before accepting a sudden jump larger than maxJump.
type TempFilter struct {
	maxJump    int
	hasLast    bool
	last       int
	hasPending bool
	pending    int
}

func NewTempFilter(maxJump int) *TempFilter {
	if maxJump <= 0 {
		maxJump = DefaultMaxTempJump
	}
	return &TempFilter{maxJump: maxJump}
}

// Push processes one raw temperature sample.
// It returns (filteredTemp, accepted, err). When a sudden spike awaits
// confirmation, accepted is false and filteredTemp is the previous valid reading.
func (f *TempFilter) Push(raw int) (int, bool, error) {
	if raw < minValidTempC || raw > maxValidTempC {
		return 0, false, ErrInvalidTemp
	}
	if !f.hasLast {
		f.last = raw
		f.hasLast = true
		return raw, true, nil
	}

	diff := raw - f.last
	if abs(diff) <= f.maxJump {
		f.last = raw
		f.hasPending = false
		return raw, true, nil
	}

	if !f.hasPending {
		f.pending = raw
		f.hasPending = true
		return f.last, false, nil
	}

	pendingDiff := f.pending - f.last
	sameDir := (diff > 0 && pendingDiff > 0) || (diff < 0 && pendingDiff < 0)
	if sameDir || abs(raw-f.pending) <= f.maxJump {
		f.last = raw
		f.hasPending = false
		return raw, true, nil
	}

	f.pending = raw
	return f.last, false, nil
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
