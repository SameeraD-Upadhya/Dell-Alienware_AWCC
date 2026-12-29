package core

import (
	"errors"
	"fmt"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

// RunWithRollback snapshots hardware state before invoking fn. If fn fails,
// it restores the snapshot and returns the original error joined with any rollback error.
func RunWithRollback(b hal.Backend, caps hal.Capabilities, fn func() error) error {
	snap, err := CaptureSnapshot(b, caps)
	if err != nil {
		return err
	}
	fnErr := fn()
	if fnErr == nil {
		return nil
	}
	rbErr := restoreSnapshot(b, caps, snap)
	if rbErr != nil {
		return errors.Join(fnErr, fmt.Errorf("rollback failed: %w", rbErr))
	}
	return fnErr
}

func restoreSnapshot(b hal.Backend, caps hal.Capabilities, snap hal.Snapshot) error {
	var errs []error

	if err := b.SetProfile(snap.ProfileID); err != nil {
		errs = append(errs, fmt.Errorf("restore profile 0x%02X: %w", snap.ProfileID, err))
	}

	if snap.ProfileID == hal.ProfileCustom && caps.HasBoost {
		for fanID, boost := range snap.Boosts {
			if err := b.SetBoost(fanID, boost); err != nil && !errors.Is(err, hal.ErrUnsupported) {
				errs = append(errs, fmt.Errorf("restore boost fan 0x%02X=%d: %w", fanID, boost, err))
			}
		}
	}

	if caps.HasGameShift {
		curGS, err := b.ReadGameShift()
		if err != nil {
			if !errors.Is(err, hal.ErrUnsupported) {
				errs = append(errs, fmt.Errorf("read gameshift during rollback: %w", err))
			}
		} else if curGS != snap.GameShift {
			if err := b.ToggleGameShift(); err != nil && !errors.Is(err, hal.ErrUnsupported) {
				errs = append(errs, fmt.Errorf("restore gameshift=%t: %w", snap.GameShift, err))
			}
		}
	}

	return errors.Join(errs...)
}
