package hotkey

import (
	"sync"
	"time"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/core"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

const DefaultDebounceInterval = 350 * time.Millisecond

// Debouncer suppresses rapid key repeats and bounces within minInterval.
type Debouncer struct {
	mu          sync.Mutex
	minInterval time.Duration
	now         func() time.Time
	last        time.Time
}

func NewDebouncer(minInterval time.Duration, now func() time.Time) *Debouncer {
	if minInterval <= 0 {
		minInterval = DefaultDebounceInterval
	}
	if now == nil {
		now = time.Now
	}
	return &Debouncer{minInterval: minInterval, now: now}
}

func (d *Debouncer) Allow() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	cur := d.now()
	if !d.last.IsZero() && cur.Sub(d.last) < d.minInterval {
		return false
	}
	d.last = cur
	return true
}

// ToggleController debounces G-Mode key presses and runs EnterGMode / ExitGMode
// with snapshot/rollback and cooldown enforcement.
type ToggleController struct {
	mu        sync.Mutex
	backend   hal.Backend
	caps      hal.Capabilities
	machine   *core.Machine
	limiter   *core.Limiter
	debouncer *Debouncer
	saved     hal.Snapshot
}

func NewToggleController(
	b hal.Backend,
	caps hal.Capabilities,
	m *core.Machine,
	lim *core.Limiter,
	deb *Debouncer,
) *ToggleController {
	if m == nil {
		m = core.NewMachine()
	}
	if deb == nil {
		deb = NewDebouncer(DefaultDebounceInterval, nil)
	}
	return &ToggleController{
		backend:   b,
		caps:      caps,
		machine:   m,
		limiter:   lim,
		debouncer: deb,
	}
}

// HandlePress processes a single G-Mode key press.
// Returns (enteredGMode, toggled, err). When debounced, toggled is false and err is nil.
func (c *ToggleController) HandlePress() (bool, bool, error) {
	if !c.debouncer.Allow() {
		return false, false, nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.machine.State() == core.StateReadOnly {
		return false, false, hal.ErrReadOnly
	}

	prof, err := c.backend.ReadProfile()
	if err != nil {
		return false, false, err
	}

	if prof == hal.ProfileGMode {
		target := c.saved
		if target.ProfileID == 0 && len(target.Boosts) == 0 {
			target.ProfileID = c.caps.BalancedID
		}
		if err := core.ExitGMode(c.backend, c.caps, target, c.limiter, false); err != nil {
			return false, false, err
		}
		if target.ProfileID == c.caps.BalancedID {
			_ = c.machine.Transition(core.StateSafeAuto)
		} else {
			_ = c.machine.Transition(core.StateProfile)
		}
		c.machine.MarkClean()
		return false, true, nil
	}

	saved, err := core.EnterGMode(c.backend, c.caps, c.limiter, false)
	if err != nil {
		return false, false, err
	}
	c.saved = saved
	_ = c.machine.Transition(core.StateGMode)
	return true, true, nil
}
