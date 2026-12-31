package hal

import "sync"

// MockCharge is an in-memory ChargeBackend for tests and offline development.
type MockCharge struct {
	mu          sync.Mutex
	Status      ChargeStatus
	FailRead    error
	FailSet     error
	WriteLog    []string
	SetReadOnly bool
}

func NewMockCharge() *MockCharge {
	return &MockCharge{
		Status: ChargeStatus{
			Supported: true,
			Mode:      ChargeModeAdaptive,
			Modes: []ChargeMode{
				ChargeModeAdaptive,
				ChargeModeAlwaysAC,
				ChargeModeExpress,
				ChargeModeStandard,
				ChargeModeCustom,
			},
			CustomStart: 70,
			CustomStop:  80,
			MinStart:    DefaultMinChargeStart,
			MaxStart:    DefaultMaxChargeStart,
			MinStop:     DefaultMinChargeStop,
			MaxStop:     DefaultMaxChargeStop,
			BatteryPct:  82,
			ACOnline:    true,
			Charging:    false,
		},
	}
}

func (m *MockCharge) ReadCharge() (ChargeStatus, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.FailRead != nil {
		return ChargeStatus{}, m.FailRead
	}
	out := m.Status
	out.Modes = append([]ChargeMode(nil), m.Status.Modes...)
	return out, nil
}

func (m *MockCharge) SetChargeMode(mode ChargeMode, customStart, customStop int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.SetReadOnly {
		return ErrReadOnly
	}
	if m.FailSet != nil {
		return m.FailSet
	}
	caps := ChargeCapabilities{
		Supported: m.Status.Supported,
		Modes:     m.Status.Modes,
		MinStart:  m.Status.MinStart,
		MaxStart:  m.Status.MaxStart,
		MinStop:   m.Status.MinStop,
		MaxStop:   m.Status.MaxStop,
	}
	if err := ValidateChargeRequest(caps, mode, customStart, customStop); err != nil {
		return err
	}
	m.Status.Mode = mode
	if mode == ChargeModeCustom {
		m.Status.CustomStart = customStart
		m.Status.CustomStop = customStop
	}
	m.WriteLog = append(m.WriteLog, string(mode))
	return nil
}

func (m *MockCharge) Close() error {
	return nil
}
