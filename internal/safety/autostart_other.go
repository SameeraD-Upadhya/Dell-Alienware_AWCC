//go:build !windows

package safety

import "errors"

var errAutostartLinux = errors.New("start-at-logon on Linux is managed via systemd: systemctl enable g15ctrl.service")

func IsAdminProtectedPath(_ string) bool { return false }

func EnableAutostart(_ string) error { return errAutostartLinux }
func DisableAutostart() error        { return errAutostartLinux }
func AutostartEnabled() (bool, error) {
	return false, errAutostartLinux
}
