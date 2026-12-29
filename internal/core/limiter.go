package core

import (
	"fmt"
	"sync"
	"time"
)

const (
	DefaultWriteMinInterval = 250 * time.Millisecond
	MinGModeCooldown        = 3 * time.Second
)

// Limiter enforces minimum intervals between writes and G-Mode toggles.
// Safe reset and failsafe paths bypass it by not calling Allow*.
type Limiter struct {
	mu               sync.Mutex
	now              func() time.Time
	writeMinInterval time.Duration
	gmodeCooldown    time.Duration
	lastWrite        time.Time
	lastGMode        time.Time
}

func NewLimiter(now func() time.Time) *Limiter {
	if now == nil {
		now = time.Now
	}
	return &Limiter{
		now:              now,
		writeMinInterval: DefaultWriteMinInterval,
		gmodeCooldown:    MinGModeCooldown,
	}
}

func (l *Limiter) AllowWrite() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.lastWrite.IsZero() {
		return nil
	}
	wait := l.writeMinInterval - l.now().Sub(l.lastWrite)
	if wait > 0 {
		return fmt.Errorf("write rate limited; retry in %s", wait.Round(time.Millisecond))
	}
	return nil
}

func (l *Limiter) RecordWrite() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lastWrite = l.now()
}

func (l *Limiter) AllowGMode() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.lastGMode.IsZero() {
		return nil
	}
	wait := l.gmodeCooldown - l.now().Sub(l.lastGMode)
	if wait > 0 {
		return fmt.Errorf("gmode cooldown active; retry in %s", wait.Round(time.Millisecond))
	}
	return nil
}

func (l *Limiter) RecordGMode() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lastGMode = l.now()
}
