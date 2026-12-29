//go:build !windows

package safety

func registerConsoleCloseHandler(_ func()) func() {
	return func() {}
}
