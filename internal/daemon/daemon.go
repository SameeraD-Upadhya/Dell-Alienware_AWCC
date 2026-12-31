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
	Profile     byte
	GameShift   bool
	ReadOnly    bool
	AWCCProcess string
	Temps       map[byte]int
	RPMs        map[byte]int
	Boosts      map[byte]byte
	Charge      hal.ChargeStatus
}

// Service manages polling, AWCC conflict read-only locking, and safe reset lifecycle.
type Service struct {
	backend      hal.Backend
	charge       hal.ChargeBackend
	caps         hal.Capabilities
	machine      *core.Machine
	limiter      *core.Limiter
	pollInterval time.Duration
	awccCheck    func() (string, bool, error)
	logf         func(format string, args ...any)
	curveLoop    *core.CurveLoop
	failsafe     *core.Failsafe
	savedFS      hal.Snapshot
	onReadOnly   func()
	onWritable   func()
	onChanged    func()
	awccProcess  string

	pollMu    sync.Mutex
	initDone  bool
	pollCount uint64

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
		charge:       hal.NoopChargeBackend{},
		caps:         caps,
		machine:      core.NewMachine(),
		limiter:      core.NewLimiter(nil),
		pollInterval: pollInterval,
		awccCheck:    awccCheck,
		logf:         logf,
		curveLoop:    core.NewCurveLoop(core.DefaultCurve(), caps, nil),
		failsafe:     core.NewFailsafe(95, 87, 8, core.DefaultFailsafeHold, nil),
		latest: Status{
			Temps:  make(map[byte]int),
			RPMs:   make(map[byte]int),
			Boosts: make(map[byte]byte),
			Charge: hal.ChargeStatus{BatteryPct: -1},
		},
	}
}

// SetChargeBackend attaches the platform battery charge mode backend.
func (s *Service) SetChargeBackend(cb hal.ChargeBackend) {
	if cb == nil {
		cb = hal.NoopChargeBackend{}
	}
	s.mu.Lock()
	s.charge = cb
	s.mu.Unlock()
}

// SetChargeMode applies a battery charging mode and refreshes status immediately.
func (s *Service) SetChargeMode(mode hal.ChargeMode, customStart, customStop int) error {
	s.pollMu.Lock()
	s.mu.RLock()
	cb := s.charge
	s.mu.RUnlock()
	if err := cb.SetChargeMode(mode, customStart, customStop); err != nil {
		s.pollMu.Unlock()
		return err
	}
	s.pollLocked(true)
	s.pollMu.Unlock()
	s.notifyChanged()
	return nil
}

func (s *Service) Backend() hal.Backend   { return s.backend }
func (s *Service) Caps() hal.Capabilities { return s.caps }
func (s *Service) Machine() *core.Machine { return s.machine }
func (s *Service) Limiter() *core.Limiter { return s.limiter }

func (s *Service) ConfigureThermal(curve core.Curve, cpuLimit, gpuLimit, releaseOffset int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := curve.Validate(); err == nil {
		_ = s.curveLoop.SetCurve(curve)
	}
	s.failsafe = core.NewFailsafe(cpuLimit, gpuLimit, releaseOffset, core.DefaultFailsafeHold, nil)
}

func (s *Service) GetCurve() core.Curve {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.curveLoop.Curve()
}

func (s *Service) SetCurve(c core.Curve) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.curveLoop.SetCurve(c)
}

func (s *Service) FailsafeLimits() (cpuC, gpuC, releaseOffset int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.failsafe.Limits()
}

// SetOnReadOnly registers a callback invoked when the daemon enters read-only
// mode due to AWCC conflict detection (used on Windows to release the F17 hotkey).
func (s *Service) SetOnReadOnly(fn func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onReadOnly = fn
}

// SetOnWritable registers a callback invoked when AWCC exits and the daemon
// leaves read-only mode (used on Windows to re-register the F17 hotkey).
func (s *Service) SetOnWritable(fn func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onWritable = fn
}

// SetOnChanged registers a callback invoked after an explicit state mutation
// or forced PollNow so UI/tray views refresh immediately.
func (s *Service) SetOnChanged(fn func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onChanged = fn
}

func (s *Service) notifyChanged() {
	s.mu.RLock()
	fn := s.onChanged
	s.mu.RUnlock()
	if fn != nil {
		fn()
	}
}

func (s *Service) notifyReadOnly() {
	s.mu.RLock()
	fn := s.onReadOnly
	s.mu.RUnlock()
	if fn != nil {
		fn()
	}
}

func (s *Service) notifyWritable() {
	s.mu.RLock()
	fn := s.onWritable
	s.mu.RUnlock()
	if fn != nil {
		fn()
	}
}

