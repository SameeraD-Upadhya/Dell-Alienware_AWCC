package hal

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	defaultSysRoot     = "/sys"
	linuxProfileName   = "alienware-wmi"
	linuxHwmonName     = "alienware_wmi"
	platformProfileDir = "class/platform-profile"
	hwmonDir           = "class/hwmon"
)

// LinuxProfileInfo describes the discovered alienware-wmi platform-profile entry.
type LinuxProfileInfo struct {
	Dir     string
	Choices []string
	Current string
}

// DiscoverLinuxPlatformProfile finds the alienware-wmi entry under
// <sysRoot>/class/platform-profile/, reads choices, and reads the active profile.
func DiscoverLinuxPlatformProfile(sysRoot string) (LinuxProfileInfo, error) {
	if sysRoot == "" {
		sysRoot = defaultSysRoot
	}
	base := filepath.Join(sysRoot, platformProfileDir)
	entries, err := os.ReadDir(base)
	if err != nil {
		return LinuxProfileInfo{}, fmt.Errorf("platform-profile unavailable (requires kernel with alienware-wmi 5530 support, e.g. 6.18 or backport): %w", err)
	}
	for _, e := range entries {
		dir := filepath.Join(base, e.Name())
		nameBytes, err := os.ReadFile(filepath.Join(dir, "name"))
		if err != nil {
			continue
		}
		if strings.TrimSpace(string(nameBytes)) != linuxProfileName {
			continue
		}
		choicesBytes, err := os.ReadFile(filepath.Join(dir, "choices"))
		if err != nil {
			return LinuxProfileInfo{}, fmt.Errorf("read choices in %s: %w", dir, err)
		}
		var choices []string
		for _, c := range strings.Fields(string(choicesBytes)) {
			choices = append(choices, c)
		}
		currentBytes, err := os.ReadFile(filepath.Join(dir, "profile"))
		if err != nil {
			return LinuxProfileInfo{}, fmt.Errorf("read profile in %s: %w", dir, err)
		}
		return LinuxProfileInfo{
			Dir:     dir,
			Choices: choices,
			Current: strings.TrimSpace(string(currentBytes)),
		}, nil
	}
	return LinuxProfileInfo{}, fmt.Errorf("%s platform-profile not found under %s (requires kernel 6.18 or backport)", linuxProfileName, base)
}
