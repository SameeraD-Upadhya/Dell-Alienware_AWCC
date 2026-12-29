package safety

// RunWatchdog blocks until waitParent returns. If wasClean reports true, it
// returns nil without calling onCrash; otherwise it invokes onCrash to restore
// the hardware to a safe state.
func RunWatchdog(waitParent func() error, wasClean func() bool, onCrash func() error) error {
	if err := waitParent(); err != nil {
		return onCrash()
	}
	if wasClean() {
		return nil
	}
	return onCrash()
}
