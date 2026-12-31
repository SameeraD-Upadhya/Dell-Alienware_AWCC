package daemon

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/core"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

func TestServiceLifecycleAndAWCCConflict(t *testing.T) {
	m := hal.NewMock()
	m.Profile = hal.ProfileGMode
	m.GameShift = true

	var awccOn atomic.Bool
	svc := NewService(m, m.Caps, 20*time.Millisecond, func() (string, bool, error) {
		if awccOn.Load() {
			return "AWCC.exe", true, nil
		}
		return "", false, nil
	}, nil)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- svc.Start(ctx)
	}()

	time.Sleep(40 * time.Millisecond)
	if m.Profile != m.Caps.BalancedID || m.GameShift {
		t.Fatalf("expected startup SafeReset, got prof=0x%02X gs=%t", m.Profile, m.GameShift)
	}

	// Simulate user entering G-Mode, then AWCC starting.
	m.Profile = hal.ProfileGMode
	m.GameShift = true
	_ = svc.Machine().Transition(core.StateGMode)
	awccOn.Store(true)

	time.Sleep(60 * time.Millisecond)
	if svc.Machine().State() != core.StateReadOnly {
		t.Fatalf("expected StateReadOnly after AWCC started, got %s", svc.Machine().State())
	}
	if m.Profile != m.Caps.BalancedID || m.GameShift {
		t.Fatalf("expected single SafeReset when AWCC appeared, got prof=0x%02X gs=%t", m.Profile, m.GameShift)
	}

	// Once read-only, Shutdown must not issue writes.
	writesBefore := len(m.WriteCallLog)
	svc.Shutdown()
	if len(m.WriteCallLog) != writesBefore {
		t.Fatal("read-only shutdown must not write to hardware")
	}

	cancel()
	if err := <-done; err != nil {
		t.Fatalf("Start returned error: %v", err)
	}
}

func TestServiceSuspendAndShutdownReset(t *testing.T) {
	m := hal.NewMock()
	svc := NewService(m, m.Caps, 50*time.Millisecond, func() (string, bool, error) {
		return "", false, nil
	}, nil)

	m.Profile = hal.ProfileGMode
	m.GameShift = true
	svc.HandleSuspend()
	if m.Profile != m.Caps.BalancedID || m.GameShift {
		t.Fatalf("expected suspend reset, got prof=0x%02X gs=%t", m.Profile, m.GameShift)
	}

	m.Profile = hal.ProfileGMode
	m.GameShift = true
	_ = svc.Machine().Transition(core.StateGMode)
	svc.Shutdown()
	if m.Profile != m.Caps.BalancedID || m.GameShift {
		t.Fatalf("expected shutdown reset from G-Mode, got prof=0x%02X gs=%t", m.Profile, m.GameShift)
	}

	m.Profile = hal.ProfileCustom
	m.Boosts[0x32] = 50
	_ = svc.Machine().Transition(core.StateCustomBoost)
	svc.Shutdown()
	if m.Profile != m.Caps.BalancedID || m.Boosts[0x32] != 0 {
		t.Fatalf("expected shutdown reset from CustomBoost, got prof=0x%02X boost=%d", m.Profile, m.Boosts[0x32])
	}
}

func TestServicePreservesActiveFirmwareProfileOnStartAndShutdown(t *testing.T) {
	m := hal.NewMock()
	m.Caps.Profiles = append(m.Caps.Profiles, hal.Profile{ID: 0xA1, Name: "Performance"})
	m.Profile = 0xA1
	m.GameShift = false

	svc := NewService(m, m.Caps, 20*time.Millisecond, func() (string, bool, error) {
		return "", false, nil
	}, nil)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- svc.Start(ctx) }()

	time.Sleep(40 * time.Millisecond)
	if len(m.WriteCallLog) != 0 {
		t.Fatalf("expected zero writes on startup for safe firmware profile, got %v", m.WriteCallLog)
	}
	if m.Profile != 0xA1 || svc.LatestStatus().Profile != 0xA1 {
		t.Fatalf("expected synced profile 0xA1, got mock=0x%02X status=0x%02X", m.Profile, svc.LatestStatus().Profile)
	}
	if svc.Machine().State() != core.StateProfile || svc.Machine().Dirty() {
		t.Fatalf("expected clean StateProfile, got state=%s dirty=%t", svc.Machine().State(), svc.Machine().Dirty())
	}

	svc.Shutdown()
	if len(m.WriteCallLog) != 0 || m.Profile != 0xA1 {
		t.Fatalf("expected shutdown to preserve 0xA1 with zero writes, got prof=0x%02X writes=%v", m.Profile, m.WriteCallLog)
	}

	cancel()
	if err := <-done; err != nil {
		t.Fatalf("Start returned error: %v", err)
	}
}

func TestServiceSetProfileFromGModeAndInstantSync(t *testing.T) {
	m := hal.NewMock()
	m.Caps.Profiles = append(m.Caps.Profiles, hal.Profile{ID: 0xA1, Name: "Performance"})
	m.Profile = hal.ProfileGMode
	m.GameShift = true

	svc := NewService(m, m.Caps, 5*time.Second, func() (string, bool, error) {
		return "", false, nil
	}, nil)
	_ = svc.Machine().Transition(core.StateGMode)

	if err := svc.SetProfile(0xA1); err != nil {
		t.Fatalf("SetProfile(0xA1): %v", err)
	}
	if m.Profile != 0xA1 || m.GameShift {
		t.Fatalf("expected 0xA1 with gameshift off, got prof=0x%02X gs=%t", m.Profile, m.GameShift)
	}
	st := svc.LatestStatus()
	if st.Profile != 0xA1 || st.GameShift {
		t.Fatalf("expected instant status sync to 0xA1, got %+v", st)
	}
	if svc.Machine().State() != core.StateProfile || svc.Machine().Dirty() {
		t.Fatalf("expected clean StateProfile, got state=%s dirty=%t", svc.Machine().State(), svc.Machine().Dirty())
	}
}

