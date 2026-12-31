//go:build !windows

package safety

// SignalShowWindow is a no-op outside Windows.
func SignalShowWindow() bool {
	return false
}

// WatchShowWindow is a no-op outside Windows.
func WatchShowWindow(_ func()) (func(), error) {
	return func() {}, nil
}
