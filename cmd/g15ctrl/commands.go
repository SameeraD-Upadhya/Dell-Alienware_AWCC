package main

import (
	"fmt"
	"io"
	"runtime"
	"strconv"
	"strings"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/core"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

var (
	backendFactory       = openPlatformBackend
	chargeBackendFactory = hal.OpenPlatformChargeBackend
	awccCheck            = core.IsAWCCRunning
	elevatedCheck        = core.IsElevated
)

func checkWriteAllowed(errOut io.Writer) bool {
	if elevated, err := elevatedCheck(); err != nil || !elevated {
		if runtime.GOOS == "windows" {
			fmt.Fprintln(errOut, "administrator privileges required; run from an elevated terminal")
		} else {
			fmt.Fprintln(errOut, "root privileges required; run with sudo or as root")
		}
		return false
	}
	if name, running, err := awccCheck(); err == nil && running {
		fmt.Fprintf(errOut, "AWCC is running (%s); staying read-only. Close AWCC before making changes.\n", name)
		return false
	}
	return true
}

func openBackend() (hal.Backend, error) {
	return backendFactory()
}

func runStatusCmd(_ []string, out, errOut io.Writer) int {
	b, err := openBackend()
	if err != nil {
		fmt.Fprintf(errOut, "open backend: %v\n", err)
		return 1
	}
	defer b.Close()

	caps, err := b.Discover()
	if err != nil {
		fmt.Fprintf(errOut, "discover: %v\n", err)
		return 1
	}
	if name, running, err := awccCheck(); err == nil && running {
		fmt.Fprintf(out, "warning: AWCC is running (%s); read-only mode\n", name)
	}
	prof, err := b.ReadProfile()
	if err != nil {
		fmt.Fprintf(errOut, "read profile: %v\n", err)
		return 1
	}
	fmt.Fprintf(out, "profile: 0x%02X (%s)\n", prof, profileLabel(caps, prof))
	if caps.HasGameShift {
		if gs, err := b.ReadGameShift(); err == nil {
			fmt.Fprintf(out, "gameshift: %t\n", gs)
		}
	}
	for _, s := range caps.Sensors {
		if t, err := b.ReadTemp(s.ID); err == nil {
			fmt.Fprintf(out, "sensor 0x%02X (%s): %d C\n", s.ID, s.Name, t)
		}
	}
	for _, f := range caps.Fans {
		rpm, _ := b.ReadRPM(f.ID)
		if caps.HasBoost {
			boost, _ := b.ReadBoost(f.ID)
			fmt.Fprintf(out, "fan 0x%02X (%s): %d RPM (boost=%d)\n", f.ID, f.Name, rpm, boost)
		} else {
			fmt.Fprintf(out, "fan 0x%02X (%s): %d RPM\n", f.ID, f.Name, rpm)
		}
	}
	cb := chargeBackendFactory()
	defer cb.Close()
	if ch, err := cb.ReadCharge(); err == nil && ch.Supported {
		extra := ""
		if ch.Mode == hal.ChargeModeCustom {
			extra = fmt.Sprintf(" (%d-%d%%)", ch.CustomStart, ch.CustomStop)
		}
		if ch.BatteryPct >= 0 {
			fmt.Fprintf(out, "charge: %s%s, battery %d%%\n", hal.ChargeModeLabel(ch.Mode), extra, ch.BatteryPct)
		} else {
			fmt.Fprintf(out, "charge: %s%s\n", hal.ChargeModeLabel(ch.Mode), extra)
		}
	}
	return 0
}

func runChargeCmd(args []string, out, errOut io.Writer) int {
	cb := chargeBackendFactory()
	defer cb.Close()

	if len(args) == 0 || strings.EqualFold(args[0], "status") {
		st, err := cb.ReadCharge()
		if err != nil {
			fmt.Fprintf(errOut, "read charge: %v\n", err)
			return 1
		}
		if !st.Supported {
			fmt.Fprintln(errOut, "battery charging control is not supported on this hardware")
			return 1
		}
		fmt.Fprintf(out, "charge_mode: %s (%s)\n", st.Mode, hal.ChargeModeLabel(st.Mode))
		fmt.Fprintf(out, "custom_thresholds: %d-%d%% (bounds start %d-%d%%, stop %d-%d%%)\n",
			st.CustomStart, st.CustomStop, st.MinStart, st.MaxStart, st.MinStop, st.MaxStop)
		if st.BatteryPct >= 0 {
			state := "discharging"
			if st.Charging {
				state = "charging"
			} else if st.ACOnline {
				state = "plugged in"
			}
			fmt.Fprintf(out, "battery: %d%% (%s)\n", st.BatteryPct, state)
		}
		return 0
	}

	if elevated, err := elevatedCheck(); err != nil || !elevated {
		if runtime.GOOS == "windows" {
			fmt.Fprintln(errOut, "administrator privileges required; run from an elevated terminal")
		} else {
			fmt.Fprintln(errOut, "root privileges required; run with sudo or as root")
		}
		return 1
	}

	mode, err := hal.ParseChargeMode(args[0])
	if err != nil {
		fmt.Fprintf(errOut, "%v\n", err)
		return 1
	}

	var start, stop int
	if mode == hal.ChargeModeCustom {
		if len(args) != 3 {
			fmt.Fprintln(errOut, "usage: g15ctrl charge custom <start%> <stop%>")
			return 1
		}
		start, err = strconv.Atoi(args[1])
		if err != nil {
			fmt.Fprintf(errOut, "invalid start percentage %q\n", args[1])
			return 1
		}
		stop, err = strconv.Atoi(args[2])
		if err != nil {
			fmt.Fprintf(errOut, "invalid stop percentage %q\n", args[2])
			return 1
		}
	} else if len(args) != 1 {
		fmt.Fprintln(errOut, "usage: g15ctrl charge [status | adaptive | always-ac | express | standard | custom <start> <stop>]")
		return 1
	}

	if err := cb.SetChargeMode(mode, start, stop); err != nil {
		fmt.Fprintf(errOut, "set charge mode: %v\n", err)
		return 1
	}
	if mode == hal.ChargeModeCustom {
		fmt.Fprintf(out, "charge mode set to Custom (%d-%d%%)\n", start, stop)
	} else {
		fmt.Fprintf(out, "charge mode set to %s\n", hal.ChargeModeLabel(mode))
	}
	return 0
}

func runModeCmd(args []string, out, errOut io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(errOut, "usage: g15ctrl mode <profile-id-or-name>")
		return 1
	}
	if !checkWriteAllowed(errOut) {
		return 1
	}
	b, err := openBackend()
	if err != nil {
		fmt.Fprintf(errOut, "open backend: %v\n", err)
		return 1
	}
	defer b.Close()

	caps, err := b.Discover()
	if err != nil {
		fmt.Fprintf(errOut, "discover: %v\n", err)
		return 1
	}
	id, err := parseProfileArg(caps, args[0])
	if err != nil {
		fmt.Fprintf(errOut, "%v\n", err)
		return 1
	}
	if err := core.ValidateProfile(caps, id); err != nil {
		fmt.Fprintf(errOut, "%v\n", err)
		return 1
	}

	if id == hal.ProfileGMode {
		if _, err := core.EnterGMode(b, caps, nil, false); err != nil {
			fmt.Fprintf(errOut, "enter G-Mode: %v\n", err)
			return 1
		}
		fmt.Fprintf(out, "profile set to 0x%02X (G-Mode)\n", id)
		return 0
	}

	curProf, _ := b.ReadProfile()
	inGMode := curProf == hal.ProfileGMode
	if !inGMode && caps.HasGameShift {
		if gs, err := b.ReadGameShift(); err == nil && gs {
			inGMode = true
		}
	}
	if inGMode {
		if err := core.ExitGMode(b, caps, hal.Snapshot{ProfileID: id}, nil, true); err != nil {
			fmt.Fprintf(errOut, "set profile 0x%02X: %v\n", id, err)
			return 1
		}
		fmt.Fprintf(out, "profile set to 0x%02X (%s)\n", id, profileLabel(caps, id))
		return 0
	}

	if err := b.SetProfile(id); err != nil {
		fmt.Fprintf(errOut, "set profile 0x%02X: %v\n", id, err)
		return 1
	}
	fmt.Fprintf(out, "profile set to 0x%02X (%s)\n", id, profileLabel(caps, id))
	return 0
}

