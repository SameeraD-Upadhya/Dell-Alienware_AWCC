package tray

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"fyne.io/systray"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

const pollInterval = 2 * time.Second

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

// FormatStatus renders concise tooltip, temperature, and fan RPM strings.
func FormatStatus(caps hal.Capabilities, st StatusView) (tooltip, tempLine, fanLine string) {
	var temps []string
	for _, s := range caps.Sensors {
		if v, ok := st.Temps[s.ID]; ok {
			temps = append(temps, fmt.Sprintf("%s: %d°C", s.Name, v))
		}
	}
	if len(temps) == 0 {
		tempLine = "Temps: --"
	} else {
		tempLine = strings.Join(temps, " | ")
	}

	var fans []string
	for _, f := range caps.Fans {
		if rpm, ok := st.RPMs[f.ID]; ok {
			fans = append(fans, fmt.Sprintf("%s: %d RPM", f.Name, rpm))
		}
	}
	if len(fans) == 0 {
		fanLine = "Fans: --"
	} else {
		fanLine = strings.Join(fans, " | ")
	}

	mode := profileLabel(caps, st.Profile)
	if st.ReadOnly {
		mode += " (read-only)"
	}
	tooltip = fmt.Sprintf("G15Ctrl - %s\n%s\n%s", mode, tempLine, fanLine)
	return tooltip, tempLine, fanLine
}

func profileLabel(caps hal.Capabilities, id byte) string {
	switch id {
	case hal.ProfileCustom:
		return "Custom"
	case hal.ProfileGMode:
		return "G-Mode"
	}
	for _, p := range caps.Profiles {
		if p.ID == id {
			if id == caps.BalancedID {
				return "Balanced"
			}
			return p.Name
		}
	}
	if caps.BalancedID != 0 && id == caps.BalancedID {
		return "Balanced"
	}
	return fmt.Sprintf("0x%02X", id)
}

func (a *App) onReady() {
	systray.SetTitle("G15Ctrl")
	systray.SetTooltip("G15Ctrl")
	systray.SetIcon(Icon(false))

	mTemp := systray.AddMenuItem("Temps: --", "Live sensor temperatures")
	mTemp.Disable()
	mFans := systray.AddMenuItem("Fans: --", "Live fan speeds")
	mFans.Disable()

	update := func() {
		st, err := a.backend.Status()
		if err != nil {
			systray.SetTooltip("G15Ctrl - disconnected")
			return
		}
		tooltip, tempLine, fanLine := FormatStatus(a.backend.Caps(), st)
		systray.SetTooltip(tooltip)
		mTemp.SetTitle(tempLine)
		mFans.SetTitle(fanLine)
	}

	update()
	go func() {
		ticker := time.NewTicker(pollInterval)
		defer ticker.Stop()
		for {
			select {
			case <-a.stopCh:
				return
			case <-a.refreshCh:
				update()
			case <-ticker.C:
				update()
			}
		}
	}()
}

func (a *App) onExit() {
	a.stopOnce.Do(func() {
		close(a.stopCh)
	})
	_ = a.backend.Close()
}
