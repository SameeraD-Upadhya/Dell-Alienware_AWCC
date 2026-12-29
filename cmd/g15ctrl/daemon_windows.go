//go:build windows

package main

import (
	"context"
	"os"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/daemon"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/safety"
)

func startDaemonPlatformHooks(_ context.Context, svc *daemon.Service, logf func(string, ...any)) (func(), error) {
	ev, err := safety.NewCleanExitEvent("")
	if err != nil {
		return nil, err
	}

	if _, err := safety.SpawnWatchdog(os.Getpid(), ev.Name()); err != nil {
		_ = ev.Close()
		return nil, err
	}

	stopPower, err := safety.StartPowerMonitor(svc.HandleSuspend, svc.HandleResume)
	if err != nil {
		logf("warning: power monitor unavailable: %v", err)
		stopPower = func() {}
	}

	return func() {
		stopPower()
		_ = ev.Signal()
		_ = ev.Close()
	}, nil
}
