package tray

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"fyne.io/systray"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/core"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

const pollInterval = 2 * time.Second

// StatusView holds the latest readings displayed by the tray applet.
type StatusView struct {
	Profile     byte
	GameShift   bool
	ReadOnly    bool
	AWCCProcess string
	Temps       map[byte]int
	RPMs        map[byte]int
	Boosts      map[byte]byte
	Charge      hal.ChargeStatus
}

// Backend decouples the tray UI from direct Windows WMI or Linux IPC implementations.
type Backend interface {
	Caps() hal.Capabilities
	Status() (StatusView, error)
	SetProfile(id byte) error
	ToggleGMode() (bool, error)
	Reset() error
	GetCurve() core.Curve
	SetCurve(c core.Curve) error
	SetChargeMode(mode hal.ChargeMode, customStart, customStop int) error
	FailsafeLimits() (cpuC, gpuC, releaseOffset int)
	Close() error
}

// App manages the system tray icon and menu.
type App struct {
	backend         Backend
	onNotify        func(title, body string)
	onOpenDashboard func()
	openLabel       string
	refreshCh       chan struct{}
	stopCh          chan struct{}
	stopOnce        sync.Once
}

func NewApp(b Backend, onNotify func(title, body string)) *App {
	return &App{
		backend:   b,
		onNotify:  onNotify,
		openLabel: "Open Dashboard",
		refreshCh: make(chan struct{}, 1),
		stopCh:    make(chan struct{}),
	}
}

// SetOpenDashboard registers the handler for the open-window/dashboard menu item.
func (a *App) SetOpenDashboard(fn func()) {
	a.onOpenDashboard = fn
}

// SetOpenLabel customizes the tray menu label for opening the UI.
func (a *App) SetOpenLabel(label string) {
	if label != "" {
		a.openLabel = label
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

// MenuProfiles returns discovered profiles excluding G-Mode so there is always
// exactly one G-Mode toggle control.
func MenuProfiles(caps hal.Capabilities) []hal.Profile {
	var out []hal.Profile
	for _, p := range caps.Profiles {
		if p.ID == hal.ProfileGMode {
			continue
		}
		out = append(out, p)
	}
	return out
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
	caps := a.backend.Caps()
	normalIcon := Icon(false)
	gmodeIcon := Icon(true)
	var lastIconGMode bool
	iconInitialized := false

	systray.SetTitle("G15Ctrl")
	systray.SetTooltip("G15Ctrl")
	systray.SetIcon(normalIcon)

	mTemp := systray.AddMenuItem("Temps: --", "Live sensor temperatures")
	mTemp.Disable()
	mFans := systray.AddMenuItem("Fans: --", "Live fan speeds")
	mFans.Disable()
	systray.AddSeparator()

	type profItem struct {
		id   byte
		item *systray.MenuItem
	}
	var profItems []profItem
	for _, p := range MenuProfiles(caps) {
		label := profileLabel(caps, p.ID)
		mi := systray.AddMenuItemCheckbox(label, fmt.Sprintf("Switch to %s", label), false)
		profItems = append(profItems, profItem{id: p.ID, item: mi})
		go func(pid byte, item *systray.MenuItem) {
			for {
				select {
				case <-a.stopCh:
					return
				case <-item.ClickedCh:
					if err := a.backend.SetProfile(pid); err == nil {
						if a.onNotify != nil {
							title, body := FormatModeNotification(label, false)
							a.onNotify(title, body)
						}
						a.Refresh()
					}
				}
			}
		}(p.ID, mi)
	}

	systray.AddSeparator()
	mGMode := systray.AddMenuItemCheckbox("G-Mode", "Toggle G-Mode (Fn+F9)", false)
	go func() {
		for {
			select {
			case <-a.stopCh:
				return
			case <-mGMode.ClickedCh:
				if entered, err := a.backend.ToggleGMode(); err == nil {
					if a.onNotify != nil {
						label := profileLabel(caps, caps.BalancedID)
						if entered {
							label = "G-Mode"
						}
						title, body := FormatModeNotification(label, entered)
						a.onNotify(title, body)
					}
					a.Refresh()
				}
			}
		}
	}()

	systray.AddSeparator()
	if a.onOpenDashboard != nil {
		mDash := systray.AddMenuItem(a.openLabel, "Open G15Ctrl")
		go func() {
			for {
				select {
				case <-a.stopCh:
					return
				case <-mDash.ClickedCh:
					a.onOpenDashboard()
				}
			}
		}()
	}

	mReset := systray.AddMenuItem("Reset to Safe Auto", "Restore fan boost 0 and Balanced")
	go func() {
		for {
			select {
			case <-a.stopCh:
				return
			case <-mReset.ClickedCh:
				if err := a.backend.Reset(); err == nil {
					if a.onNotify != nil {
						title, body := FormatModeNotification(profileLabel(caps, caps.BalancedID), false)
						a.onNotify(title, body)
					}
					a.Refresh()
				}
			}
		}
	}()

	mQuit := systray.AddMenuItem("Quit", "Reset to safe state and exit")
	go func() {
		select {
		case <-a.stopCh:
			return
		case <-mQuit.ClickedCh:
			systray.Quit()
		}
	}()

	update := func() {
		st, err := a.backend.Status()
		if err != nil {
			systray.SetTooltip("G15Ctrl - disconnected")
			return
		}
		tooltip, tempLine, fanLine := FormatStatus(caps, st)
		systray.SetTooltip(tooltip)
		mTemp.SetTitle(tempLine)
		mFans.SetTitle(fanLine)

		inGMode := st.Profile == hal.ProfileGMode
		if !iconInitialized || inGMode != lastIconGMode {
			if inGMode {
				systray.SetIcon(gmodeIcon)
			} else {
				systray.SetIcon(normalIcon)
			}
			lastIconGMode = inGMode
			iconInitialized = true
		}

		if inGMode {
			mGMode.Check()
		} else {
			mGMode.Uncheck()
		}
		for _, pi := range profItems {
			if !inGMode && st.Profile == pi.id {
				pi.item.Check()
			} else {
				pi.item.Uncheck()
			}
		}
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
