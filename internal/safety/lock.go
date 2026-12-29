package safety

import "errors"

// ErrAlreadyRunning is returned when another G15Ctrl instance holds the lock.
var ErrAlreadyRunning = errors.New("another g15ctrl instance is already running")
