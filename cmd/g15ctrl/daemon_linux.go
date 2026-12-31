//go:build linux

package main

import (
	"context"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/config"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/core"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/daemon"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hotkey"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/ipc"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/safety"
)

func startDaemonPlatformHooks(_ context.Context, svc *daemon.Service, logf func(string, ...any)) (func(), error) {
	stopPower, err := safety.StartPowerMonitor(svc.HandleSuspend, svc.HandleResume)
	if err != nil {
		logf("warning: power monitor unavailable: %v", err)
		stopPower = func() {}
	}

	ctrl := hotkey.NewToggleController(svc.Backend(), svc.Caps(), svc.Machine(), svc.Limiter(), nil)

	code := hotkey.DefaultLinuxCode
	if cfg, err := config.Load(config.DefaultPath()); err == nil && cfg.GModeKeyCode > 0 {
		code = uint16(cfg.GModeKeyCode)
	}
	stopKey, err := hotkey.ListenLinux(code, func() {
		if entered, toggled, err := ctrl.HandlePress(); err != nil {
			logf("gmode key error: %v", err)
		} else if toggled {
			logf("gmode key toggled: active=%t", entered)
		}
	})
	if err != nil {
		logf("warning: gmode evdev listener unavailable: %v", err)
		stopKey = func() {}
	}

	srv, err := ipc.Listen(ipc.DefaultSocketPath, func(req ipc.Request) ipc.Response {
		return handleIPCRequest(svc, ctrl, req)
	})
	if err != nil {
		stopKey()
		stopPower()
		return nil, err
	}
	go func() {
		if err := srv.Serve(); err != nil {
			logf("ipc server stopped: %v", err)
		}
	}()

	return func() {
		_ = srv.Close()
		stopKey()
		stopPower()
	}, nil
}

func handleIPCRequest(svc *daemon.Service, ctrl *hotkey.ToggleController, req ipc.Request) ipc.Response {
	switch req.Cmd {
	case "caps":
		c := svc.Caps()
		return ipc.Response{
			OK:           true,
			BalancedID:   c.BalancedID,
			HasBoost:     c.HasBoost,
			HasGameShift: c.HasGameShift,
			Fans:         c.Fans,
			Sensors:      c.Sensors,
			Profiles:     c.Profiles,
		}
	case "status":
		st := svc.LatestStatus()
		ch := st.Charge
		return ipc.Response{
			OK:        true,
			Profile:   st.Profile,
			GameShift: st.GameShift,
			ReadOnly:  st.ReadOnly,
			Temps:     st.Temps,
			RPMs:      st.RPMs,
			Boosts:    st.Boosts,
			Charge:    &ch,
		}
	case "charge_set":
		if err := svc.SetChargeMode(req.ChargeMode, req.ChargeStart, req.ChargeStop); err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		ch := svc.LatestStatus().Charge
		return ipc.Response{OK: true, Charge: &ch}
	case "gmode":
		entered, toggled, err := ctrl.HandlePress()
		if err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		if toggled {
			svc.PollNow()
		}
		var prof byte
		if entered {
			prof = hal.ProfileGMode
		} else {
			prof = svc.Caps().BalancedID
		}
		return ipc.Response{OK: true, Profile: prof}
	case "curve_get":
		c := svc.GetCurve()
		cpuC, gpuC, rel := svc.FailsafeLimits()
		return ipc.Response{
			OK:             true,
			Curve:          &c,
			FailsafeCPUC:   cpuC,
			FailsafeGPUC:   gpuC,
			FailsafeOffset: rel,
		}
	case "curve_set":
		if req.Curve == nil {
			return ipc.Response{OK: false, Error: "missing curve"}
		}
		if err := svc.SetCurve(*req.Curve); err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		cfgPath := config.DefaultPath()
		cfg, err := config.Load(cfgPath)
		if err != nil {
			cfg = config.Default()
		}
		cfg.Curve = *req.Curve
		if err := config.SaveAtomic(cfgPath, cfg); err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		return ipc.Response{OK: true, Curve: req.Curve}
	case "reset":
		if svc.Machine().State() == core.StateReadOnly {
			return ipc.Response{OK: false, Error: "daemon is read-only"}
		}
		if err := core.SafeReset(svc.Backend(), svc.Caps()); err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		svc.Machine().MarkClean()
		svc.PollNow()
		return ipc.Response{OK: true, Message: "reset complete"}
	case "mode":
		if svc.Machine().State() == core.StateReadOnly {
			return ipc.Response{OK: false, Error: "daemon is read-only"}
		}
		id, err := parseProfileArg(svc.Caps(), req.Arg)
		if err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		if err := core.ValidateProfile(svc.Caps(), id); err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		if id == hal.ProfileGMode {
			if _, err := core.EnterGMode(svc.Backend(), svc.Caps(), svc.Limiter(), false); err != nil {
				return ipc.Response{OK: false, Error: err.Error()}
			}
			_ = svc.Machine().Transition(core.StateGMode)
			svc.PollNow()
			return ipc.Response{OK: true, Profile: id}
		}
		if err := svc.SetProfile(id); err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		return ipc.Response{OK: true, Profile: id}
	default:
		return ipc.Response{OK: false, Error: "unknown command"}
	}
}
