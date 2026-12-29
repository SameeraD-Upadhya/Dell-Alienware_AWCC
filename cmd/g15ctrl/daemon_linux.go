//go:build linux

package main

import (
	"context"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/daemon"
)

func startDaemonPlatformHooks(_ context.Context, _ *daemon.Service, _ func(string, ...any)) (func(), error) {
	return func() {}, nil
}
