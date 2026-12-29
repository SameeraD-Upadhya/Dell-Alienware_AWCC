//go:build !windows

package safety

import (
	"errors"
	"os/exec"
)

var errWatchdogWindowsOnly = errors.New("watchdog process is only used on Windows; Linux uses systemd ExecStopPost")

type CleanExitEvent struct{}

func NewCleanExitEvent(_ string) (*CleanExitEvent, error) {
	return nil, errWatchdogWindowsOnly
}

func (e *CleanExitEvent) Name() string  { return "" }
func (e *CleanExitEvent) Signal() error { return nil }
func (e *CleanExitEvent) Close() error  { return nil }

func SpawnWatchdog(_ int, _ string) (*exec.Cmd, error) {
	return nil, errWatchdogWindowsOnly
}

func WaitParentAndCheckClean(_ int, _ string) (bool, error) {
	return false, errWatchdogWindowsOnly
}
