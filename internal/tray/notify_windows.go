//go:build windows

package tray

import "log"

// Notify logs mode transitions on Windows alongside the instant tray icon/tooltip update.
func Notify(title, body string) {
	log.Printf("%s: %s", title, body)
}
