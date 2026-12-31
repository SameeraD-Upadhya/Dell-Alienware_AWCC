package main

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/safety"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/tray"
)

func runTrayCmd(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("tray", flag.ContinueOnError)
	fs.SetOutput(errOut)
	autoOpen := fs.Bool("open", false, "Open G15Ctrl UI on launch")
	if err := fs.Parse(args); err != nil {
		return 1
	}

	logf := func(format string, args ...any) {
		fmt.Fprintf(out, format+"\n", args...)
	}
	b, cleanup, err := openTrayBackend(logf)
	if err != nil {
		if errors.Is(err, safety.ErrAlreadyRunning) && *autoOpen && safety.SignalShowWindow() {
			return 0
		}
		fmt.Fprintf(errOut, "tray: %v\n", err)
		return 1
	}
	defer cleanup()

	app := tray.NewApp(b, tray.Notify)
	launcher := newDashboardLauncher(trayDashboardAdapter{backend: b}, logf)
	defer launcher.Close()
	app.SetOpenLabel(openMenuLabel())
	app.SetOpenDashboard(launcher.Open)

	if stopShow, err := safety.WatchShowWindow(launcher.Open); err == nil {
		defer stopShow()
	}

	stopHooks, err := attachTrayHooks(app, b, logf)
	if err != nil {
		fmt.Fprintf(errOut, "tray hooks: %v\n", err)
		return 1
	}
	defer stopHooks()

	if *autoOpen {
		go launcher.Open()
	}

	app.Run()
	return 0
}
