package hal

import (
	"fmt"
	"strings"
)

// ChargeMode represents a Dell battery charging policy identifier matching
// BIOS PrimaryBattChargeCfg enum values.
type ChargeMode string

const (
	ChargeModeAdaptive ChargeMode = "Adaptive"
	ChargeModeAlwaysAC ChargeMode = "PrimAcUse"
	ChargeModeExpress  ChargeMode = "Express"
	ChargeModeStandard ChargeMode = "Standard"
	ChargeModeCustom   ChargeMode = "Custom"
)

const (
	DefaultMinChargeStart = 50
	DefaultMaxChargeStart = 95
	DefaultMinChargeStop  = 55
	DefaultMaxChargeStop  = 100
	MinChargeGap          = 5
)

var allowedChargeModes = map[ChargeMode]bool{
	ChargeModeAdaptive: true,
	ChargeModeAlwaysAC: true,
	ChargeModeExpress:  true,
	ChargeModeStandard: true,
	ChargeModeCustom:   true,
}

// ChargeCapabilities holds the discovered battery charge modes and bounds.
type ChargeCapabilities struct {
	Supported bool
	Modes     []ChargeMode
	MinStart  int
	MaxStart  int
	MinStop   int
	MaxStop   int
}

// ChargeStatus is the live battery charging configuration and telemetry snapshot.
type ChargeStatus struct {
	Supported   bool         `json:"supported"`
	Mode        ChargeMode   `json:"mode"`
	Modes       []ChargeMode `json:"modes,omitempty"`
	CustomStart int          `json:"custom_start"`
	CustomStop  int          `json:"custom_stop"`
	MinStart    int          `json:"min_start"`
	MaxStart    int          `json:"max_start"`
	MinStop     int          `json:"min_stop"`
	MaxStop     int          `json:"max_stop"`
	BatteryPct  int          `json:"battery_pct"`
	ACOnline    bool         `json:"ac_online"`
	Charging    bool         `json:"charging"`
}

// ChargeBackend abstracts platform battery charge mode reading and writing.
type ChargeBackend interface {
	ReadCharge() (ChargeStatus, error)
	SetChargeMode(mode ChargeMode, customStart, customStop int) error
	Close() error
}

// IsAllowedChargeMode checks whether mode is in the compile-time allowlist.
func IsAllowedChargeMode(mode ChargeMode) bool {
	return allowedChargeModes[mode]
}

// OrderChargeModes returns a deduplicated slice of modes in canonical display order.
func OrderChargeModes(modes []ChargeMode) []ChargeMode {
	seen := make(map[ChargeMode]bool, len(modes))
	for _, m := range modes {
		if allowedChargeModes[m] {
			seen[m] = true
		}
	}
	canonical := []ChargeMode{
		ChargeModeAdaptive,
		ChargeModeAlwaysAC,
		ChargeModeExpress,
		ChargeModeStandard,
		ChargeModeCustom,
	}
	var out []ChargeMode
	for _, m := range canonical {
		if seen[m] {
			out = append(out, m)
		}
	}
	return out
}

// ChargeModeLabel returns the human-friendly label for a charging mode.
func ChargeModeLabel(mode ChargeMode) string {
	switch mode {
	case ChargeModeAdaptive:
		return "Adaptive"
	case ChargeModeAlwaysAC:
		return "Always AC"
	case ChargeModeExpress:
		return "ExpressCharge"
	case ChargeModeStandard:
		return "Standard"
	case ChargeModeCustom:
		return "Custom"
	default:
		return string(mode)
	}
}

// ParseChargeMode parses canonical names or CLI-friendly aliases into a ChargeMode.
func ParseChargeMode(s string) (ChargeMode, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "adaptive":
		return ChargeModeAdaptive, nil
	case "always-ac", "alwaysac", "always ac", "primacuse", "ac", "long_life", "long-life":
		return ChargeModeAlwaysAC, nil
	case "express", "expresscharge", "fast":
		return ChargeModeExpress, nil
	case "standard":
		return ChargeModeStandard, nil
	case "custom":
		return ChargeModeCustom, nil
	default:
		return "", fmt.Errorf("unknown charging mode %q (use adaptive, always-ac, express, standard, or custom)", s)
	}
}

// ValidateChargeRequest checks mode allowlist, hardware support, and custom bounds.
func ValidateChargeRequest(caps ChargeCapabilities, mode ChargeMode, start, stop int) error {
	if !caps.Supported {
		return ErrUnsupported
	}
	if !IsAllowedChargeMode(mode) {
		return fmt.Errorf("charging mode %q is not allowlisted", mode)
	}
	found := false
	for _, m := range caps.Modes {
		if m == mode {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("charging mode %q is not supported by this firmware", mode)
	}
	if mode == ChargeModeCustom {
		minStart, maxStart := caps.MinStart, caps.MaxStart
		minStop, maxStop := caps.MinStop, caps.MaxStop
		if minStart == 0 && maxStart == 0 {
			minStart, maxStart = DefaultMinChargeStart, DefaultMaxChargeStart
		}
		if minStop == 0 && maxStop == 0 {
			minStop, maxStop = DefaultMinChargeStop, DefaultMaxChargeStop
		}
		if start < minStart || start > maxStart {
			return fmt.Errorf("custom start %d%% out of range (%d-%d%%)", start, minStart, maxStart)
		}
		if stop < minStop || stop > maxStop {
			return fmt.Errorf("custom stop %d%% out of range (%d-%d%%)", stop, minStop, maxStop)
		}
		if stop-start < MinChargeGap {
			return fmt.Errorf("custom stop (%d%%) must be at least %d%% above start (%d%%)", stop, MinChargeGap, start)
		}
	}
	return nil
}

// ChargeThresholdWriteOrder returns whether to write stop before start so
// transient states never violate stop >= start + MinChargeGap.
func ChargeThresholdWriteOrder(curStart, curStop, newStart, newStop int) (writeStopFirst bool) {
	return newStop > curStop || newStart >= curStop
}

// NoopChargeBackend is used when battery charge control is unavailable.
type NoopChargeBackend struct{}

func (NoopChargeBackend) ReadCharge() (ChargeStatus, error) {
	return ChargeStatus{Supported: false, BatteryPct: -1}, nil
}

func (NoopChargeBackend) SetChargeMode(_ ChargeMode, _, _ int) error {
	return ErrUnsupported
}

func (NoopChargeBackend) Close() error {
	return nil
}
