package core

import (
	"fmt"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

// ClampBoost clamps a fan boost value to the firmware byte range [0, 255].
func ClampBoost(v int) byte {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return byte(v)
}

// ValidateProfile checks that id is either an implicit AWCC profile (Custom 0x00,
// G-Mode 0xAB), the discovered BalancedID, or one of the discovered profiles.
func ValidateProfile(caps hal.Capabilities, id byte) error {
	if id == hal.ProfileCustom || id == hal.ProfileGMode {
		return nil
	}
	if caps.BalancedID != 0 && id == caps.BalancedID {
		return nil
	}
	for _, p := range caps.Profiles {
		if p.ID == id {
			return nil
		}
	}
	return fmt.Errorf("profile 0x%02X not discovered", id)
}

// ValidateFan checks that id matches a discovered fan.
func ValidateFan(caps hal.Capabilities, id byte) error {
	for _, f := range caps.Fans {
		if f.ID == id {
			return nil
		}
	}
	return fmt.Errorf("fan 0x%02X not discovered", id)
}

// ValidateSensor checks that id matches a discovered sensor.
func ValidateSensor(caps hal.Capabilities, id byte) error {
	for _, s := range caps.Sensors {
		if s.ID == id {
			return nil
		}
	}
	return fmt.Errorf("sensor 0x%02X not discovered", id)
}
