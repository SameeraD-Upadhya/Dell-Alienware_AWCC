//go:build windows

package safety

import (
	"fmt"
	"os"
	"os/exec"
)

const autostartTaskName = "G15Ctrl"

func IsAdminProtectedPath(exePath string) bool {
	roots := []string{
		os.Getenv("PROGRAMFILES"),
		os.Getenv("PROGRAMFILES(X86)"),
	}
	return IsAdminProtectedPathWithRoots(exePath, roots)
}

// EnableAutostart registers a Task Scheduler logon task only when exePath sits
// in an administrator-protected folder (Program Files).
func EnableAutostart(exePath string) error {
	if !IsAdminProtectedPath(exePath) {
		return fmt.Errorf("start-at-logon requires %s to be inside Program Files (administrator-protected folder)", exePath)
	}
	cmd := exec.Command(
		"schtasks", "/Create",
		"/SC", "ONLOGON",
		"/RL", "HIGHEST",
		"/TN", autostartTaskName,
		"/TR", fmt.Sprintf(`"%s" tray`, exePath),
		"/F",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("schtasks create: %w (%s)", err, string(out))
	}
	return nil
}

func DisableAutostart() error {
	cmd := exec.Command("schtasks", "/Delete", "/TN", autostartTaskName, "/F")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("schtasks delete: %w (%s)", err, string(out))
	}
	return nil
}

func AutostartEnabled() (bool, error) {
	cmd := exec.Command("schtasks", "/Query", "/TN", autostartTaskName)
	if err := cmd.Run(); err != nil {
		return false, nil
	}
	return true, nil
}