func runGModeCmd(args []string, out, errOut io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(errOut, "usage: g15ctrl gmode <on|off|toggle>")
		return 1
	}
	action := strings.ToLower(args[0])
	if action != "on" && action != "off" && action != "toggle" {
		fmt.Fprintln(errOut, "usage: g15ctrl gmode <on|off|toggle>")
		return 1
	}
	if !checkWriteAllowed(errOut) {
		return 1
	}

	b, err := openBackend()
	if err != nil {
		fmt.Fprintf(errOut, "open backend: %v\n", err)
		return 1
	}
	defer b.Close()

	caps, err := b.Discover()
	if err != nil {
		fmt.Fprintf(errOut, "discover: %v\n", err)
		return 1
	}

	if action == "toggle" {
		prof, err := b.ReadProfile()
		if err != nil {
			fmt.Fprintf(errOut, "read profile: %v\n", err)
			return 1
		}
		if prof == hal.ProfileGMode {
			action = "off"
		} else {
			action = "on"
		}
	}

	if action == "on" {
		if _, err := core.EnterGMode(b, caps, nil, false); err != nil {
			fmt.Fprintf(errOut, "gmode on: %v\n", err)
			return 1
		}
		fmt.Fprintln(out, "gmode: on")
		return 0
	}

	if err := core.ExitGMode(b, caps, hal.Snapshot{ProfileID: caps.BalancedID}, nil, false); err != nil {
		fmt.Fprintf(errOut, "gmode off: %v\n", err)
		return 1
	}
	fmt.Fprintf(out, "gmode: off (restored 0x%02X)\n", caps.BalancedID)
	return 0
}

