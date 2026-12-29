//go:build linux

package safety

import (
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

const resumeJumpThreshold = 5 * time.Second

// DetectResumeJump reports whether wall-clock time jumped ahead of monotonic
// elapsed time by more than resumeJumpThreshold, indicating host sleep/resume.
func DetectResumeJump(prevWall, curWall time.Time, monoElapsed time.Duration) bool {
	wallElapsed := curWall.Round(0).Sub(prevWall.Round(0))
	return wallElapsed-monoElapsed > resumeJumpThreshold
}

// StartPowerMonitor listens for SIGUSR1 (pre-suspend hook) and detects resume
// via wall-clock vs monotonic clock jump.
func StartPowerMonitor(onSuspend, onResume func()) (func(), error) {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGUSR1)

	done := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()

		prevWall := time.Now()
		prevMono := time.Now()

		for {
			select {
			case <-done:
				return
			case <-sigCh:
				HandlePowerEvent(PowerSuspend, onSuspend, onResume)
			case cur := <-ticker.C:
				monoElapsed := cur.Sub(prevMono)
				if DetectResumeJump(prevWall, cur, monoElapsed) {
					HandlePowerEvent(PowerResume, onSuspend, onResume)
				}
				prevWall = cur
				prevMono = cur
			}
		}
	}()

	var stopOnce sync.Once
	return func() {
		stopOnce.Do(func() {
			signal.Stop(sigCh)
			close(done)
			wg.Wait()
		})
	}, nil
}
