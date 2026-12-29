package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigLoadMissingReturnsDefault(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "missing.json"))
	if err != nil {
		t.Fatalf("Load missing: %v", err)
	}
	if cfg != Default() {
		t.Fatalf("got %+v, want %+v", cfg, Default())
	}
}

func TestConfigSaveAndLoadAtomic(t *testing.T) {
	path := filepath.Join(t.TempDir(), "g15ctrl.json")
	want := Config{
		FailsafeCPUC:           92,
		FailsafeGPUC:           85,
		FailsafeReleaseOffsetC: 10,
		GModeKeyCode:           0x80,
		StartAtLogon:           false,
	}
	if err := SaveAtomic(path, want); err != nil {
		t.Fatalf("SaveAtomic: %v", err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestConfigRejectsOutOfBounds(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.json")
	bad := Default()
	bad.FailsafeCPUC = 110
	if err := SaveAtomic(path, bad); err == nil {
		t.Fatal("expected SaveAtomic error for out-of-bounds CPU failsafe")
	}
	if err := os.WriteFile(path, []byte(`{"failsafe_gpu_c": 50}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected Load error for out-of-bounds GPU failsafe")
	}
}
