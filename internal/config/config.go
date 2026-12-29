package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/core"
)

type Config struct {
	FailsafeCPUC           int        `json:"failsafe_cpu_c"`
	FailsafeGPUC           int        `json:"failsafe_gpu_c"`
	FailsafeReleaseOffsetC int        `json:"failsafe_release_offset_c"`
	GModeKeyCode           int        `json:"gmode_key_code"`
	StartAtLogon           bool       `json:"start_at_logon"`
	Curve                  core.Curve `json:"curve"`
}

func Default() Config {
	return Config{
		FailsafeCPUC:           95,
		FailsafeGPUC:           87,
		FailsafeReleaseOffsetC: 8,
		GModeKeyCode:           0, // 0 selects platform default (0x80 Windows, 701 Linux)
		StartAtLogon:           false,
		Curve:                  core.DefaultCurve(),
	}
}

// DefaultPath returns the config file path beside the executable on Windows,
// or under /etc/g15ctrl on Linux.
func DefaultPath() string {
	if runtime.GOOS == "windows" {
		if exe, err := os.Executable(); err == nil {
			return filepath.Join(filepath.Dir(exe), "g15ctrl.json")
		}
		return "g15ctrl.json"
	}
	return "/etc/g15ctrl/config.json"
}

func (c Config) Validate() error {
	if c.FailsafeCPUC < 75 || c.FailsafeCPUC > 100 {
		return fmt.Errorf("failsafe_cpu_c %d out of safe bounds [75, 100]", c.FailsafeCPUC)
	}
	if c.FailsafeGPUC < 70 || c.FailsafeGPUC > 95 {
		return fmt.Errorf("failsafe_gpu_c %d out of safe bounds [70, 95]", c.FailsafeGPUC)
	}
	if c.FailsafeReleaseOffsetC < 3 || c.FailsafeReleaseOffsetC > 15 {
		return fmt.Errorf("failsafe_release_offset_c %d out of safe bounds [3, 15]", c.FailsafeReleaseOffsetC)
	}
	if c.GModeKeyCode < 0 {
		return fmt.Errorf("gmode_key_code %d must be non-negative", c.GModeKeyCode)
	}
	if len(c.Curve.Points) > 0 {
		if err := c.Curve.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// Load reads and validates JSON config from path. A missing file returns Default().
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Default(), nil
		}
		return Config{}, err
	}
	cfg := Default()
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config %s: %w", path, err)
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// SaveAtomic validates cfg and replaces path atomically via a temp file and rename.
func SaveAtomic(path string, cfg Config) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(dir, ".g15ctrl-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}
