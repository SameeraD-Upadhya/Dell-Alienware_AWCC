//go:build !windows

package hal

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// OpenPlatformChargeBackend opens the Linux dell-laptop battery charging sysfs backend.
func OpenPlatformChargeBackend() ChargeBackend {
	return NewLinuxChargeBackend(defaultSysRoot)
}

// LinuxChargeBackend reads and writes Dell battery charge modes via
// /sys/class/power_supply/BAT*/charge_types and charge_control_*_threshold.
type LinuxChargeBackend struct {
	batDir     string
	acDir      string
	caps       ChargeCapabilities
	typeToMode map[string]ChargeMode
	modeToType map[ChargeMode]string
}

func linuxChargeTokenToMode(tok string) (ChargeMode, bool) {
	switch tok {
	case "Adaptive":
		return ChargeModeAdaptive, true
	case "Long_Life":
		return ChargeModeAlwaysAC, true
	case "Fast":
		return ChargeModeExpress, true
	case "Standard":
		return ChargeModeStandard, true
	case "Custom":
		return ChargeModeCustom, true
	default:
		return "", false
	}
}

func NewLinuxChargeBackend(sysRoot string) *LinuxChargeBackend {
	if sysRoot == "" {
		sysRoot = defaultSysRoot
	}
	b := &LinuxChargeBackend{
		typeToMode: make(map[string]ChargeMode),
		modeToType: make(map[ChargeMode]string),
	}
	psDir := filepath.Join(sysRoot, "class", "power_supply")
	entries, err := os.ReadDir(psDir)
	if err != nil {
		return b
	}
	for _, e := range entries {
		name := e.Name()
		full := filepath.Join(psDir, name)
		if b.acDir == "" && (strings.HasPrefix(name, "AC") || strings.HasPrefix(name, "ADP")) {
			if _, err := os.Stat(filepath.Join(full, "online")); err == nil {
				b.acDir = full
			}
		}
		if b.batDir == "" && strings.HasPrefix(name, "BAT") {
			ctPath := filepath.Join(full, "charge_types")
			raw, err := os.ReadFile(ctPath)
			if err == nil {
				b.batDir = full
				_, modes := parseLinuxChargeTypes(string(raw), b.typeToMode, b.modeToType)
				b.caps = ChargeCapabilities{
					Supported: len(modes) > 0,
					Modes:     OrderChargeModes(modes),
					MinStart:  DefaultMinChargeStart,
					MaxStart:  DefaultMaxChargeStart,
					MinStop:   DefaultMinChargeStop,
					MaxStop:   DefaultMaxChargeStop,
				}
			}
		}
	}
	return b
}

func parseLinuxChargeTypes(raw string, t2m map[string]ChargeMode, m2t map[ChargeMode]string) (ChargeMode, []ChargeMode) {
	var active ChargeMode
	var modes []ChargeMode
	for _, field := range strings.Fields(raw) {
		isActive := strings.HasPrefix(field, "[") && strings.HasSuffix(field, "]")
		tok := strings.Trim(field, "[]")
		if mode, ok := linuxChargeTokenToMode(tok); ok {
			if t2m != nil {
				t2m[tok] = mode
			}
			if m2t != nil {
				m2t[mode] = tok
			}
			modes = append(modes, mode)
			if isActive {
				active = mode
			}
		}
	}
	return active, modes
}

func (b *LinuxChargeBackend) allowedPath(name string) string {
	return filepath.Join(b.batDir, name)
}

func (b *LinuxChargeBackend) ReadCharge() (ChargeStatus, error) {
	st := ChargeStatus{
		Supported:  b.caps.Supported,
		Modes:      append([]ChargeMode(nil), b.caps.Modes...),
		MinStart:   b.caps.MinStart,
		MaxStart:   b.caps.MaxStart,
		MinStop:    b.caps.MinStop,
		MaxStop:    b.caps.MaxStop,
		BatteryPct: -1,
	}
	if !b.caps.Supported || b.batDir == "" {
		return st, nil
	}
	if raw, err := os.ReadFile(b.allowedPath("charge_types")); err == nil {
		active, _ := parseLinuxChargeTypes(string(raw), nil, nil)
		st.Mode = active
	}
	if v, err := ReadLinuxIntFile(b.allowedPath("charge_control_start_threshold")); err == nil {
		st.CustomStart = v
	}
	if v, err := ReadLinuxIntFile(b.allowedPath("charge_control_end_threshold")); err == nil {
		st.CustomStop = v
	}
	if v, err := ReadLinuxIntFile(b.allowedPath("capacity")); err == nil && v >= 0 && v <= 100 {
		st.BatteryPct = v
	}
	if raw, err := os.ReadFile(b.allowedPath("status")); err == nil {
		st.Charging = strings.EqualFold(strings.TrimSpace(string(raw)), "Charging")
	}
	if b.acDir != "" {
		if v, err := ReadLinuxIntFile(filepath.Join(b.acDir, "online")); err == nil {
			st.ACOnline = v == 1
		}
	}
	return st, nil
}

func (b *LinuxChargeBackend) SetChargeMode(mode ChargeMode, customStart, customStop int) error {
	if err := ValidateChargeRequest(b.caps, mode, customStart, customStop); err != nil {
		return err
	}
	tok, ok := b.modeToType[mode]
	if !ok {
		return fmt.Errorf("no sysfs charge_types token mapped for %s", mode)
	}
	cur, err := b.ReadCharge()
	if err != nil {
		return err
	}
	if cur.Mode != mode {
		if err := os.WriteFile(b.allowedPath("charge_types"), []byte(tok+"\n"), 0o644); err != nil {
			return fmt.Errorf("write charge_types: %w", err)
		}
	}
	if mode == ChargeModeCustom {
		writeStop := func() error {
			if customStop != cur.CustomStop {
				if err := os.WriteFile(b.allowedPath("charge_control_end_threshold"), []byte(strconv.Itoa(customStop)+"\n"), 0o644); err != nil {
					return fmt.Errorf("write charge_control_end_threshold: %w", err)
				}
			}
			return nil
		}
		writeStart := func() error {
			if customStart != cur.CustomStart {
				if err := os.WriteFile(b.allowedPath("charge_control_start_threshold"), []byte(strconv.Itoa(customStart)+"\n"), 0o644); err != nil {
					return fmt.Errorf("write charge_control_start_threshold: %w", err)
				}
			}
			return nil
		}
		if ChargeThresholdWriteOrder(cur.CustomStart, cur.CustomStop, customStart, customStop) {
			if err := writeStop(); err != nil {
				return err
			}
			if err := writeStart(); err != nil {
				return err
			}
		} else {
			if err := writeStart(); err != nil {
				return err
			}
			if err := writeStop(); err != nil {
				return err
			}
		}
	}

	got, err := b.ReadCharge()
	if err != nil {
		return fmt.Errorf("read back charge state: %w", err)
	}
	if got.Mode != mode {
		return fmt.Errorf("charge mode read-back mismatch: wrote %s, read %s", mode, got.Mode)
	}
	if mode == ChargeModeCustom && (got.CustomStart != customStart || got.CustomStop != customStop) {
		return fmt.Errorf("custom threshold read-back mismatch: wrote %d-%d%%, read %d-%d%%", customStart, customStop, got.CustomStart, got.CustomStop)
	}
	return nil
}

func (b *LinuxChargeBackend) Close() error {
	return nil
}
