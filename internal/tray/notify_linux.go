//go:build linux

package tray

import "os/exec"

// Notify sends a best-effort non-blocking desktop notification via notify-send if present.
func Notify(title, body string) {
	path, err := exec.LookPath("notify-send")
	if err != nil {
		return
	}
	cmd := exec.Command(path, "-a", "G15Ctrl", title, body)
	_ = cmd.Start()
}
