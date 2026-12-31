//go:build windows

package main

import (
	"sync"
	"time"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/dashboard"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/winui"
)

const windowIdleTimeout = 24 * time.Hour

type dashboardLauncher struct {
	mu   sync.Mutex
	srv  *dashboard.Server
	win  *winui.Window
	ctrl dashboard.Controller
	logf func(string, ...any)
}

func newDashboardLauncher(ctrl dashboard.Controller, logf func(string, ...any)) *dashboardLauncher {
	return &dashboardLauncher{
		ctrl: ctrl,
		logf: logf,
		win:  winui.NewWindow("G15Ctrl", 780, 680, 560, 520),
	}
}

func openMenuLabel() string { return "Open G15Ctrl" }

func defaultOpenWindow() bool { return true }

// Open launches or focuses the native Windows desktop window (never a browser).
func (l *dashboardLauncher) Open() {
	l.mu.Lock()
	if l.win.IsOpen() {
		l.mu.Unlock()
		l.win.Open("", nil)
		return
	}
	if l.srv != nil {
		_ = l.srv.Close()
		l.srv = nil
	}
	srv, err := dashboard.NewServerWithIdle(l.ctrl, windowIdleTimeout)
	if err != nil {
		l.mu.Unlock()
		l.logf("ui server start failed: %v", err)
		return
	}
	srv.Start()
	l.srv = srv
	url := srv.URL()
	l.mu.Unlock()

	l.logf("opening native G15Ctrl window")
	l.win.Open(url, func() {
		l.mu.Lock()
		if l.srv == srv {
			l.srv = nil
		}
		l.mu.Unlock()
		_ = srv.Close()
	})
}

func (l *dashboardLauncher) Close() {
	l.win.Close()
	l.mu.Lock()
	srv := l.srv
	l.srv = nil
	l.mu.Unlock()
	if srv != nil {
		_ = srv.Close()
	}
}