func (s *Service) LatestStatus() Status {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := Status{
		Profile:     s.latest.Profile,
		GameShift:   s.latest.GameShift,
		ReadOnly:    s.latest.ReadOnly,
		AWCCProcess: s.latest.AWCCProcess,
		Temps:       make(map[byte]int, len(s.latest.Temps)),
		RPMs:        make(map[byte]int, len(s.latest.RPMs)),
		Boosts:      make(map[byte]byte, len(s.latest.Boosts)),
		Charge:      s.latest.Charge,
	}
	out.Charge.Modes = append([]hal.ChargeMode(nil), s.latest.Charge.Modes...)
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

// isSafeFirmwareState reports whether hardware is already in a standard
// firmware-managed profile with GameShift off and all fan boosts at 0.
func isSafeFirmwareState(b hal.Backend, caps hal.Capabilities) (byte, bool) {
	prof, err := b.ReadProfile()
	if err != nil {
		return 0, false
	}
	if prof == hal.ProfileGMode || prof == hal.ProfileCustom {
		return prof, false
	}
	known := caps.BalancedID != 0 && prof == caps.BalancedID
	if !known {
		for _, p := range caps.Profiles {
			if p.ID == prof {
				known = true
				break
			}
		}
	}
	if !known {
		return prof, false
	}
	if caps.HasGameShift {
		if gs, err := b.ReadGameShift(); err == nil && gs {
			return prof, false
		}
	}
	if caps.HasBoost {
		for _, f := range caps.Fans {
			if bv, err := b.ReadBoost(f.ID); err == nil && bv > 0 {
				return prof, false
			}
		}
	}
	return prof, true
}

// PollNow refreshes telemetry (including charging state) immediately.
func (s *Service) PollNow() {
	s.pollOnce(true)
	s.notifyChanged()
}

// SetProfile switches to a standard firmware thermal profile, cleanly leaving
// G-Mode or non-zero fan boost if active, and refreshes status immediately.
func (s *Service) SetProfile(id byte) error {
	s.pollMu.Lock()
	if s.machine.State() == core.StateReadOnly {
		s.pollMu.Unlock()
		return hal.ErrReadOnly
	}
	curProf, _ := s.backend.ReadProfile()
	inGMode := curProf == hal.ProfileGMode
	if !inGMode && s.caps.HasGameShift {
		if gs, err := s.backend.ReadGameShift(); err == nil && gs {
			inGMode = true
		}
	}
	if inGMode {
		if err := core.ExitGMode(s.backend, s.caps, hal.Snapshot{ProfileID: id}, s.limiter, true); err != nil {
			s.pollMu.Unlock()
			return err
		}
	} else {
		if s.caps.HasBoost {
			var needClear bool
			for _, f := range s.caps.Fans {
				if bv, err := s.backend.ReadBoost(f.ID); err == nil && bv > 0 {
					needClear = true
					break
				}
			}
			if needClear {
				if err := s.backend.SetProfile(hal.ProfileCustom); err != nil {
					s.pollMu.Unlock()
					return err
				}
				for _, f := range s.caps.Fans {
					if err := s.backend.SetBoost(f.ID, 0); err != nil {
						s.pollMu.Unlock()
						return err
					}
				}
			}
		}
		if err := s.backend.SetProfile(id); err != nil {
			s.pollMu.Unlock()
			return err
		}
	}
	if id == s.caps.BalancedID {
		_ = s.machine.Transition(core.StateSafeAuto)
	} else {
		_ = s.machine.Transition(core.StateProfile)
	}
	s.machine.MarkClean()
	s.pollLocked(false)
	s.pollMu.Unlock()
	s.notifyChanged()
	return nil
}

// InitSync runs the initial AWCC check, safe firmware profile sync (or reset
// if stuck in G-Mode/custom boost), and a full initial telemetry + charge poll.
// Calling it synchronously before opening UI prevents startup flicker.
func (s *Service) InitSync() {
	s.pollMu.Lock()
	defer s.pollMu.Unlock()
	if s.initDone {
		return
	}
	if name, running, err := s.awccCheck(); err == nil && running {
		s.logf("AWCC detected (%s) at startup; entering read-only mode", name)
		s.mu.Lock()
		s.awccProcess = name
		s.mu.Unlock()
		_ = s.machine.Transition(core.StateReadOnly)
		s.notifyReadOnly()
	} else if prof, safe := isSafeFirmwareState(s.backend, s.caps); safe {
		s.logf("synced active firmware profile 0x%02X", prof)
		if prof != s.caps.BalancedID {
			_ = s.machine.Transition(core.StateProfile)
		}
		s.machine.MarkClean()
	} else {
		if err := core.SafeReset(s.backend, s.caps); err != nil {
			s.logf("startup safe reset error: %v", err)
		}
		s.machine.MarkClean()
	}
	s.pollLocked(true)
	s.initDone = true
}

// Start runs InitSync (if not already called), then polls telemetry until ctx
// is canceled.
func (s *Service) Start(ctx context.Context) error {
	s.InitSync()

	ticker := time.NewTicker(s.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			s.checkAWCC()
			s.pollOnce(false)
		}
	}
}

