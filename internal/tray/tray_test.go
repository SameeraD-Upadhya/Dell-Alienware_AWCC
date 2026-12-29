package tray

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

func TestIconsValidPNGAndICO(t *testing.T) {
	pngMagic := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n'}
	for _, gm := range []bool{false, true} {
		pngBytes := renderPNG(gm)
		if !bytes.HasPrefix(pngBytes, pngMagic) {
			t.Fatalf("gmode=%t: invalid PNG header", gm)
		}
		ico := wrapPNGAsICO(pngBytes, 32)
		if len(ico) != 22+len(pngBytes) {
			t.Fatalf("gmode=%t: unexpected ICO length %d", gm, len(ico))
		}
		if binary.LittleEndian.Uint16(ico[0:2]) != 0 || binary.LittleEndian.Uint16(ico[2:4]) != 1 || binary.LittleEndian.Uint16(ico[4:6]) != 1 {
			t.Fatalf("gmode=%t: invalid ICO header", gm)
		}
		if !bytes.HasPrefix(ico[22:], pngMagic) {
			t.Fatalf("gmode=%t: ICO payload is not PNG", gm)
		}
	}
}

func TestFormatStatus(t *testing.T) {
	caps := hal.Capabilities{
		Sensors:    []hal.Sensor{{ID: 0x01, Name: "CPU"}, {ID: 0x06, Name: "GPU"}},
		Fans:       []hal.Fan{{ID: 0x32, Name: "CPU Fan"}, {ID: 0x33, Name: "GPU Fan"}},
		Profiles:   []hal.Profile{{ID: 0xA0, Name: "Profile 0xA0"}},
		BalancedID: 0xA0,
	}
	st := StatusView{
		Profile: 0xA0,
		Temps:   map[byte]int{0x01: 65, 0x06: 48},
		RPMs:    map[byte]int{0x32: 2100, 0x33: 1800},
	}
	tooltip, tempLine, fanLine := FormatStatus(caps, st)
	if !strings.Contains(tempLine, "CPU: 65°C") || !strings.Contains(tempLine, "GPU: 48°C") {
		t.Fatalf("unexpected tempLine: %q", tempLine)
	}
	if !strings.Contains(fanLine, "2100 RPM") || !strings.Contains(fanLine, "1800 RPM") {
		t.Fatalf("unexpected fanLine: %q", fanLine)
	}
	if !strings.Contains(tooltip, "Balanced") {
		t.Fatalf("unexpected tooltip: %q", tooltip)
	}
}

func TestMenuProfilesExcludesDuplicateGMode(t *testing.T) {
	caps := hal.Capabilities{
		Profiles: []hal.Profile{
			{ID: 0xA0, Name: "balanced"},
			{ID: 0xA1, Name: "quiet"},
			{ID: hal.ProfileGMode, Name: "performance"},
		},
	}
	got := MenuProfiles(caps)
	if len(got) != 2 {
		t.Fatalf("expected 2 non-G-Mode menu profiles, got %+v", got)
	}
	for _, p := range got {
		if p.ID == hal.ProfileGMode {
			t.Fatal("MenuProfiles must exclude ProfileGMode to avoid duplicate G-Mode controls")
		}
	}
}
