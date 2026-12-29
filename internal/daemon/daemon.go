package daemon

import (
	"context"
	"sync"
	"time"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/core"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

const DefaultPollInterval = 2 * time.Second

// Status is a thread-safe snapshot of the daemon's latest telemetry and state.
type Status struct {
	Profile   byte
	GameShift bool
	ReadOnly  bool
	Temps     map[byte]int
	RPMs      map[byte]int
	Boosts    map[byte]byte
}

// Service manages polling, AWCC conflict read-only locking, and safe reset lifecycle.
type Service struct {
	backend      hal.Backend
	caps         hal.Capabilities
	machine      *core.Machine
	limiter      *core.Limiter
	pollInterval time.Duration
	awccCheck    func() (string, bool, error)
	logf         func(format string, args ...any)

	mu     sync.RWMutex
	latest Status
}

func NewService(
	b hal.Backend,
	caps hal.Capabilities,
	pollInterval time.Duration,
	awccCheck func() (string, bool, error),
	logf func(format string, args ...any),
) *Service {
	if pollInterval <= 0 {
		pollInterval = DefaultPollInterval
	}
	if awccCheck == nil {
		awccCheck = core.IsAWCCRunning
	}
	if logf == nil {
		logf = func(string, ...any) {}
	}
	return &Service{
		backend:      b,
		caps:         caps,
		machine:      core.NewMachine(),
		limiter:      core.NewLimiter(nil),
		pollInterval: pollInterval,
		awccCheck:    awccCheck,
		logf:         logf,
		latest: Status{
			Temps:  make(map[byte]int),
			RPMs:   make(map[byte]int),
			Boosts: make(map[byte]byte),
		},
	}
}

func (s *Service) Backend() hal.Backend   { return s.backend }
func (s *Service) Caps() hal.Capabilities { return s.caps }
func (s *Service) Machine() *core.Machine { return s.machine }
func (s *Service) Limiter() *core.Limiter { return s.limiter }

func (s *Service) LatestStatus() Status {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := Status{
		Profile:   s.latest.Profile,
		GameShift: s.latest.GameShift,
		ReadOnly:  s.latest.ReadOnly,
		Temps:     make(map[byte]int, len(s.latest.Temps)),
		RPMs:      make(map[byte]int, len(s.latest.RPMs)),
		Boosts:    make(map[byte]byte, len(s.latest.Boosts)),
	}
	for k, v := range s.latest.Temps {
		out.Temps[k] = v
	}
	for k, v := range s.latest.RPMs {
		out.RPMs[k] = v
	}
	for k, v := range s.latest.Boosts {
		out.Boosts[k] = v
	}
	return out
}

// Start resets hardware to safe auto (unless AWCC is already running), then
// polls telemetry until ctx is canceled.
func (s *Service) Start(ctx context.Context) error {
	if name, running, err := s.awccCheck(); err == nil && running {
		s.logf("AWCC detected (%s) at startup; entering read-only mode", name)
		_ = s.machine.Transition(core.StateReadOnly)
	} else {
		if err := core.SafeReset(s.backend, s.caps); err != nil {
			s.logf("startup safe reset error: %v", err)
		}
		s.machine.MarkClean()
	}

	s.pollOnce()

	ticker := time.NewTicker(s.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			s.checkAWCC()
			s.pollOnce()
		}
	}
}

func (s *Service) checkAWCC() {
	if s.machine.State() == core.StateReadOnly {
		return
	}
	name, running, err := s.awccCheck()
	if err != nil || !running {
		return
	}
	s.logf("AWCC detected (%s); switching to read-only mode", name)
	if s.machine.Dirty() {
		if err := core.SafeReset(s.backend, s.caps); err != nil {
			s.logf("safe reset before read-only lock failed: %v", err)
		}
		s.machine.MarkClean()
	}
	_ = s.machine.Transition(core.StateReadOnly)
}

func (s *Service) pollOnce() {
	st := Status{
		ReadOnly: s.machine.State() == core.StateReadOnly,
		Temps:    make(map[byte]int, len(s.caps.Sensors)),
		RPMs:     make(map[byte]int, len(s.caps.Fans)),
		Boosts:   make(map[byte]byte, len(s.caps.Fans)),
	}
	if prof, err := s.backend.ReadProfile(); err == nil {
		st.Profile = prof
	}
	if s.caps.HasGameShift {
		if gs, err := s.backend.ReadGameShift(); err == nil {
			st.GameShift = gs
		}
	}
	for _, sen := range s.caps.Sensors {
		if v, err := s.backend.ReadTemp(sen.ID); err == nil {
			st.Temps[sen.ID] = v
		}
	}
	for _, fan := range s.caps.Fans {
		if v, err := s.backend.ReadRPM(fan.ID); err == nil {
			st.RPMs[fan.ID] = v
		}
		if s.caps.HasBoost {
			if v, err := s.backend.ReadBoost(fan.ID); err == nil {
				st.Boosts[fan.ID] = v
			}
		}
	}
	s.mu.Lock()
	s.latest = st
	s.mu.Unlock()
}

func (s *Service) HandleSuspend() {
	if s.machine.State() == core.StateReadOnly {
		return
	}
	s.logf("suspend detected; resetting to safe state")
	if err := core.SafeReset(s.backend, s.caps); err != nil {
		s.logf("suspend safe reset error: %v", err)
	}
	_ = s.machine.Transition(core.StateSafeAuto)
	s.machine.MarkClean()
}

func (s *Service) HandleResume() {
	s.logf("resume detected; refreshing status")
	if caps, err := s.backend.Discover(); err == nil {
		s.caps = caps
	}
	s.pollOnce()
}

func (s *Service) Shutdown() {
	if s.machine.State() == core.StateReadOnly {
		return
	}
	s.logf("shutdown; resetting to safe state")
	if err := core.SafeReset(s.backend, s.caps); err != nil {
		s.logf("shutdown safe reset error: %v", err)
	}
	_ = s.machine.Transition(core.StateSafeAuto)
	s.machine.MarkClean()
}
