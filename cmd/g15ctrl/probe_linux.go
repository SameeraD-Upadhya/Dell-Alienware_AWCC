//go:build linux

package main

import (
	"fmt"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

func runPlatformProbe() (probeReport, error) {
	rep := probeReport{
		Temps:  make(map[byte]int),
		RPMs:   make(map[byte]int),
		Boosts: make(map[byte]byte),
	}

	prof, err := hal.DiscoverLinuxPlatformProfile("")
	if err != nil {
		rep.Notes = append(rep.Notes, fmt.Sprintf("platform-profile: %v", err))
	} else {
		for i, c := range prof.Choices {
			rep.Capabilities.Profiles = append(rep.Capabilities.Profiles, hal.Profile{
				ID:   byte(i),
				Name: c,
			})
			if c == prof.Current {
				rep.Profile = byte(i)
			}
			if c == "balanced" {
				rep.Capabilities.BalancedID = byte(i)
			}
		}
		rep.Notes = append(rep.Notes, fmt.Sprintf("active platform-profile: %s", prof.Current))
	}

	hw, err := hal.DiscoverLinuxHwmon("")
	if err != nil {
		rep.Notes = append(rep.Notes, fmt.Sprintf("hwmon: %v", err))
	} else {
		for _, t := range hw.Temps {
			rep.Capabilities.Sensors = append(rep.Capabilities.Sensors, hal.Sensor{ID: t.Index, Name: t.Label})
			if v, err := hal.ReadLinuxTempC(t.Path); err == nil {
				rep.Temps[t.Index] = v
			}
		}
		for _, f := range hw.Fans {
			rep.Capabilities.Fans = append(rep.Capabilities.Fans, hal.Fan{ID: f.Index, Name: f.Label})
			if v, err := hal.ReadLinuxIntFile(f.Path); err == nil {
				rep.RPMs[f.Index] = v
			}
		}
		if len(hw.Boosts) > 0 {
			rep.Capabilities.HasBoost = true
			for _, b := range hw.Boosts {
				if v, err := hal.ReadLinuxIntFile(b.Path); err == nil {
					rep.Boosts[b.Index] = byte(v)
				}
			}
		}
	}

	return rep, nil
}
