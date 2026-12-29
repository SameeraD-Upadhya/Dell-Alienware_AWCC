package hal

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// LinuxHwmonEntry represents a single discovered hwmon sensor or fan attribute.
type LinuxHwmonEntry struct {
	Index byte
	Label string
	Path  string
}

// LinuxHwmonInfo describes the discovered alienware_wmi hwmon directory.
type LinuxHwmonInfo struct {
	Dir    string
	Temps  []LinuxHwmonEntry
	Fans   []LinuxHwmonEntry
	Boosts []LinuxHwmonEntry
}

// DiscoverLinuxHwmon finds the hwmon directory named alienware_wmi and discovers
// its temperature, RPM, and fan*_boost files.
func DiscoverLinuxHwmon(sysRoot string) (LinuxHwmonInfo, error) {
	if sysRoot == "" {
		sysRoot = defaultSysRoot
	}
	base := filepath.Join(sysRoot, hwmonDir)
	entries, err := os.ReadDir(base)
	if err != nil {
		return LinuxHwmonInfo{}, fmt.Errorf("hwmon unavailable: %w", err)
	}
	for _, e := range entries {
		dir := filepath.Join(base, e.Name())
		nameBytes, err := os.ReadFile(filepath.Join(dir, "name"))
		if err != nil {
			continue
		}
		if strings.TrimSpace(string(nameBytes)) != linuxHwmonName {
			continue
		}
		return scanHwmonDir(dir)
	}
	return LinuxHwmonInfo{}, fmt.Errorf("%s hwmon not found under %s", linuxHwmonName, base)
}

func scanHwmonDir(dir string) (LinuxHwmonInfo, error) {
	files, err := os.ReadDir(dir)
	if err != nil {
		return LinuxHwmonInfo{}, err
	}
	info := LinuxHwmonInfo{Dir: dir}
	for _, f := range files {
		name := f.Name()
		switch {
		case strings.HasPrefix(name, "temp") && strings.HasSuffix(name, "_input"):
			if idx, ok := parseIndex(name, "temp", "_input"); ok {
				info.Temps = append(info.Temps, LinuxHwmonEntry{
					Index: idx,
					Label: readLabelOrDefault(dir, fmt.Sprintf("temp%d_label", idx), fmt.Sprintf("Temp %d", idx)),
					Path:  filepath.Join(dir, name),
				})
			}
		case strings.HasPrefix(name, "fan") && strings.HasSuffix(name, "_input"):
			if idx, ok := parseIndex(name, "fan", "_input"); ok {
				info.Fans = append(info.Fans, LinuxHwmonEntry{
					Index: idx,
					Label: readLabelOrDefault(dir, fmt.Sprintf("fan%d_label", idx), fmt.Sprintf("Fan %d", idx)),
					Path:  filepath.Join(dir, name),
				})
			}
		case strings.HasPrefix(name, "fan") && strings.HasSuffix(name, "_boost"):
			if idx, ok := parseIndex(name, "fan", "_boost"); ok {
				info.Boosts = append(info.Boosts, LinuxHwmonEntry{
					Index: idx,
					Label: readLabelOrDefault(dir, fmt.Sprintf("fan%d_label", idx), fmt.Sprintf("Fan %d Boost", idx)),
					Path:  filepath.Join(dir, name),
				})
			}
		}
	}
	sortEntries := func(s []LinuxHwmonEntry) {
		sort.Slice(s, func(i, j int) bool { return s[i].Index < s[j].Index })
	}
	sortEntries(info.Temps)
	sortEntries(info.Fans)
	sortEntries(info.Boosts)
	return info, nil
}

func parseIndex(name, prefix, suffix string) (byte, bool) {
	mid := strings.TrimSuffix(strings.TrimPrefix(name, prefix), suffix)
	n, err := strconv.Atoi(mid)
	if err != nil || n < 0 || n > 255 {
		return 0, false
	}
	return byte(n), true
}

func readLabelOrDefault(dir, name, fallback string) string {
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return fallback
	}
	s := strings.TrimSpace(string(b))
	if s == "" {
		return fallback
	}
	return s
}

// ReadLinuxIntFile reads an integer sysfs attribute value.
func ReadLinuxIntFile(path string) (int, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(string(b)))
}

// ReadLinuxTempC reads a millidegree-Celsius hwmon temp*_input file and returns whole degrees C.
func ReadLinuxTempC(path string) (int, error) {
	milli, err := ReadLinuxIntFile(path)
	if err != nil {
		return 0, err
	}
	return milli / 1000, nil
}
