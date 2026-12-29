package hal

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestDiscoverLinuxPlatformProfile(t *testing.T) {
	root := t.TempDir()
	entry := filepath.Join(root, "class", "platform-profile", "platform-profile-0")
	if err := os.MkdirAll(entry, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(entry, "name"), []byte("alienware-wmi\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(entry, "choices"), []byte("quiet balanced performance\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(entry, "profile"), []byte("balanced\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	info, err := DiscoverLinuxPlatformProfile(root)
	if err != nil {
		t.Fatalf("DiscoverLinuxPlatformProfile: %v", err)
	}
	if info.Current != "balanced" {
		t.Fatalf("Current = %q, want balanced", info.Current)
	}
	want := []string{"quiet", "balanced", "performance"}
	if !reflect.DeepEqual(info.Choices, want) {
		t.Fatalf("Choices = %v, want %v", info.Choices, want)
	}
}

func TestDiscoverLinuxPlatformProfileMissing(t *testing.T) {
	root := t.TempDir()
	if _, err := DiscoverLinuxPlatformProfile(root); err == nil {
		t.Fatal("expected error when platform-profile is missing")
	}
}
