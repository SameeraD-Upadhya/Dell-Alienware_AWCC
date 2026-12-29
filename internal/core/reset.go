package core

import (
	"errors"
	"fmt"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

// SafeReset disables Game Shift if active, clears non-zero fan boosts to 0
// when supported, and restores the discovered Balanced profile.
// All steps run even if an earlier step fails so Balanced is always attempted.
func SafeReset(b hal.Backend, caps hal.Capabilities) error {
	var errs []error

	if caps.HasGameShift {
		gs, err := b.ReadGameShift()
		if err != nil {
			if !errors.Is(err, hal.ErrUnsupported) {
				errs = append(errs, fmt.Errorf("read gameshift: %w", err))
			}
		} else if gs {
			if err := b.ToggleGameShift(); err != nil && !errors.Is(err, hal.ErrUnsupported) {
				errs = append(errs, fmt.Errorf("disable gameshift: %w", err))
			}
		}
	}

	if caps.HasBoost {
		var needCustom bool
		for _, f := range caps.Fans {
			if bval, err := b.ReadBoost(f.ID); err == nil && bval > 0 {
				needCustom = true
				break
			}
		}
		if needCustom {
			if err := b.SetProfile(hal.ProfileCustom); err != nil && !errors.Is(err, hal.ErrUnsupported) {
				errs = append(errs, fmt.Errorf("enter custom profile to clear boost: %w", err))
			}
		}
		for _, f := range caps.Fans {
			if err := b.SetBoost(f.ID, 0); err != nil && !errors.Is(err, hal.ErrUnsupported) {
				errs = append(errs, fmt.Errorf("reset boost fan 0x%02X: %w", f.ID, err))
			}
		}
	}

	if caps.BalancedID == 0 && len(caps.Profiles) > 0 {
		errs = append(errs, errors.New("balanced profile ID unknown; refusing to guess"))
	} else if err := b.SetProfile(caps.BalancedID); err != nil {
		errs = append(errs, fmt.Errorf("restore balanced profile 0x%02X: %w", caps.BalancedID, err))
	}

	return errors.Join(errs...)
}
