package hal

import "sync"

// Mock is an in-memory Backend for tests and offline development.
type Mock struct {
	mu        sync.Mutex
	Caps      Capabilities
	Temps     map[byte]int
	RPMs      map[byte]int
	Profile   byte
	Boosts    map[byte]byte
	GameShift bool
	ReadOnly  bool

	FailSetProfile error
	FailSetBoost   error
	FailGameShift  error
	FailReadTemp   error
	FailReadRPM    error
	WriteCallLog   []string
}

func NewMock() *Mock {
	return &Mock{
		Caps: Capabilities{
			Fans: []Fan{
				{ID: 0x32, Name: "CPU Fan", Sensors: []byte{0x01}},
				{ID: 0x33, Name: "GPU Fan", Sensors: []byte{0x06}},
			},
			Sensors: []Sensor{
				{ID: 0x01, Name: "CPU"},
				{ID: 0x06, Name: "GPU"},
			},
			Profiles: []Profile{
				{ID: ProfileCustom, Name: "Custom"},
				{ID: 0xA0, Name: "Balanced"},
				{ID: ProfileGMode, Name: "G-Mode"},
			},
			BalancedID:   0xA0,
			HasBoost:     true,
			HasGameShift: true,
		},
		Temps:   map[byte]int{0x01: 45, 0x06: 40},
		RPMs:    map[byte]int{0x32: 2000, 0x33: 1800},
		Profile: 0xA0,
		Boosts:  map[byte]byte{0x32: 0, 0x33: 0},
	}
}

func (m *Mock) Discover() (Capabilities, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.Caps, nil
}

func (m *Mock) ReadTemp(sensorID byte) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.FailReadTemp != nil {
		return 0, m.FailReadTemp
	}
	v, ok := m.Temps[sensorID]
	if !ok {
		return 0, ErrNotFound
	}
	return v, nil
}

func (m *Mock) ReadRPM(fanID byte) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.FailReadRPM != nil {
		return 0, m.FailReadRPM
	}
	v, ok := m.RPMs[fanID]
	if !ok {
		return 0, ErrNotFound
	}
	return v, nil
}

func (m *Mock) ReadProfile() (byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.Profile, nil
}

func (m *Mock) ReadBoost(fanID byte) (byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.Caps.HasBoost {
		return 0, ErrUnsupported
	}
	v, ok := m.Boosts[fanID]
	if !ok {
		return 0, ErrNotFound
	}
	return v, nil
}

func (m *Mock) ReadGameShift() (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.Caps.HasGameShift {
		return false, ErrUnsupported
	}
	return m.GameShift, nil
}

func (m *Mock) SetProfile(profileID byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ReadOnly {
		return ErrReadOnly
	}
	if m.FailSetProfile != nil {
		return m.FailSetProfile
	}
	m.Profile = profileID
	m.WriteCallLog = append(m.WriteCallLog, "SetProfile")
	return nil
}

func (m *Mock) SetBoost(fanID, boost byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ReadOnly {
		return ErrReadOnly
	}
	if !m.Caps.HasBoost {
		return ErrUnsupported
	}
	if m.FailSetBoost != nil {
		return m.FailSetBoost
	}
	if _, ok := m.Boosts[fanID]; !ok {
		return ErrNotFound
	}
	m.Boosts[fanID] = boost
	m.WriteCallLog = append(m.WriteCallLog, "SetBoost")
	return nil
}

func (m *Mock) ToggleGameShift() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ReadOnly {
		return ErrReadOnly
	}
	if !m.Caps.HasGameShift {
		return ErrUnsupported
	}
	if m.FailGameShift != nil {
		return m.FailGameShift
	}
	m.GameShift = !m.GameShift
	m.WriteCallLog = append(m.WriteCallLog, "ToggleGameShift")
	return nil
}

func (m *Mock) Close() error {
	return nil
}
