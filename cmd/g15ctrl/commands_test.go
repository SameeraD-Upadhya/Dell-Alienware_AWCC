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
	prevAWCC := awccCheck
	prevElev := elevatedCheck
	backendFactory = func() (hal.Backend, error) { return m, nil }
	awccCheck = func() (string, bool, error) { return "", false, nil }
	elevatedCheck = func() (bool, error) { return true, nil }
	t.Cleanup(func() {
		backendFactory = prev
		awccCheck = prevAWCC
		elevatedCheck = prevElev
	})
}

func TestCLIBlocksWritesWhenUnprivileged(t *testing.T) {
	m := hal.NewMock()
	withMockBackend(t, m)
	elevatedCheck = func() (bool, error) { return false, nil }

	for _, args := range [][]string{{"mode", "0xA1"}, {"gmode", "on"}, {"reset"}} {
		var out, errOut bytes.Buffer
		if code := dispatch(args, &out, &errOut); code == 0 {
			t.Fatalf("%v should fail without elevated privileges", args)
		}
		if !strings.Contains(errOut.String(), "privileges required") {
			t.Fatalf("%v: unexpected stderr %q", args, errOut.String())
		}
	}
}

func TestCLIBlocksWritesWhenAWCCRunning(t *testing.T) {
	m := hal.NewMock()
	withMockBackend(t, m)
	awccCheck = func() (string, bool, error) { return "AWCC.exe", true, nil }

	var out, errOut bytes.Buffer
	if code := dispatch([]string{"mode", "0xA1"}, &out, &errOut); code == 0 {
		t.Fatal("expected mode refused when AWCC is running")
	}
	if !strings.Contains(errOut.String(), "AWCC.exe") {
		t.Fatalf("expected AWCC.exe in stderr, got %q", errOut.String())
	}

	out.Reset()
	errOut.Reset()
	if code := dispatch([]string{"status"}, &out, &errOut); code != 0 {
		t.Fatalf("status should stay allowed read-only, got %d %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "read-only") {
		t.Fatalf("expected read-only warning in status, got %q", out.String())
	}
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

func TestCLIChargeCommand(t *testing.T) {
	m := hal.NewMock()
	mc := hal.NewMockCharge()
	withMockBackend(t, m)
	prevCB := chargeBackendFactory
	chargeBackendFactory = func() hal.ChargeBackend { return mc }
	t.Cleanup(func() { chargeBackendFactory = prevCB })

	var out, errOut bytes.Buffer
	if code := dispatch([]string{"charge"}, &out, &errOut); code != 0 {
		t.Fatalf("charge status failed: %d %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Adaptive") || !strings.Contains(out.String(), "82%") {
		t.Fatalf("unexpected charge output: %s", out.String())
	}

	out.Reset()
	errOut.Reset()
	if code := dispatch([]string{"charge", "custom", "65", "85"}, &out, &errOut); code != 0 {
		t.Fatalf("charge custom failed: %d %s", code, errOut.String())
	}
	if mc.Status.Mode != hal.ChargeModeCustom || mc.Status.CustomStart != 65 || mc.Status.CustomStop != 85 {
		t.Fatalf("unexpected charge state: %+v", mc.Status)
	}

	out.Reset()
	errOut.Reset()
	if code := dispatch([]string{"charge", "express"}, &out, &errOut); code != 0 {
		t.Fatalf("charge express failed: %d %s", code, errOut.String())
	}
	if mc.Status.Mode != hal.ChargeModeExpress {
		t.Fatalf("expected Express, got %s", mc.Status.Mode)
	}
}
