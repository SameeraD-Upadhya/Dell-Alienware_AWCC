package core

import "testing"

func TestMachineTransitions(t *testing.T) {
	m := NewMachine()
	if m.State() != StateSafeAuto || m.Dirty() {
		t.Fatalf("unexpected initial state: %s dirty=%t", m.State(), m.Dirty())
	}

	if err := m.Transition(StateProfile); err != nil {
		t.Fatalf("Transition(StateProfile): %v", err)
	}
	if !m.Dirty() {
		t.Fatal("expected dirty after entering write state")
	}

	if err := m.Transition(StateGMode); err != nil {
		t.Fatalf("Transition(StateGMode): %v", err)
	}
	if err := m.Transition(StateFailsafe); err != nil {
		t.Fatalf("Transition(StateFailsafe): %v", err)
	}
	if err := m.Transition(StateSafeAuto); err != nil {
		t.Fatalf("Transition(StateSafeAuto): %v", err)
	}
	m.MarkClean()
	if m.Dirty() {
		t.Fatal("expected clean after MarkClean")
	}

	if err := m.Transition(StateReadOnly); err != nil {
		t.Fatalf("Transition(StateReadOnly): %v", err)
	}
	if err := m.Transition(StateProfile); err == nil {
		t.Fatal("expected error leaving StateReadOnly")
	}
	if err := m.Transition(StateSafeAuto); err == nil {
		t.Fatal("expected error leaving StateReadOnly to StateSafeAuto")
	}
	if err := m.Transition(State("bogus")); err == nil {
		t.Fatal("expected error for unknown state")
	}

	m.ClearReadOnly()
	if m.State() != StateSafeAuto || m.Dirty() {
		t.Fatalf("expected StateSafeAuto clean after ClearReadOnly, got %s dirty=%t", m.State(), m.Dirty())
	}
	if err := m.Transition(StateProfile); err != nil {
		t.Fatalf("expected transitions allowed after ClearReadOnly, got %v", err)
	}
}
