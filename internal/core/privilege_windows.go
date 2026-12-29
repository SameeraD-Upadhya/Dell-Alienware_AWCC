//go:build windows

package core

import "golang.org/x/sys/windows"

// IsElevated reports whether the current process has Administrator privileges.
func IsElevated() (bool, error) {
	token, err := windows.OpenCurrentProcessToken()
	if err != nil {
		return false, err
	}
	defer token.Close()
	return token.IsElevated(), nil
}
