package core

import (
	"errors"
	"fmt"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

// CaptureSnapshot reads the current profile, fan boosts (if supported), and
// Game Shift status (if supported) before a multi-step write.
func CaptureSnapshot(r hal.Reader, caps hal.Capabilities) (hal.Snapshot, error) {
	prof, err := r.ReadProfile()
	if err != nil {
		return hal.Snapshot{}, fmt.Errorf("snapshot profile: %w", err)
	}
	snap := hal.Snapshot{
		ProfileID: prof,
		Boosts:    make(map[byte]byte, len(caps.Fans)),
	}
	if caps.HasBoost {
		for _, f := range caps.Fans {
			b, err := r.ReadBoost(f.ID)
			if err != nil {
				if errors.Is(err, hal.ErrUnsupported) {
					continue
				}
				return hal.Snapshot{}, fmt.Errorf("snapshot boost for fan 0x%02X: %w", f.ID, err)
			}
			snap.Boosts[f.ID] = b
		}
	}
	if caps.HasGameShift {
		gs, err := r.ReadGameShift()
		if err != nil {
			if !errors.Is(err, hal.ErrUnsupported) {
				return hal.Snapshot{}, fmt.Errorf("snapshot gameshift: %w", err)
			}
		} else {
			snap.GameShift = gs
		}
	}
	return snap, nil
}
