//go:build windows

package main

import (
	"fmt"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

func runPlatformProbe() (probeReport, error) {
	call, closeFn, err := hal.NewWindowsWMICaller()
	if err != nil {
		return probeReport{}, fmt.Errorf("connect AWCC WMI (try running as Administrator): %w", err)
	}
	defer closeFn()

	r := hal.NewAWCCReader(call)
	caps, err := r.Discover()
	if err != nil {
		return probeReport{}, fmt.Errorf("discover hardware: %w", err)
	}

	rep := probeReport{
		Capabilities: caps,
		Temps:        make(map[byte]int, len(caps.Sensors)),
		RPMs:         make(map[byte]int, len(caps.Fans)),
		Boosts:       make(map[byte]byte, len(caps.Fans)),
	}

	if p, err := r.ReadProfile(); err == nil {
		rep.Profile = p
	} else {
		rep.Notes = append(rep.Notes, fmt.Sprintf("read active profile: %v", err))
	}

	for _, s := range caps.Sensors {
		if v, err := r.ReadTemp(s.ID); err == nil {
			rep.Temps[s.ID] = v
		} else {
			rep.Notes = append(rep.Notes, fmt.Sprintf("read temp 0x%02X: %v", s.ID, err))
		}
	}

	for _, f := range caps.Fans {
		if v, err := r.ReadRPM(f.ID); err == nil {
			rep.RPMs[f.ID] = v
		} else {
			rep.Notes = append(rep.Notes, fmt.Sprintf("read rpm 0x%02X: %v", f.ID, err))
		}
		if caps.HasBoost {
			if v, err := r.ReadBoost(f.ID); err == nil {
				rep.Boosts[f.ID] = v
			} else {
				rep.Notes = append(rep.Notes, fmt.Sprintf("read boost 0x%02X: %v", f.ID, err))
			}
		}
	}

	if caps.HasGameShift {
		if gs, err := r.ReadGameShift(); err == nil {
			rep.GameShift = gs
		} else {
			rep.Notes = append(rep.Notes, fmt.Sprintf("read gameshift: %v", err))
		}
	}

	return rep, nil
}
