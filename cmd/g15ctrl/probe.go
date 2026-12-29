package main

import (
	"flag"
	"fmt"
	"io"
	"runtime"
	"time"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hotkey"
)

type probeReport struct {
	OS           string
	Arch         string
	Version      string
	Capabilities hal.Capabilities
	Temps        map[byte]int
	RPMs         map[byte]int
	Boosts       map[byte]byte
	Profile      byte
	GameShift    bool
	Notes        []string
}

func formatProbeReport(out io.Writer, r probeReport) {
	fmt.Fprintf(out, "G15Ctrl Read-Only Probe Report\n")
	fmt.Fprintf(out, "==============================\n")
	fmt.Fprintf(out, "version: %s\n", r.Version)
	fmt.Fprintf(out, "platform: %s/%s\n", r.OS, r.Arch)
	fmt.Fprintf(out, "balanced_profile_id: 0x%02X\n", r.Capabilities.BalancedID)
	fmt.Fprintf(out, "active_profile_id: 0x%02X\n", r.Profile)
	fmt.Fprintf(out, "has_boost: %t\n", r.Capabilities.HasBoost)
	fmt.Fprintf(out, "has_gameshift: %t\n", r.Capabilities.HasGameShift)
	if r.Capabilities.HasGameShift {
		fmt.Fprintf(out, "gameshift_active: %t\n", r.GameShift)
	}

	fmt.Fprintf(out, "\nfans (%d):\n", len(r.Capabilities.Fans))
	for _, f := range r.Capabilities.Fans {
		rpm := r.RPMs[f.ID]
		fmt.Fprintf(out, "  - id=0x%02X label=%s rpm=%d boost=%d sensors=%v\n",
			f.ID, f.Name, rpm, r.Boosts[f.ID], f.Sensors)
	}

	fmt.Fprintf(out, "\nsensors (%d):\n", len(r.Capabilities.Sensors))
	for _, s := range r.Capabilities.Sensors {
		fmt.Fprintf(out, "  - id=0x%02X label=%s temp_c=%d\n", s.ID, s.Name, r.Temps[s.ID])
	}

	fmt.Fprintf(out, "\nprofiles (%d):\n", len(r.Capabilities.Profiles))
	for _, p := range r.Capabilities.Profiles {
		fmt.Fprintf(out, "  - id=0x%02X label=%s\n", p.ID, p.Name)
	}

	if len(r.Notes) > 0 {
		fmt.Fprintf(out, "\nnotes:\n")
		for _, n := range r.Notes {
			fmt.Fprintf(out, "  - %s\n", n)
		}
	}
}

func runProbeCmd(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("probe", flag.ContinueOnError)
	fs.SetOutput(errOut)
	keysOnly := fs.Bool("keys", false, "Capture Fn+F9 / G-Mode key codes instead of WMI/sysfs probe")
	seconds := fs.Int("seconds", 10, "Duration in seconds for --keys capture")
	if err := fs.Parse(args); err != nil {
		return 1
	}

	if *keysOnly {
		dur := time.Duration(*seconds) * time.Second
		if dur <= 0 || dur > 60*time.Second {
			fmt.Fprintln(errOut, "seconds must be between 1 and 60")
			return 1
		}
		if err := hotkey.CaptureKeys(out, dur); err != nil {
			fmt.Fprintf(errOut, "key capture failed: %v\n", err)
			return 1
		}
		return 0
	}

	rep, err := runPlatformProbe()
	if err != nil {
		fmt.Fprintf(errOut, "probe failed: %v\n", err)
		return 1
	}
	rep.OS = runtime.GOOS
	rep.Arch = runtime.GOARCH
	rep.Version = version
	formatProbeReport(out, rep)
	return 0
}
