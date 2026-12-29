package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/config"
)

func TestFormatDiagnosticsSanitized(t *testing.T) {
	var buf bytes.Buffer
	formatDiagnostics(&buf, diagnosticsInfo{
		Version:    "1.0.0",
		OS:         "windows",
		Arch:       "amd64",
		GoVersion:  "go1.27",
		Elevated:   true,
		AWCCActive: false,
		Cfg:        config.Default(),
		HeapBytes:  512 * 1024,
		SysBytes:   4096 * 1024,
		Goroutines: 4,
	})

	got := buf.String()
	for _, want := range []string{
		"G15Ctrl Diagnostics Report",
		"version: 1.0.0",
		"platform: windows/amd64",
		"failsafe_cpu_c: 95",
		"failsafe_gpu_c: 87",
		"heap_alloc_kb: 512",
		"goroutines: 4",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	for _, forbid := range []string{`C:\`, "/home/", "/Users/", "serial"} {
		if strings.Contains(got, forbid) {
			t.Errorf("diagnostics leaked forbidden string %q:\n%s", forbid, got)
		}
	}
}
