package tray

import "fmt"

// FormatModeNotification returns the notification title and body for a mode change.
func FormatModeNotification(label string, gmode bool) (title, body string) {
	if gmode {
		return "G15Ctrl — G-Mode ON", "Switched to G-Mode (fans boosted)."
	}
	return "G15Ctrl — Mode Changed", fmt.Sprintf("Active profile: %s", label)
}
