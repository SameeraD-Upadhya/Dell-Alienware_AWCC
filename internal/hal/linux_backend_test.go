package hal

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func setupLinuxSysfs(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	prof := filepath.Join(root, "class", "platform-profile", "platform-profile-0")
	if err := os.MkdirAll(prof, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(prof, "name"), []byte("alienware-wmi\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(prof, "choices"), []byte("quiet balanced performance\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(prof, "profile"), []byte("balanced\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestLinuxBackendSetProfile(t *testing.T) {
	root := setupLinuxSysfs(t)
	b := NewLinuxBackend(root)

	caps, err := b.Discover()
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if caps.HasGameShift {
		t.Fatal("expected HasGameShift false on Linux")
	}
	if caps.BalancedID != linuxBalancedID {
		t.Fatalf("BalancedID = 0x%02X, want 0x%02X", caps.BalancedID, linuxBalancedID)
	}

	if err := b.SetProfile(ProfileGMode); err != nil {
		t.Fatalf("SetProfile(ProfileGMode): %v", err)
	}
	got, err := b.ReadProfile()
	if err != nil || got != ProfileGMode {
		t.Fatalf("ReadProfile = (0x%02X, %v), want (0xAB, nil)", got, err)
	}

	if err := b.SetProfile(0xFE); err == nil {
		t.Fatal("expected error for unknown profile")
	}
	if err := b.SetBoost(1, 50); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("expected ErrUnsupported when fan*_boost absent, got %v", err)
	}
}

func TestLinuxBackendSetBoost(t *testing.T) {
	root := setupLinuxSysfs(t)
	hw := filepath.Join(root, "class", "hwmon", "hwmon2")
	if err := os.MkdirAll(hw, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hw, "name"), []byte("alienware_wmi\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hw, "fan1_boost"), []byte("0\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	b := NewLinuxBackend(root)
	if err := b.SetBoost(1, 75); err != nil {
		t.Fatalf("SetBoost: %v", err)
	}
	got, err := b.ReadBoost(1)
	if err != nil || got != 75 {
		t.Fatalf("ReadBoost = (%d, %v), want (75, nil)", got, err)
	}
}

func TestLinuxBackendMissingIsReadOnly(t *testing.T) {
	b := NewLinuxBackend(t.TempDir())
	if err := b.SetProfile(linuxBalancedID); !errors.Is(err, ErrReadOnly) {
		t.Fatalf("expected ErrReadOnly when platform-profile absent, got %v", err)
	}
}
