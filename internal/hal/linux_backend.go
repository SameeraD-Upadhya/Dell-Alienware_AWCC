package hal

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const linuxBalancedID byte = 0xA0

// LinuxBackend implements hal.Backend over alienware-wmi platform-profile and hwmon sysfs.
// If platform-profile is absent, it stays read-only with a clear error message.
type LinuxBackend struct {
	sysRoot    string
	profileDir string
	profileOK  bool
	profileErr error
	idToName   map[byte]string
	nameToID   map[string]byte
	caps       Capabilities
	hw         LinuxHwmonInfo
	hwOK       bool
	temps      map[byte]string
	fans       map[byte]string
	boosts     map[byte]string
}

func NewLinuxBackend(sysRoot string) *LinuxBackend {
	if sysRoot == "" {
		sysRoot = defaultSysRoot
	}
	b := &LinuxBackend{
		sysRoot:  sysRoot,
		idToName: make(map[byte]string),
		nameToID: make(map[string]byte),
		temps:    make(map[byte]string),
		fans:     make(map[byte]string),
		boosts:   make(map[byte]string),
	}

	prof, err := DiscoverLinuxPlatformProfile(sysRoot)
	if err != nil {
		b.profileErr = err
	} else {
		b.profileOK = true
		b.profileDir = prof.Dir
		nextID := byte(0xA1)
		for _, choice := range prof.Choices {
			var id byte
			switch choice {
			case "performance":
				// On G-Series Linux, performance IS G-Mode (one control, not two).
				id = ProfileGMode
			case "balanced":
				id = linuxBalancedID
				b.caps.BalancedID = id
			default:
				id = nextID
				nextID++
			}
			b.idToName[id] = choice
			b.nameToID[choice] = id
			b.caps.Profiles = append(b.caps.Profiles, Profile{ID: id, Name: choice})
		}
	}

	if hw, err := DiscoverLinuxHwmon(sysRoot); err == nil {
		b.hwOK = true
		b.hw = hw
		for _, t := range hw.Temps {
			b.caps.Sensors = append(b.caps.Sensors, Sensor{ID: t.Index, Name: t.Label})
			b.temps[t.Index] = t.Path
		}
		for _, f := range hw.Fans {
			b.caps.Fans = append(b.caps.Fans, Fan{ID: f.Index, Name: f.Label})
			b.fans[f.Index] = f.Path
		}
		if len(hw.Boosts) > 0 {
			b.caps.HasBoost = true
			for _, bo := range hw.Boosts {
				b.boosts[bo.Index] = bo.Path
			}
		}
	}

	b.caps.HasGameShift = false
	return b
}

func (b *LinuxBackend) Discover() (Capabilities, error) {
	if !b.profileOK && !b.hwOK {
		return Capabilities{}, b.profileErr
	}
	return b.caps, nil
}

func (b *LinuxBackend) ReadTemp(sensorID byte) (int, error) {
	p, ok := b.temps[sensorID]
	if !ok {
		return 0, ErrNotFound
	}
	return ReadLinuxTempC(p)
}

func (b *LinuxBackend) ReadRPM(fanID byte) (int, error) {
	p, ok := b.fans[fanID]
	if !ok {
		return 0, ErrNotFound
	}
	return ReadLinuxIntFile(p)
}

func (b *LinuxBackend) ReadBoost(fanID byte) (byte, error) {
	p, ok := b.boosts[fanID]
	if !ok {
		return 0, ErrNotFound
	}
	v, err := ReadLinuxIntFile(p)
	if err != nil {
		return 0, err
	}
	if v < 0 {
		v = 0
	}
	if v > 255 {
		v = 255
	}
	return byte(v), nil
}

func (b *LinuxBackend) ReadProfile() (byte, error) {
	if !b.profileOK {
		return 0, b.profileErr
	}
	raw, err := os.ReadFile(b.allowedProfilePath())
	if err != nil {
		return 0, err
	}
	name := strings.TrimSpace(string(raw))
	id, ok := b.nameToID[name]
	if !ok {
		return 0, fmt.Errorf("unknown active platform-profile %q", name)
	}
	return id, nil
}

func (b *LinuxBackend) ReadGameShift() (bool, error) {
	return false, ErrUnsupported
}

// allowedProfilePath is the compile-time allowlisted sysfs write target for profiles.
func (b *LinuxBackend) allowedProfilePath() string {
	return filepath.Join(b.profileDir, "profile")
}

func (b *LinuxBackend) SetProfile(profileID byte) error {
	if !b.profileOK {
		return fmt.Errorf("%w: %v", ErrReadOnly, b.profileErr)
	}
	name, ok := b.idToName[profileID]
	if !ok {
		return fmt.Errorf("profile 0x%02X not available in platform-profile choices", profileID)
	}
	target := b.allowedProfilePath()
	if err := os.WriteFile(target, []byte(name+"\n"), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", target, err)
	}
	got, err := b.ReadProfile()
	if err != nil {
		return fmt.Errorf("read back profile after writing %q: %w", name, err)
	}
	if got != profileID {
		return fmt.Errorf("profile read-back mismatch: wrote 0x%02X (%s), read 0x%02X", profileID, name, got)
	}
	return nil
}

func (b *LinuxBackend) SetBoost(fanID, boost byte) error {
	target, ok := b.boosts[fanID]
	if !ok {
		return ErrUnsupported
	}
	if err := os.WriteFile(target, []byte(strconv.Itoa(int(boost))+"\n"), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", target, err)
	}
	got, err := b.ReadBoost(fanID)
	if err != nil {
		return fmt.Errorf("read back boost %s: %w", target, err)
	}
	if got != boost {
		return fmt.Errorf("boost read-back mismatch on %s: wrote %d, read %d", target, boost, got)
	}
	return nil
}

func (b *LinuxBackend) ToggleGameShift() error {
	return ErrUnsupported
}

func (b *LinuxBackend) Close() error {
	return nil
}
