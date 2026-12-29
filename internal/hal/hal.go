package hal

import "errors"

var (
	ErrUnsupported = errors.New("operation not supported")
	ErrReadOnly    = errors.New("backend is read-only")
	ErrNotFound    = errors.New("resource not found")
)

const (
	ProfileCustom byte = 0x00
	ProfileGMode  byte = 0xAB
)

type Fan struct {
	ID      byte
	Name    string
	Sensors []byte
}

type Sensor struct {
	ID   byte
	Name string
}

type Profile struct {
	ID   byte
	Name string
}

type Capabilities struct {
	Fans         []Fan
	Sensors      []Sensor
	Profiles     []Profile
	BalancedID   byte
	HasBoost     bool
	HasGameShift bool
}

type Snapshot struct {
	ProfileID byte
	Boosts    map[byte]byte
	GameShift bool
}

// Reader exposes read-only hardware discovery and telemetry.
type Reader interface {
	Discover() (Capabilities, error)
	ReadTemp(sensorID byte) (int, error)
	ReadRPM(fanID byte) (int, error)
	ReadProfile() (byte, error)
	ReadBoost(fanID byte) (byte, error)
	ReadGameShift() (bool, error)
}

// Writer exposes allowlisted thermal write operations.
type Writer interface {
	SetProfile(profileID byte) error
	SetBoost(fanID, boost byte) error
	ToggleGameShift() error
}

// Backend combines read and write thermal operations.
type Backend interface {
	Reader
	Writer
	Close() error
}
