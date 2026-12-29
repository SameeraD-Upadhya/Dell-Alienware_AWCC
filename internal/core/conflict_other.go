//go:build !windows

package core

// IsAWCCRunning always returns false on non-Windows platforms.
func IsAWCCRunning() (string, bool, error) {
	return "", false, nil
}
