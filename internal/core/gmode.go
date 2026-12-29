package core

import (
	"errors"
	"fmt"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

// EnterGMode snapshots the current state, sets ProfileGMode (0xAB), and toggles
// Game Shift only if it is currently off. Rolls back on failure.
func EnterGMode(b hal.Backend, caps hal.Capabilities, lim *Limiter, bypassCooldown bool) (hal.Snapshot, error) {
	if !bypassCooldown && lim != nil {
		if err := lim.AllowGMode(); err != nil {
			return hal.Snapshot{}, err
		}
	}
	saved, err := CaptureSnapshot(b, caps)
	if err != nil {
		return hal.Snapshot{}, err
	}

	err = RunWithRollback(b, caps, func() error {
		if err := b.SetProfile(hal.ProfileGMode); err != nil {
			return fmt.Errorf("set G-Mode profile: %w", err)
		}
		if caps.HasGameShift {
			gs, err := b.ReadGameShift()
			if err != nil {
				if !errors.Is(err, hal.ErrUnsupported) {
					return fmt.Errorf("read gameshift: %w", err)
				}
			} else if !gs {
				if err := b.ToggleGameShift(); err != nil && !errors.Is(err, hal.ErrUnsupported) {
					return fmt.Errorf("enable gameshift: %w", err)
				}
			}
		}
		return nil
	})
	if err != nil {
		return hal.Snapshot{}, err
	}
	if lim != nil {
		lim.RecordGMode()
	}
	return saved, nil
}

// ExitGMode restores the saved profile (falling back to BalancedID if empty or
// already G-Mode), restores saved boosts when returning to Custom, and toggles
// Game Shift only if it is currently on.
func ExitGMode(b hal.Backend, caps hal.Capabilities, saved hal.Snapshot, lim *Limiter, bypassCooldown bool) error {
	if !bypassCooldown && lim != nil {
		if err := lim.AllowGMode(); err != nil {
			return err
		}
	}
	target := saved.ProfileID
	if target == hal.ProfileGMode {
		target = caps.BalancedID
	}

	err := RunWithRollback(b, caps, func() error {
		if err := b.SetProfile(target); err != nil {
			return fmt.Errorf("restore profile 0x%02X: %w", target, err)
		}
		if target == hal.ProfileCustom && caps.HasBoost {
			for fanID, boost := range saved.Boosts {
				if err := b.SetBoost(fanID, boost); err != nil && !errors.Is(err, hal.ErrUnsupported) {
					return fmt.Errorf("restore boost fan 0x%02X=%d: %w", fanID, boost, err)
				}
			}
		}
		if caps.HasGameShift {
			gs, err := b.ReadGameShift()
			if err != nil {
				if !errors.Is(err, hal.ErrUnsupported) {
					return fmt.Errorf("read gameshift: %w", err)
				}
			} else if gs {
				if err := b.ToggleGameShift(); err != nil && !errors.Is(err, hal.ErrUnsupported) {
					return fmt.Errorf("disable gameshift: %w", err)
				}
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if lim != nil {
		lim.RecordGMode()
	}
	return nil
}
