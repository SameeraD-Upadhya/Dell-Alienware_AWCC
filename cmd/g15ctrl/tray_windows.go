//go:build windows

package main

import (
	"context"
	"fmt"
	"os"
	"sync"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/config"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/core"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/daemon"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hotkey"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/safety"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/tray"
)

type windowsTrayBackend struct {
	svc       *daemon.Service
	ctrl      *hotkey.ToggleController
	cfg       config.Config
	cfgPath   string
	cancel    context.CancelFunc
	closeOnce sync.Once
	onClose   func()
}

func (w *windowsTrayBackend) Caps() hal.Capabilities {
	return w.svc.Caps()
}

func (w *windowsTrayBackend) Status() (tray.StatusView, error) {
	st := w.svc.LatestStatus()
	return tray.StatusView{
		Profile:     st.Profile,
		GameShift:   st.GameShift,
		ReadOnly:    st.ReadOnly,
		AWCCProcess: st.AWCCProcess,
		Temps:       st.Temps,
		RPMs:        st.RPMs,
		Boosts:      st.Boosts,
		Charge:      st.Charge,
	}, nil
}

func (w *windowsTrayBackend) SetProfile(id byte) error {
	return w.svc.SetProfile(id)
}

func (w *windowsTrayBackend) ToggleGMode() (bool, error) {
	entered, toggled, err := w.ctrl.HandlePress()
	if err == nil && toggled {
		w.svc.PollNow()
	}
	return entered, err
}

func (w *windowsTrayBackend) Reset() error {
	if w.svc.Machine().State() == core.StateReadOnly {
		return hal.ErrReadOnly
	}
	if err := core.SafeReset(w.svc.Backend(), w.svc.Caps()); err != nil {
		return err
	}
	_ = w.svc.Machine().Transition(core.StateSafeAuto)
	w.svc.Machine().MarkClean()
	w.svc.PollNow()
	return nil
}

func (w *windowsTrayBackend) GetCurve() core.Curve {
	return w.svc.GetCurve()
}

func (w *windowsTrayBackend) SetCurve(c core.Curve) error {
	wasEnabled := w.svc.GetCurve().Enabled
	if err := w.svc.SetCurve(c); err != nil {
		return err
	}
	w.cfg.Curve = c
	if err := config.SaveAtomic(w.cfgPath, w.cfg); err != nil {
		return err
	}
	if wasEnabled && !c.Enabled && w.svc.Machine().State() != core.StateReadOnly {
		if err := core.SafeReset(w.svc.Backend(), w.svc.Caps()); err == nil {
			_ = w.svc.Machine().Transition(core.StateSafeAuto)
			w.svc.Machine().MarkClean()
		}
	}
	return nil
}

func (w *windowsTrayBackend) SetChargeMode(mode hal.ChargeMode, customStart, customStop int) error {
	return w.svc.SetChargeMode(mode, customStart, customStop)
}

func (w *windowsTrayBackend) FailsafeLimits() (int, int, int) {
	return w.svc.FailsafeLimits()
}

func (w *windowsTrayBackend) Close() error {
	w.closeOnce.Do(func() {
		w.cancel()
		w.svc.Shutdown()
		if w.onClose != nil {
			w.onClose()
		}
	})
	return nil
}

