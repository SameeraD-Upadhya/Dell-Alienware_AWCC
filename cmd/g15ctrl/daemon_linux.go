//go:build linux

package main

import (
	"context"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/core"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/daemon"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/ipc"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/safety"
)

func startDaemonPlatformHooks(_ context.Context, svc *daemon.Service, logf func(string, ...any)) (func(), error) {
	stopPower, err := safety.StartPowerMonitor(svc.HandleSuspend, svc.HandleResume)
	if err != nil {
		logf("warning: power monitor unavailable: %v", err)
		stopPower = func() {}
	}

	srv, err := ipc.Listen(ipc.DefaultSocketPath, func(req ipc.Request) ipc.Response {
		return handleIPCRequest(svc, req)
	})
	if err != nil {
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
		stopPower()
	}, nil
}

func handleIPCRequest(svc *daemon.Service, req ipc.Request) ipc.Response {
	switch req.Cmd {
	case "status":
		st := svc.LatestStatus()
		return ipc.Response{
			OK:        true,
			Profile:   st.Profile,
			GameShift: st.GameShift,
			ReadOnly:  st.ReadOnly,
			Temps:     st.Temps,
			RPMs:      st.RPMs,
			Boosts:    st.Boosts,
		}
	case "reset":
		if svc.Machine().State() == core.StateReadOnly {
			return ipc.Response{OK: false, Error: "daemon is read-only"}
		}
		if err := core.SafeReset(svc.Backend(), svc.Caps()); err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		svc.Machine().MarkClean()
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
			return ipc.Response{OK: true, Profile: id}
		}
		if err := svc.Backend().SetProfile(id); err != nil {
			return ipc.Response{OK: false, Error: err.Error()}
		}
		_ = svc.Machine().Transition(core.StateProfile)
		return ipc.Response{OK: true, Profile: id}
	default:
		return ipc.Response{OK: false, Error: "unknown command"}
	}
}
