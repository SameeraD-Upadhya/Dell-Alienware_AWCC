package hal

import "fmt"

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
	if _, err := b.writer.Call(MethodThermalControl, 0x01, profileID, 0); err != nil {
		return err
	}
	got, err := b.ReadProfile()
	if err != nil {
		return fmt.Errorf("read back profile after setting 0x%02X: %w", profileID, err)
	}
	if got != profileID {
		return fmt.Errorf("profile read-back mismatch: wrote 0x%02X, read 0x%02X", profileID, got)
	}
	return nil
}

func (b *AWCCBackend) SetBoost(fanID, boost byte) error {
	if b.readOnly {
		return ErrReadOnly
	}
	if _, err := b.writer.Call(MethodThermalControl, 0x02, fanID, boost); err != nil {
		return err
	}
	got, err := b.ReadBoost(fanID)
	if err != nil {
		return fmt.Errorf("read back boost for fan 0x%02X: %w", fanID, err)
	}
	if got != boost {
		return fmt.Errorf("boost read-back mismatch for fan 0x%02X: wrote %d, read %d", fanID, boost, got)
	}
	return nil
}

func (b *AWCCBackend) ToggleGameShift() error {
	if b.readOnly {
		return ErrReadOnly
	}
	before, err := b.ReadGameShift()
	if err != nil {
		return fmt.Errorf("read gameshift before toggle: %w", err)
	}
	if _, err := b.writer.Call(MethodGameShiftStatus, 0x01, 0, 0); err != nil {
		return err
	}
	after, err := b.ReadGameShift()
	if err != nil {
		return fmt.Errorf("read gameshift after toggle: %w", err)
	}
	if after == before {
		return fmt.Errorf("gameshift toggle read-back mismatch: remained %t", after)
	}
	return nil
}

func (b *AWCCBackend) Close() error {
	if b.closeFn != nil {
		return b.closeFn()
	}
	return nil
}
