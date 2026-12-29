package main

import (
	"fmt"
	"io"
	"runtime"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/config"
)

type diagnosticsInfo struct {
	Version    string
	OS         string
	Arch       string
	GoVersion  string
	Elevated   bool
	AWCCName   string
	AWCCActive bool
	Cfg        config.Config
	HeapBytes  uint64
	SysBytes   uint64
	Goroutines int
	Probe      *probeReport
	ProbeErr   string
}

// formatDiagnostics writes a sanitized diagnostics snapshot omitting serial
// numbers, usernames, hostnames, and local filesystem paths.
func formatDiagnostics(out io.Writer, d diagnosticsInfo) {
	fmt.Fprintln(out, "G15Ctrl Diagnostics Report")
	fmt.Fprintln(out, "==========================")
	fmt.Fprintf(out, "version: %s\n", d.Version)
	fmt.Fprintf(out, "platform: %s/%s\n", d.OS, d.Arch)
	fmt.Fprintf(out, "go_version: %s\n", d.GoVersion)
	fmt.Fprintf(out, "elevated: %t\n", d.Elevated)
	fmt.Fprintf(out, "awcc_running: %t\n", d.AWCCActive)
	if d.AWCCActive && d.AWCCName != "" {
		fmt.Fprintf(out, "awcc_process: %s\n", d.AWCCName)
	}
	fmt.Fprintf(out, "failsafe_cpu_c: %d\n", d.Cfg.FailsafeCPUC)
	fmt.Fprintf(out, "failsafe_gpu_c: %d\n", d.Cfg.FailsafeGPUC)
	fmt.Fprintf(out, "failsafe_release_offset_c: %d\n", d.Cfg.FailsafeReleaseOffsetC)
	fmt.Fprintf(out, "curve_enabled: %t\n", d.Cfg.Curve.Enabled)
	fmt.Fprintf(out, "curve_points: %d\n", len(d.Cfg.Curve.Points))
	fmt.Fprintf(out, "start_at_logon: %t\n", d.Cfg.StartAtLogon)
	fmt.Fprintf(out, "heap_alloc_kb: %d\n", d.HeapBytes/1024)
	fmt.Fprintf(out, "sys_mem_kb: %d\n", d.SysBytes/1024)
	fmt.Fprintf(out, "goroutines: %d\n", d.Goroutines)
	if d.Probe != nil {
		fmt.Fprintln(out)
		formatProbeReport(out, *d.Probe)
	} else if d.ProbeErr != "" {
		fmt.Fprintf(out, "probe_error: %s\n", d.ProbeErr)
	}
}

func runDiagnosticsCmd(_ []string, out, _ io.Writer) int {
	elev, _ := elevatedCheck()
	awccName, awccActive, _ := awccCheck()
	cfg, err := config.Load(config.DefaultPath())
	if err != nil {
		cfg = config.Default()
	}

	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)

	info := diagnosticsInfo{
		Version:    version,
		OS:         runtime.GOOS,
		Arch:       runtime.GOARCH,
		GoVersion:  runtime.Version(),
		Elevated:   elev,
		AWCCName:   awccName,
		AWCCActive: awccActive,
		Cfg:        cfg,
		HeapBytes:  ms.HeapAlloc,
		SysBytes:   ms.Sys,
		Goroutines: runtime.NumGoroutine(),
	}

	if rep, err := runPlatformProbe(); err == nil {
		rep.OS = runtime.GOOS
		rep.Arch = runtime.GOARCH
		rep.Version = version
		info.Probe = &rep
	} else {
		info.ProbeErr = err.Error()
	}

	formatDiagnostics(out, info)
	return 0
}