func (s *Service) checkAWCC() {
	name, running, err := s.awccCheck()
	if err != nil {
		return
	}
	if s.machine.State() == core.StateReadOnly {
		if !running {
			s.logf("AWCC exited; resuming control")
			s.mu.Lock()
			s.awccProcess = ""
			s.mu.Unlock()
			s.machine.ClearReadOnly()
			s.notifyWritable()
		} else {
			s.mu.Lock()
			s.awccProcess = name
			s.mu.Unlock()
		}
		return
	}
	if !running {
		return
	}
	s.logf("AWCC detected (%s); switching to read-only mode", name)
	if s.machine.Dirty() {
		if err := core.SafeReset(s.backend, s.caps); err != nil {
			s.logf("safe reset before read-only lock failed: %v", err)
		}
		s.machine.MarkClean()
	}
	s.mu.Lock()
	s.awccProcess = name
	s.mu.Unlock()
	_ = s.machine.Transition(core.StateReadOnly)
	s.notifyReadOnly()
}

func (s *Service) pollOnce(forceCharge bool) {
	s.pollMu.Lock()
	defer s.pollMu.Unlock()
	s.pollLocked(forceCharge)
}

func (s *Service) pollLocked(forceCharge bool) {
	s.mu.RLock()
	awccProc := s.awccProcess
	cb := s.charge
	s.mu.RUnlock()

	prev := s.LatestStatus()
	st := Status{
		Profile:     prev.Profile,
		GameShift:   prev.GameShift,
		ReadOnly:    s.machine.State() == core.StateReadOnly,
		AWCCProcess: awccProc,
		Temps:       prev.Temps,
		RPMs:        prev.RPMs,
		Boosts:      prev.Boosts,
		Charge:      prev.Charge,
	}
	if st.Temps == nil {
		st.Temps = make(map[byte]int, len(s.caps.Sensors))
	}
	if st.RPMs == nil {
		st.RPMs = make(map[byte]int, len(s.caps.Fans))
	}
	if st.Boosts == nil {
		st.Boosts = make(map[byte]byte, len(s.caps.Fans))
	}

	if forceCharge || s.pollCount%3 == 0 || !prev.Charge.Supported {
		if ch, err := cb.ReadCharge(); err == nil {
			if ch.Supported || !prev.Charge.Supported {
				st.Charge = ch
			}
		}
	}
	s.pollCount++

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

	if s.machine.State() != core.StateReadOnly && len(s.caps.Sensors) > 0 {
		s.stepThermal(st.Temps)
	}
}

func (s *Service) stepThermal(rawTemps map[byte]int) {
	var cpuC, gpuC int
	if len(s.caps.Sensors) >= 1 {
		cpuC = rawTemps[s.caps.Sensors[0].ID]
	}
	if len(s.caps.Sensors) >= 2 {
		gpuC = rawTemps[s.caps.Sensors[1].ID]
	}

	s.mu.Lock()
	engage, release := s.failsafe.Evaluate(cpuC, gpuC)
	s.mu.Unlock()

	if engage {
		s.logf("thermal failsafe engaged (cpu=%dC gpu=%dC); entering G-Mode", cpuC, gpuC)
		saved, err := core.EnterGMode(s.backend, s.caps, s.limiter, true)
		if err != nil {
			s.logf("failsafe EnterGMode error: %v", err)
			return
		}
		s.savedFS = saved
		_ = s.machine.Transition(core.StateFailsafe)
		return
	}
	if release {
		s.logf("thermal failsafe released (cpu=%dC gpu=%dC)", cpuC, gpuC)
		if err := core.ExitGMode(s.backend, s.caps, s.savedFS, s.limiter, true); err != nil {
			s.logf("failsafe ExitGMode error: %v", err)
		}
		_ = s.machine.Transition(core.StateSafeAuto)
		return
	}

	if s.machine.State() == core.StateFailsafe {
		return
	}

	s.mu.Lock()
	applied, stale, err := s.curveLoop.Step(s.backend, s.caps, rawTemps)
	s.mu.Unlock()
	if err != nil {
		s.logf("curve loop error: %v", err)
		return
	}
	if stale {
		s.logf("stale sensors; reset to safe auto")
		_ = s.machine.Transition(core.StateSafeAuto)
		s.machine.MarkClean()
		return
	}
	if len(applied) > 0 {
		_ = s.machine.Transition(core.StateCustomBoost)
	}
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
	s.pollOnce(true)
}

func (s *Service) Shutdown() {
	if s.machine.State() == core.StateReadOnly {
		return
	}
	st := s.machine.State()
	needReset := st == core.StateGMode || st == core.StateCustomBoost || st == core.StateFailsafe
	if !needReset {
		if _, safe := isSafeFirmwareState(s.backend, s.caps); !safe {
			needReset = true
		}
	}
	if !needReset {
		s.logf("shutdown; preserving active firmware profile")
		return
	}
	s.logf("shutdown; resetting active boost/G-Mode to safe state")
	if err := core.SafeReset(s.backend, s.caps); err != nil {
		s.logf("shutdown safe reset error: %v", err)
	}
	_ = s.machine.Transition(core.StateSafeAuto)
	s.machine.MarkClean()
}
