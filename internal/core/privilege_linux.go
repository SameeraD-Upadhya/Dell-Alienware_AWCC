//go:build linux

package core

import "os"

// IsElevated reports whether the current process runs as root (euid 0).
func IsElevated() (bool, error) {
	return os.Geteuid() == 0, nil
}
