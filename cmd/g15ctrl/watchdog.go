package main

import (
	"flag"
	"fmt"
	"io"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/core"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/safety"
)

func runWatchdogCmd(args []string, _ io.Writer, errOut io.Writer) int {
	fs := flag.NewFlagSet("watchdog", flag.ContinueOnError)
	fs.SetOutput(errOut)
	pid := fs.Int("pid", 0, "Parent process ID to watch")
	event := fs.String("event", "", "Named clean-exit event")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if *pid <= 0 {
		fmt.Fprintln(errOut, "watchdog requires --pid > 0")
		return 1
	}

	var clean bool
	err := safety.RunWatchdog(
		func() error {
			c, err := safety.WaitParentAndCheckClean(*pid, *event)
			clean = c
			return err
		},
		func() bool { return clean },
		func() error {
			b, err := openBackend()
			if err != nil {
				return err
			}
			defer b.Close()
			caps, err := b.Discover()
			if err != nil {
				return err
			}
			return core.SafeReset(b, caps)
		},
	)
	if err != nil {
		fmt.Fprintf(errOut, "watchdog: %v\n", err)
		return 1
	}
	return 0
}
