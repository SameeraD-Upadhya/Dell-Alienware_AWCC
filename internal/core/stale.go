package core

import (
	"sync"
	"time"
)

const DefaultStaleTimeout = 6 * time.Second

// StaleTracker reports whether no valid sensor reading has arrived within timeout.
type StaleTracker struct {
	mu        sync.Mutex
	now       func() time.Time
	timeout   time.Duration
	lastValid time.Time
}

func NewStaleTracker(timeout time.Duration, now func() time.Time) *StaleTracker {
	if timeout <= 0 {
		timeout = DefaultStaleTimeout
	}
	if now == nil {
		now = time.Now
	}
	return &StaleTracker{
		now:       now,
		timeout:   timeout,
		lastValid: now(),
	}
}

func (s *StaleTracker) MarkValid() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastValid = s.now()
}

func (s *StaleTracker) IsStale() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.now().Sub(s.lastValid) >= s.timeout
}
