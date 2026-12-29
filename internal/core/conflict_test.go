package core

import "testing"

func TestDetectAWCCProcess(t *testing.T) {
	if name, ok := DetectAWCCProcess([]string{"explorer.exe", "Dell.TechHub.exe", "TechHub.exe"}); ok {
		t.Fatalf("Dell TechHub alone must not trigger AWCC conflict, got %q", name)
	}
	for _, proc := range []string{"AWCC.exe", "awcc.service.exe", "AWCC.Background.Server.exe", "AlienwareCommandCenter.exe"} {
		if name, ok := DetectAWCCProcess([]string{"explorer.exe", proc}); !ok || name != proc {
			t.Errorf("expected %q detected, got (%q, %t)", proc, name, ok)
		}
	}
}
