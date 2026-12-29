//go:build linux

package main

import (
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/ipc"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/safety"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/tray"
)

func openTrayBackend(_ func(string, ...any)) (tray.Backend, func(), error) {
	c, err := tray.NewLinuxIPCClient(ipc.DefaultSocketPath)
	if err != nil {
		return nil, nil, err
	}
	return c, func() { _ = c.Close() }, nil
}

func attachTrayHooks(app *tray.App, _ tray.Backend, _ func(string, ...any)) (func(), error) {
	stopShutdown := safety.WatchShutdown(func() {
		app.Quit()
	})
	return stopShutdown, nil
}
