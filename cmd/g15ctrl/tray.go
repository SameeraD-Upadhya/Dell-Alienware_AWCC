package main

import (
	"fmt"
	"io"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/tray"
)

func runTrayCmd(_ []string, out, errOut io.Writer) int {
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

	app.Run()
	return 0
}