func runResetCmd(_ []string, out, errOut io.Writer) int {
	if !checkWriteAllowed(errOut) {
		return 1
	}
	b, err := openBackend()
	if err != nil {
		fmt.Fprintf(errOut, "open backend: %v\n", err)
		return 1
	}
	defer b.Close()

	caps, err := b.Discover()
	if err != nil {
		fmt.Fprintf(errOut, "discover: %v\n", err)
		return 1
	}
	if err := core.SafeReset(b, caps); err != nil {
		fmt.Fprintf(errOut, "reset: %v\n", err)
		return 1
	}
	fmt.Fprintf(out, "reset complete (profile 0x%02X)\n", caps.BalancedID)
	return 0
}

func parseProfileArg(caps hal.Capabilities, arg string) (byte, error) {
	lower := strings.ToLower(strings.TrimSpace(arg))
	switch lower {
	case "custom":
		return hal.ProfileCustom, nil
	case "gmode", "g-mode":
		return hal.ProfileGMode, nil
	case "balanced":
		if caps.BalancedID == 0 {
			return 0, fmt.Errorf("balanced profile ID was not discovered")
		}
		return caps.BalancedID, nil
	}
	for _, p := range caps.Profiles {
		if strings.EqualFold(p.Name, lower) {
			return p.ID, nil
		}
	}
	hexStr := strings.TrimPrefix(lower, "0x")
	v, err := strconv.ParseUint(hexStr, 16, 8)
	if err != nil {
		return 0, fmt.Errorf("unknown profile %q (use hex ID like 0xA0, balanced, custom, or gmode)", arg)
	}
	return byte(v), nil
}

func profileLabel(caps hal.Capabilities, id byte) string {
	switch id {
	case hal.ProfileCustom:
		return "Custom"
	case hal.ProfileGMode:
		return "G-Mode"
	}
	for _, p := range caps.Profiles {
		if p.ID == id {
			if id == caps.BalancedID && p.Name != "Balanced" {
				return p.Name + " / Balanced"
			}
			return p.Name
		}
	}
	if caps.BalancedID != 0 && id == caps.BalancedID {
		return "Balanced"
	}
	return fmt.Sprintf("0x%02X", id)
}