func TestServiceChargeModeSync(t *testing.T) {
	m := hal.NewMock()
	mc := hal.NewMockCharge()
	svc := NewService(m, m.Caps, 5*time.Second, func() (string, bool, error) {
		return "", false, nil
	}, nil)
	svc.SetChargeBackend(mc)

	if err := svc.SetChargeMode(hal.ChargeModeCustom, 60, 80); err != nil {
		t.Fatalf("SetChargeMode: %v", err)
	}
	st := svc.LatestStatus()
	if !st.Charge.Supported || st.Charge.Mode != hal.ChargeModeCustom || st.Charge.CustomStart != 60 || st.Charge.CustomStop != 80 {
		t.Fatalf("expected synced custom charge status, got %+v", st.Charge)
	}
}

func TestServiceInitSyncPopulatesBeforeStart(t *testing.T) {
	m := hal.NewMock()
	m.Caps.Profiles = append(m.Caps.Profiles, hal.Profile{ID: 0xA1, Name: "Performance"})
	m.Profile = 0xA1
	mc := hal.NewMockCharge()
	mc.Status.Mode = hal.ChargeModeStandard

	svc := NewService(m, m.Caps, 5*time.Second, func() (string, bool, error) {
		return "", false, nil
	}, nil)
	svc.SetChargeBackend(mc)

	svc.InitSync()
	st := svc.LatestStatus()
	if st.Profile != 0xA1 {
		t.Fatalf("expected InitSync profile 0xA1, got 0x%02X", st.Profile)
	}
	if !st.Charge.Supported || st.Charge.Mode != hal.ChargeModeStandard {
		t.Fatalf("expected InitSync charge Standard, got %+v", st.Charge)
	}
}

func TestServicePollPreservesLastGoodOnTransientError(t *testing.T) {
	m := hal.NewMock()
	mc := hal.NewMockCharge()
	svc := NewService(m, m.Caps, 5*time.Second, func() (string, bool, error) {
		return "", false, nil
	}, nil)
	svc.SetChargeBackend(mc)
	svc.InitSync()

	// Inject transient failures; last-good profile, temp, and charge must persist.
	m.FailReadTemp = hal.ErrNotFound
	mc.FailRead = hal.ErrNotFound
	svc.PollNow()

	st := svc.LatestStatus()
	if st.Profile != m.Caps.BalancedID {
		t.Fatalf("expected preserved profile 0x%02X, got 0x%02X", m.Caps.BalancedID, st.Profile)
	}
	if !st.Charge.Supported || st.Charge.Mode != hal.ChargeModeAdaptive {
		t.Fatalf("expected preserved charge status, got %+v", st.Charge)
	}
	if st.Temps[0x01] != 45 {
		t.Fatalf("expected preserved CPU temp 45, got %d", st.Temps[0x01])
	}
}

func TestServiceCallsOnReadOnlyCallback(t *testing.T) {
	m := hal.NewMock()
	var awccOn atomic.Bool
	var notified atomic.Int32

	svc := NewService(m, m.Caps, 20*time.Millisecond, func() (string, bool, error) {
		if awccOn.Load() {
			return "AWCC.exe", true, nil
		}
		return "", false, nil
	}, nil)
	svc.SetOnReadOnly(func() {
		notified.Add(1)
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- svc.Start(ctx) }()

	awccOn.Store(true)
	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) && notified.Load() == 0 {
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	<-done

	if notified.Load() != 1 {
		t.Fatalf("expected onReadOnly callback called once, got %d", notified.Load())
	}
}

func TestServiceRecoversWhenAWCCExits(t *testing.T) {
	m := hal.NewMock()
	var awccOn atomic.Bool
	awccOn.Store(true)
	var writableCount atomic.Int32

	svc := NewService(m, m.Caps, 20*time.Millisecond, func() (string, bool, error) {
		if awccOn.Load() {
			return "AWCC.Service.exe", true, nil
		}
		return "", false, nil
	}, nil)
	svc.SetOnWritable(func() {
		writableCount.Add(1)
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- svc.Start(ctx) }()

	time.Sleep(40 * time.Millisecond)
	if svc.Machine().State() != core.StateReadOnly {
		t.Fatalf("expected initial StateReadOnly, got %s", svc.Machine().State())
	}
	if got := svc.LatestStatus().AWCCProcess; got != "AWCC.Service.exe" {
		t.Fatalf("expected AWCCProcess=AWCC.Service.exe, got %q", got)
	}

	awccOn.Store(false)
	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) && svc.Machine().State() == core.StateReadOnly {
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	<-done

	if svc.Machine().State() != core.StateSafeAuto {
		t.Fatalf("expected StateSafeAuto after AWCC exited, got %s", svc.Machine().State())
	}
	if writableCount.Load() != 1 {
		t.Fatalf("expected onWritable called once, got %d", writableCount.Load())
	}
	if svc.LatestStatus().ReadOnly || svc.LatestStatus().AWCCProcess != "" {
		t.Fatalf("expected writable status with empty AWCCProcess, got %+v", svc.LatestStatus())
	}
}
