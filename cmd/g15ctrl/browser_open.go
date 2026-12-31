package main

import (
	"os/exec"
	"runtime"
	"sync"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/core"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/dashboard"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/tray"
)

type trayDashboardAdapter struct {
	backend tray.Backend
}

func (a trayDashboardAdapter) Caps() hal.Capabilities { return a.backend.Caps() }
func (a trayDashboardAdapter) Status() (dashboard.StatusPayload, error) {
	caps := a.backend.Caps()
	st, err := a.backend.Status()
	if err != nil {
		return dashboard.StatusPayload{}, err
	}
	return dashboard.StatusPayload{
		Version:      version,
		Profile:      st.Profile,
		BalancedID:   caps.BalancedID,
		GameShift:    st.GameShift,
		ReadOnly:     st.ReadOnly,
		AWCCProcess:  st.AWCCProcess,
		HasBoost:     caps.HasBoost,
		HasGameShift: caps.HasGameShift,
		Fans:         caps.Fans,
		Sensors:      caps.Sensors,
		Profiles:     caps.Profiles,
		Temps:        st.Temps,
		RPMs:         st.RPMs,
		Boosts:       st.Boosts,
		Charge:       st.Charge,
	}, nil
}
func (a trayDashboardAdapter) SetProfile(id byte) error    { return a.backend.SetProfile(id) }
func (a trayDashboardAdapter) ToggleGMode() (bool, error)  { return a.backend.ToggleGMode() }
func (a trayDashboardAdapter) Reset() error                { return a.backend.Reset() }
func (a trayDashboardAdapter) GetCurve() core.Curve        { return a.backend.GetCurve() }
func (a trayDashboardAdapter) SetCurve(c core.Curve) error { return a.backend.SetCurve(c) }
func (a trayDashboardAdapter) SetChargeMode(mode hal.ChargeMode, start, stop int) error {
	return a.backend.SetChargeMode(mode, start, stop)
}
func (a trayDashboardAdapter) FailsafeLimits() (int, int, int) { return a.backend.FailsafeLimits() }

type dashboardLauncher struct {
	mu   sync.Mutex
	srv  *dashboard.Server
	ctrl dashboard.Controller
	logf func(string, ...any)
}

func newDashboardLauncher(ctrl dashboard.Controller, logf func(string, ...any)) *dashboardLauncher {
	return &dashboardLauncher{ctrl: ctrl, logf: logf}
}

func (l *dashboardLauncher) Open() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.srv != nil {
		select {
		case <-l.srv.Done():
			l.srv = nil
		default:
			openBrowser(l.srv.URL())
			return
		}
	}
	srv, err := dashboard.NewServer(l.ctrl)
	if err != nil {
		l.logf("dashboard start failed: %v", err)
		return
	}
	srv.Start()
	l.srv = srv
	l.logf("dashboard listening at http://%s (idle timeout %s)", srv.Addr(), dashboard.DefaultIdleTimeout)
	openBrowser(srv.URL())
}

func (l *dashboardLauncher) Close() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.srv != nil {
		_ = l.srv.Close()
		l.srv = nil
	}
}

func openBrowser(url string) {
	switch runtime.GOOS {
	case "windows":
		_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	default:
		_ = exec.Command("xdg-open", url).Start()
	}
}