func openTrayBackend(logf func(string, ...any)) (tray.Backend, func(), error) {
	if elevated, err := elevatedCheck(); err != nil || !elevated {
		return nil, nil, fmt.Errorf("administrator privileges required; run from an elevated terminal")
	}

	lock, err := safety.AcquireLock("")
	if err != nil {
		return nil, nil, err
	}

	b, err := openBackend()
	if err != nil {
		_ = lock.Release()
		return nil, nil, err
	}

	caps, err := b.Discover()
	if err != nil {
		_ = b.Close()
		_ = lock.Release()
		return nil, nil, err
	}

	ev, err := safety.NewCleanExitEvent("")
	if err != nil {
		_ = b.Close()
		_ = lock.Release()
		return nil, nil, err
	}

	if _, err := safety.SpawnWatchdog(os.Getpid(), ev.Name()); err != nil {
		_ = ev.Close()
		_ = b.Close()
		_ = lock.Release()
		return nil, nil, err
	}

	cfgPath := config.DefaultPath()
	cfg, err := config.Load(cfgPath)
	if err != nil {
		logf("warning: load config %s failed (%v); using defaults", cfgPath, err)
		cfg = config.Default()
	}

	svc := daemon.NewService(b, caps, daemon.DefaultPollInterval, awccCheck, logf)
	cb, cbErr := hal.NewWindowsChargeBackend()
	if cbErr != nil {
		logf("warning: charge backend unavailable: %v", cbErr)
		cb = hal.NoopChargeBackend{}
	}
	svc.SetChargeBackend(cb)
	svc.ConfigureThermal(cfg.Curve, cfg.FailsafeCPUC, cfg.FailsafeGPUC, cfg.FailsafeReleaseOffsetC)
	// Sync thermal profile and charging state before tray/window open to avoid flicker.
	svc.InitSync()
	ctrl := hotkey.NewToggleController(b, caps, svc.Machine(), svc.Limiter(), nil)
	ctx, cancel := context.WithCancel(context.Background())
	go func() { _ = svc.Start(ctx) }()

	stopPower, err := safety.StartPowerMonitor(svc.HandleSuspend, svc.HandleResume)
	if err != nil {
		logf("warning: power monitor unavailable: %v", err)
		stopPower = func() {}
	}

	wb := &windowsTrayBackend{
		svc:     svc,
		ctrl:    ctrl,
		cfg:     cfg,
		cfgPath: cfgPath,
		cancel:  cancel,
		onClose: func() {
			stopPower()
			_ = ev.Signal()
			_ = ev.Close()
			_ = cb.Close()
			_ = b.Close()
			_ = lock.Release()
		},
	}
	return wb, func() { _ = wb.Close() }, nil
}

func attachTrayHooks(app *tray.App, b tray.Backend, logf func(string, ...any)) (func(), error) {
	vk := hotkey.DefaultWindowsVK
	if cfg, err := config.Load(config.DefaultPath()); err == nil && cfg.GModeKeyCode > 0 {
		vk = uint32(cfg.GModeKeyCode)
	}

	wb, ok := b.(*windowsTrayBackend)
	if !ok {
		return func() {}, nil
	}

	stopShutdown := safety.WatchShutdown(func() {
		app.Quit()
	})

	var keyMu sync.Mutex
	var stopKeyFn func()

	unregisterKey := func() {
		keyMu.Lock()
		fn := stopKeyFn
		stopKeyFn = nil
		keyMu.Unlock()
		if fn != nil {
			logf("AWCC detected; releasing global hotkey")
			fn()
		}
	}

	registerKey := func() {
		keyMu.Lock()
		if stopKeyFn != nil {
			keyMu.Unlock()
			return
		}
		keyMu.Unlock()

		fn, err := hotkey.ListenWindows(vk, func() {
			entered, toggled, err := wb.ctrl.HandlePress()
			if err != nil {
				logf("gmode hotkey error: %v", err)
				return
			}
			if toggled {
				wb.svc.PollNow()
				label := profileLabel(wb.svc.Caps(), wb.svc.LatestStatus().Profile)
				if entered {
					label = "G-Mode"
				}
				title, body := tray.FormatModeNotification(label, entered)
				tray.Notify(title, body)
				app.Refresh()
			}
		})
		if err != nil {
			logf("warning: %v", err)
			return
		}
		keyMu.Lock()
		if stopKeyFn != nil {
			keyMu.Unlock()
			fn()
			return
		}
		stopKeyFn = fn
		keyMu.Unlock()
		logf("global hotkey registered (vk=0x%02X)", vk)
	}

	wb.svc.SetOnChanged(app.Refresh)
	wb.svc.SetOnReadOnly(func() {
		unregisterKey()
		app.Refresh()
	})
	wb.svc.SetOnWritable(func() {
		logf("AWCC exited; reclaiming global hotkey")
		registerKey()
		app.Refresh()
	})

	if _, awccRunning, err := awccCheck(); wb.svc.Machine().State() == core.StateReadOnly || (err == nil && awccRunning) {
		logf("AWCC running; skipping global hotkey registration")
	} else {
		registerKey()
	}

	return func() {
		stopShutdown()
		unregisterKey()
	}, nil
}
