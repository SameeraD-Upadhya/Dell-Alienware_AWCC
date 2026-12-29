package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

func TestFormatProbeReportSanitized(t *testing.T) {
	var buf bytes.Buffer
	formatProbeReport(&buf, probeReport{
		OS:      "windows",
		Arch:    "amd64",
		Version: "0.2.0-dev",
		Capabilities: hal.Capabilities{
			Fans:       []hal.Fan{{ID: 0x32, Name: "Fan 0x32", Sensors: []byte{0x01}}},
			Sensors:    []hal.Sensor{{ID: 0x01, Name: "Sensor 0x01"}},
			Profiles:   []hal.Profile{{ID: 0xA0, Name: "Profile 0xA0"}},
			BalancedID: 0xA0,
			HasBoost:   true,
		},
		Temps:   map[byte]int{0x01: 52},
		RPMs:    map[byte]int{0x32: 2400},
		Boosts:  map[byte]byte{0x32: 0},
		Profile: 0xA0,
	})

	got := buf.String()
	for _, want := range []string{
		"G15Ctrl Read-Only Probe Report",
		"platform: windows/amd64",
		"balanced_profile_id: 0xA0",
		"active_profile_id: 0xA0",
		"rpm=2400",
		"temp_c=52",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("report missing %q:\n%s", want, got)
		}
	}
	for _, forbid := range []string{`C:\`, "/home/", "/Users/", "serial"} {
		if strings.Contains(got, forbid) {
			t.Errorf("report leaked forbidden string %q:\n%s", forbid, got)
		}
	}
}
