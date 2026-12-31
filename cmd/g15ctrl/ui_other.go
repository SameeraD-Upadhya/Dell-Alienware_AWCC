//go:build !windows

package main

import (
	"os/exec"
	"sync"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/dashboard"
)

type dashboardLauncher struct {
	mu   sync.Mutex
	srv  *dashboard.Server
	ctrl dashboard.Controller
	logf func(string, ...any)
}

func newDashboardLauncher(ctrl dashboard.Controller, logf func(string, ...any)) *dashboardLauncher {
	return &dashboardLauncher{ctrl: ctrl, logf: logf}
}

func openMenuLabel() string { return "Open Dashboard" }

func defaultOpenWindow() bool { return false }

func (l *dashboardLauncher) Open() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.srv != nil {
		select {
		case <-l.srv.Done():
			l.srv = nil
		default:
			_ = exec.Command("xdg-open", l.srv.URL()).Start()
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
	_ = exec.Command("xdg-open", srv.URL()).Start()
}

func (l *dashboardLauncher) Close() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.srv != nil {
		_ = l.srv.Close()
		l.srv = nil
	}
}
