package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

func withMockBackend(t *testing.T, m *hal.Mock) {
	t.Helper()
	prev := backendFactory
	backendFactory = func() (hal.Backend, error) { return m, nil }
	t.Cleanup(func() { backendFactory = prev })
}

func TestCLICommands(t *testing.T) {
	m := hal.NewMock()
	withMockBackend(t, m)

	var out, errOut bytes.Buffer
	if code := dispatch([]string{"status"}, &out, &errOut); code != 0 {
		t.Fatalf("status failed: %d %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "0xA0") || !strings.Contains(out.String(), "RPM") {
		t.Fatalf("unexpected status output: %s", out.String())
	}

	out.Reset()
	errOut.Reset()
	if code := dispatch([]string{"mode", "0x00"}, &out, &errOut); code != 0 {
		t.Fatalf("mode 0x00 failed: %d %s", code, errOut.String())
	}
	if m.Profile != hal.ProfileCustom {
		t.Fatalf("expected Custom profile, got 0x%02X", m.Profile)
	}

	// Routing mode gmode through EnterGMode keeps Game Shift in sync.
	out.Reset()
	errOut.Reset()
	if code := dispatch([]string{"mode", "gmode"}, &out, &errOut); code != 0 {
		t.Fatalf("mode gmode failed: %d %s", code, errOut.String())
	}
	if m.Profile != hal.ProfileGMode || !m.GameShift {
		t.Fatalf("expected G-Mode and GameShift on, got 0x%02X gs=%t", m.Profile, m.GameShift)
	}

	out.Reset()
	errOut.Reset()
	if code := dispatch([]string{"gmode", "off"}, &out, &errOut); code != 0 {
		t.Fatalf("gmode off failed: %d %s", code, errOut.String())
	}
	if m.Profile != m.Caps.BalancedID || m.GameShift {
		t.Fatalf("expected Balanced and GameShift off, got 0x%02X gs=%t", m.Profile, m.GameShift)
	}

	out.Reset()
	errOut.Reset()
	if code := dispatch([]string{"gmode", "toggle"}, &out, &errOut); code != 0 {
		t.Fatalf("gmode toggle failed: %d %s", code, errOut.String())
	}
	if m.Profile != hal.ProfileGMode || !m.GameShift {
		t.Fatalf("expected G-Mode toggled on, got 0x%02X gs=%t", m.Profile, m.GameShift)
	}

	m.Boosts[0x32] = 120
	out.Reset()
	errOut.Reset()
	if code := dispatch([]string{"reset"}, &out, &errOut); code != 0 {
		t.Fatalf("reset failed: %d %s", code, errOut.String())
	}
	if m.Profile != m.Caps.BalancedID || m.GameShift || m.Boosts[0x32] != 0 {
		t.Fatalf("reset incomplete: prof=0x%02X gs=%t boost=%d", m.Profile, m.GameShift, m.Boosts[0x32])
	}
}
