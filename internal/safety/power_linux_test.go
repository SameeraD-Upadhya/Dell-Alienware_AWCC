//go:build linux

package safety

import (
	"testing"
	"time"
)

func TestDetectResumeJump(t *testing.T) {
	base := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	if DetectResumeJump(base, base.Add(2*time.Second), 1*time.Second) {
		t.Fatal("small clock drift must not trigger resume")
	}
	if !DetectResumeJump(base, base.Add(30*time.Second), 1*time.Second) {
		t.Fatal("expected resume detected on 29s wall-clock jump")
	}
}
