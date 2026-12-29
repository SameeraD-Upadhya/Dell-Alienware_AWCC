package hal

// AWCCBackend combines read-only AWCCReader and allowlisted WriteInvoker.
type AWCCBackend struct {
	*AWCCReader
	writer   *WriteInvoker
	readOnly bool
	closeFn  func() error
}

func NewAWCCBackend(call WMICaller, closeFn func() error) *AWCCBackend {
	return &AWCCBackend{
		AWCCReader: NewAWCCReader(call),
		writer:     NewWriteInvoker(call),
		closeFn:    closeFn,
	}
}

func (b *AWCCBackend) SetReadOnly(ro bool) {
	b.readOnly = ro
}

func (b *AWCCBackend) SetProfile(profileID byte) error {
	if b.readOnly {
		return ErrReadOnly
	}
	_, err := b.writer.Call(MethodThermalControl, 0x01, profileID, 0)
	return err
}

func (b *AWCCBackend) SetBoost(_, _ byte) error {
	if b.readOnly {
		return ErrReadOnly
	}
	return ErrUnsupported
}

func (b *AWCCBackend) ToggleGameShift() error {
	if b.readOnly {
		return ErrReadOnly
	}
	return ErrUnsupported
}

func (b *AWCCBackend) Close() error {
	if b.closeFn != nil {
		return b.closeFn()
	}
	return nil
}
