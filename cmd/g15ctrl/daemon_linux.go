//go:build linux

package main

import (
	"context"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/daemon"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/safety"
)

func startDaemonPlatformHooks(_ context.Context, svc *daemon.Service, logf func(string, ...any)) (func(), error) {
	stopPower, err := safety.StartPowerMonitor(svc.HandleSuspend, svc.HandleResume)
	if err != nil {
		logf("warning: power monitor unavailable: %v", err)
		stopPower = func() {}
	}
	return stopPower, nil
}
