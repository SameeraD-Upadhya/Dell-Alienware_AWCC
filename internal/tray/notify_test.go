package tray

import (
	"strings"
	"testing"
)

func TestFormatModeNotification(t *testing.T) {
	title, body := FormatModeNotification("G-Mode", true)
	if !strings.Contains(title, "G-Mode ON") || body == "" {
		t.Fatalf("unexpected G-Mode notification: %q / %q", title, body)
	}
	title, body = FormatModeNotification("Balanced", false)
	if !strings.Contains(body, "Balanced") || title == "" {
		t.Fatalf("unexpected profile notification: %q / %q", title, body)
	}
}
