package core

import (
	"fmt"
	"sync"
)

type State string

const (
	StateSafeAuto    State = "safe_auto"
	StateProfile     State = "profile"
	StateGMode       State = "gmode"
	StateCustomBoost State = "custom_boost"
	StateReadOnly    State = "read_only"
	StateFailsafe    State = "failsafe"
)

func (s State) isWriteState() bool {
	switch s {
	case StateProfile, StateGMode, StateCustomBoost, StateFailsafe:
		return true
	default:
		return false
	}
}

// Machine tracks the active thermal state and whether hardware has been modified
// since the last safe reset.
type Machine struct {
	mu    sync.Mutex
	state State
	dirty bool
}

func NewMachine() *Machine {
	return &Machine{state: StateSafeAuto}
}

func (m *Machine) State() State {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.state
}

func (m *Machine) Dirty() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.dirty
}

func (m *Machine) Transition(to State) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.state == StateReadOnly && to != StateReadOnly {
		return fmt.Errorf("cannot transition from %s to %s", m.state, to)
	}
	switch to {
	case StateSafeAuto, StateProfile, StateGMode, StateCustomBoost, StateReadOnly, StateFailsafe:
		m.state = to
		if to.isWriteState() {
			m.dirty = true
		}
		return nil
	default:
		return fmt.Errorf("unknown state: %q", to)
	}
}

func (m *Machine) MarkClean() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.dirty = false
}

// ClearReadOnly leaves StateReadOnly back to StateSafeAuto once the conflicting
// AWCC process has exited.
func (m *Machine) ClearReadOnly() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.state == StateReadOnly {
		m.state = StateSafeAuto
		m.dirty = false
	}
}
