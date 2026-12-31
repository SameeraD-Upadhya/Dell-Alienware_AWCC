package main

import (
	"context"
	"fmt"
	"io"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/daemon"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/safety"
)

func runDaemonCmd(_ []string, out, errOut io.Writer) int {
	if elevated, err := elevatedCheck(); err != nil || !elevated {
		fmt.Fprintln(errOut, "elevated privileges required to run daemon")
		return 1
	}

	lock, err := safety.AcquireLock("")
	if err != nil {
		fmt.Fprintf(errOut, "acquire lock: %v\n", err)
		return 1
	}
	defer lock.Release()

	b, err := openBackend()
	if err != nil {
		fmt.Fprintf(errOut, "open backend: %v\n", err)
		return 1
	}
	defer b.Close()

	caps, err := b.Discover()
	if err != nil {
		fmt.Fprintf(errOut, "discover: %v\n", err)
		return 1
	}

	logf := func(format string, args ...any) {
		fmt.Fprintf(out, format+"\n", args...)
	}

	svc := daemon.NewService(b, caps, daemon.DefaultPollInterval, awccCheck, logf)
	cb := hal.OpenPlatformChargeBackend()
	defer cb.Close()
	svc.SetChargeBackend(cb)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	stopShutdown := safety.WatchShutdown(func() {
		logf("signal received; stopping daemon")
		cancel()
	})
	defer stopShutdown()

	cleanupPlatform, err := startDaemonPlatformHooks(ctx, svc, logf)
	if err != nil {
		fmt.Fprintf(errOut, "platform hooks: %v\n", err)
		return 1
	}
	defer cleanupPlatform()

	logf("g15ctrl daemon started (version %s)", version)
	if err := svc.Start(ctx); err != nil {
		fmt.Fprintf(errOut, "daemon error: %v\n", err)
		return 1
	}
	svc.Shutdown()
	logf("g15ctrl daemon stopped cleanly")
	return 0
}
