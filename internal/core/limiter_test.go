package core

import (
	"testing"
	"time"
)

func TestLimiter(t *testing.T) {
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	lim := NewLimiter(func() time.Time { return now })

	if err := lim.AllowWrite(); err != nil {
		t.Fatalf("first AllowWrite: %v", err)
	}
	lim.RecordWrite()
	now = now.Add(100 * time.Millisecond)
	if err := lim.AllowWrite(); err == nil {
		t.Fatal("expected write rate limit")
	}
	now = now.Add(200 * time.Millisecond)
	if err := lim.AllowWrite(); err != nil {
		t.Fatalf("expected write allowed after interval: %v", err)
	}

	if err := lim.AllowGMode(); err != nil {
		t.Fatalf("first AllowGMode: %v", err)
	}
	lim.RecordGMode()
	now = now.Add(2 * time.Second)
	if err := lim.AllowGMode(); err == nil {
		t.Fatal("expected G-Mode cooldown under 3s")
	}
	now = now.Add(1 * time.Second)
	if err := lim.AllowGMode(); err != nil {
		t.Fatalf("expected G-Mode allowed at 3s: %v", err)
	}
}
