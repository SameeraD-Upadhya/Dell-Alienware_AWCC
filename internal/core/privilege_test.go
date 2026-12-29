package core

import "testing"

func TestIsElevatedCallable(t *testing.T) {
	if _, err := IsElevated(); err != nil {
		t.Fatalf("IsElevated returned unexpected error: %v", err)
	}
}
