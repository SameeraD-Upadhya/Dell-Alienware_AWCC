package core

import (
	"testing"
	"time"
)

func TestStaleTracker(t *testing.T) {
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	st := NewStaleTracker(6*time.Second, func() time.Time { return now })

	if st.IsStale() {
		t.Fatal("should not be stale immediately")
	}
	now = now.Add(5 * time.Second)
	if st.IsStale() {
		t.Fatal("should not be stale at 5s")
	}
	st.MarkValid()
	now = now.Add(5 * time.Second)
	if st.IsStale() {
		t.Fatal("should not be stale 5s after valid reading")
	}
	now = now.Add(1 * time.Second)
	if !st.IsStale() {
		t.Fatal("expected stale at 6s without valid reading")
	}
}
