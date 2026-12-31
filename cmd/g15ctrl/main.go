package main

import (
	"fmt"
	"io"
	"os"
)

var version = "0.1.0-dev"

type command struct {
	name string
	desc string
	run  func(args []string, out, errOut io.Writer) int
}

func commands() []command {
	return []command{
		{
			name: "version",
			desc: "Print G15Ctrl version",
			run: func(_ []string, out, _ io.Writer) int {
				fmt.Fprintf(out, "g15ctrl %s\n", version)
				return 0
			},
		},
		{
			name: "probe",
			desc: "Run read-only hardware probe (or --keys to capture Fn+F9)",
			run:  runProbeCmd,
		},
		{
			name: "status",
			desc: "Show active profile, temperatures, and fan RPM",
			run:  runStatusCmd,
		},
		{
			name: "mode",
			desc: "Set thermal profile by hex ID or name",
			run:  runModeCmd,
		},
		{
			name: "gmode",
			desc: "Control G-Mode (on, off, or toggle)",
			run:  runGModeCmd,
		},
		{
			name: "reset",
			desc: "Reset fans and profile to safe Balanced auto",
			run:  runResetCmd,
		},
		{
			name: "charge",
			desc: "View or set battery charging mode (adaptive, always-ac, express, standard, custom)",
			run:  runChargeCmd,
		},
		{
			name: "watchdog",
			desc: "Wait on parent process and reset to safe state on crash",
			run:  runWatchdogCmd,
		},
		{
			name: "daemon",
			desc: "Run background safety and telemetry daemon",
			run:  runDaemonCmd,
		},
		{
			name: "tray",
			desc: "Run system tray applet",
			run:  runTrayCmd,
		},
		{
			name: "autostart",
			desc: "Manage opt-in start at logon (on, off, status)",
			run:  runAutostartCmd,
		},
		{
			name: "diagnostics",
			desc: "Export sanitized diagnostics report",
			run:  runDiagnosticsCmd,
		},
	}
}

var noArgRunner = runDefaultNoArgs

func runDefaultNoArgs(out, errOut io.Writer) int {
	detached := detachIfStandaloneConsole()
	if detached || defaultOpenWindow() {
		return runTrayCmd([]string{"--open"}, out, errOut)
	}
	return runTrayCmd(nil, out, errOut)
}

func dispatch(args []string, out, errOut io.Writer) int {
	if len(args) == 0 {
		return noArgRunner(out, errOut)
	}
	if args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		printUsage(out)
		return 0
	}
	name := args[0]
	for _, cmd := range commands() {
		if cmd.name == name {
			return cmd.run(args[1:], out, errOut)
		}
	}
	fmt.Fprintf(errOut, "unknown command: %s\n", name)
	printUsage(errOut)
	return 1
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage: g15ctrl <command> [args]")
	fmt.Fprintln(w, "Commands:")
	for _, cmd := range commands() {
		fmt.Fprintf(w, "  %-10s %s\n", cmd.name, cmd.desc)
	}
}

func main() {
	os.Exit(dispatch(os.Args[1:], os.Stdout, os.Stderr))
}
