package safety

import (
	"os"
	"os/signal"
	"sync"
	"syscall"
)

// WatchShutdown registers OS signal and platform console-close handlers that
// invoke onShutdown at most once. Call the returned stop func when done.
func WatchShutdown(onShutdown func()) func() {
	var once sync.Once
	trigger := func() {
		once.Do(onShutdown)
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	done := make(chan struct{})
	stopPlatform := registerConsoleCloseHandler(trigger)

	go func() {
		select {
		case <-sigCh:
			trigger()
		case <-done:
		}
	}()

	var stopOnce sync.Once
	return func() {
		stopOnce.Do(func() {
			signal.Stop(sigCh)
			stopPlatform()
			close(done)
		})
	}
}
