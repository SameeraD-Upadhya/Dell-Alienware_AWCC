package tray

import (
	"sync"

	"fyne.io/systray"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

// StatusView holds the latest readings displayed by the tray applet.
type StatusView struct {
	Profile   byte
	GameShift bool
	ReadOnly  bool
	Temps     map[byte]int
	RPMs      map[byte]int
	Boosts    map[byte]byte
}

// Backend decouples the tray UI from direct Windows WMI or Linux IPC implementations.
type Backend interface {
	Caps() hal.Capabilities
	Status() (StatusView, error)
	SetProfile(id byte) error
	ToggleGMode() (bool, error)
	Reset() error
	Close() error
}

// App manages the system tray icon and menu.
type App struct {
	backend   Backend
	onNotify  func(title, body string)
	refreshCh chan struct{}
	stopCh    chan struct{}
	stopOnce  sync.Once
}

func NewApp(b Backend, onNotify func(title, body string)) *App {
	return &App{
		backend:   b,
		onNotify:  onNotify,
		refreshCh: make(chan struct{}, 1),
		stopCh:    make(chan struct{}),
	}
}

// Refresh requests an immediate tray icon, tooltip, and menu update.
func (a *App) Refresh() {
	select {
	case a.refreshCh <- struct{}{}:
	default:
	}
}

// Quit terminates the systray loop cleanly.
func (a *App) Quit() {
	systray.Quit()
}

func (a *App) Run() {
	systray.Run(a.onReady, a.onExit)
}

func (a *App) onReady() {
	systray.SetTitle("G15Ctrl")
	systray.SetTooltip("G15Ctrl")
	systray.SetIcon(Icon(false))
}

func (a *App) onExit() {
	a.stopOnce.Do(func() {
		close(a.stopCh)
	})
	_ = a.backend.Close()
}
