//go:build !windows

package hal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLinuxChargeBackendDiscoveryAndRead(t *testing.T) {
	root := t.TempDir()
	bat := filepath.Join(root, "class", "power_supply", "BAT0")
	ac := filepath.Join(root, "class", "power_supply", "AC")
	if err := os.MkdirAll(bat, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(ac, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bat, "charge_types"), []byte("Standard Fast [Adaptive] Long_Life Custom\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bat, "charge_control_start_threshold"), []byte("60\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bat, "charge_control_end_threshold"), []byte("85\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bat, "capacity"), []byte("77\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bat, "status"), []byte("Charging\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ac, "online"), []byte("1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	b := NewLinuxChargeBackend(root)
	st, err := b.ReadCharge()
	if err != nil {
		t.Fatalf("ReadCharge: %v", err)
	}
	if !st.Supported || st.Mode != ChargeModeAdaptive || len(st.Modes) != 5 {
		t.Fatalf("unexpected charge state: %+v", st)
	}
	if st.CustomStart != 60 || st.CustomStop != 85 || st.BatteryPct != 77 || !st.ACOnline || !st.Charging {
		t.Fatalf("unexpected telemetry: %+v", st)
	}
}

func TestLinuxChargeBackendMissingFallsBack(t *testing.T) {
	b := NewLinuxChargeBackend(t.TempDir())
	st, err := b.ReadCharge()
	if err != nil || st.Supported {
		t.Fatalf("expected unsupported fallback, got st=%+v err=%v", st, err)
	}
	if err := b.SetChargeMode(ChargeModeAdaptive, 0, 0); err != ErrUnsupported {
		t.Fatalf("expected ErrUnsupported, got %v", err)
	}
}
