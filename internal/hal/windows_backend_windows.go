//go:build windows

package hal

// NewWindowsBackend opens the AWCC WMI backend on a single locked COM thread.
func NewWindowsBackend() (*AWCCBackend, error) {
	call, closeFn, err := NewWindowsWMICaller()
	if err != nil {
		return nil, err
	}
	return NewAWCCBackend(call, closeFn), nil
}
