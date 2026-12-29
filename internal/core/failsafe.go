package core

import "time"

const DefaultFailsafeHold = 3 * time.Second

// Failsafe engages G-Mode (bypassing cooldown) if CPU or GPU meets or exceeds
// its threshold continuously for holdDuration, and releases only once BOTH drop
// at least releaseOffset degrees below their thresholds.
type Failsafe struct {
	cpuLimit      int
	gpuLimit      int
	releaseOffset int
	holdDuration  time.Duration
	now           func() time.Time

	active    bool
	overSince time.Time
}

func NewFailsafe(cpuLimit, gpuLimit, releaseOffset int, holdDuration time.Duration, now func() time.Time) *Failsafe {
	if holdDuration <= 0 {
		holdDuration = DefaultFailsafeHold
	}
	if now == nil {
		now = time.Now
	}
	return &Failsafe{
		cpuLimit:      cpuLimit,
		gpuLimit:      gpuLimit,
		releaseOffset: releaseOffset,
		holdDuration:  holdDuration,
		now:           now,
	}
}

func (f *Failsafe) Active() bool { return f.active }

func (f *Failsafe) Limits() (cpuC, gpuC, releaseOffset int) {
	return f.cpuLimit, f.gpuLimit, f.releaseOffset
}

func (f *Failsafe) Evaluate(cpuC, gpuC int) (engage, release bool) {
	cur := f.now()
	if f.active {
		cpuCool := cpuC <= f.cpuLimit-f.releaseOffset
		gpuCool := gpuC <= f.gpuLimit-f.releaseOffset
		if cpuCool && gpuCool {
			f.active = false
			f.overSince = time.Time{}
			return false, true
		}
		return false, false
	}

	if cpuC >= f.cpuLimit || gpuC >= f.gpuLimit {
		if f.overSince.IsZero() {
			f.overSince = cur
			return false, false
		}
		if cur.Sub(f.overSince) >= f.holdDuration {
			f.active = true
			return true, false
		}
		return false, false
	}

	f.overSince = time.Time{}
	return false, false
}
