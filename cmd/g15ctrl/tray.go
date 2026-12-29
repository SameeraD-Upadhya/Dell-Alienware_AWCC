package main

import (
	"flag"
	"fmt"
	"io"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/tray"
)

func runTrayCmd(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("tray", flag.ContinueOnError)
	fs.SetOutput(errOut)
	autoOpen := fs.Bool("open", false, "Open dashboard in default browser on launch")
	if err := fs.Parse(args); err != nil {
		return 1
	}

	logf := func(format string, args ...any) {
		fmt.Fprintf(out, format+"\n", args...)
	}
	b, cleanup, err := openTrayBackend(logf)
	if err != nil {
		fmt.Fprintf(errOut, "tray: %v\n", err)
		return 1
	}
	defer cleanup()

	app := tray.NewApp(b, tray.Notify)
	launcher := newDashboardLauncher(trayDashboardAdapter{backend: b}, logf)
	defer launcher.Close()
	app.SetOpenDashboard(launcher.Open)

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
