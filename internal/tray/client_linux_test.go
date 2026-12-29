//go:build linux

package tray

import (
	"path/filepath"
	"testing"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/ipc"
)

func TestLinuxIPCClient(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "g15ctrl.sock")
	profile := byte(0xA0)
	srv, err := ipc.Listen(sock, func(req ipc.Request) ipc.Response {
		switch req.Cmd {
		case "caps":
			return ipc.Response{
				OK:         true,
				BalancedID: 0xA0,
				Profiles:   []hal.Profile{{ID: 0xA0, Name: "balanced"}, {ID: hal.ProfileGMode, Name: "performance"}},
				Sensors:    []hal.Sensor{{ID: 1, Name: "CPU"}},
				Fans:       []hal.Fan{{ID: 1, Name: "Fan 1"}},
			}
		case "status":
			return ipc.Response{OK: true, Profile: profile, Temps: map[byte]int{1: 50}, RPMs: map[byte]int{1: 1800}}
		case "mode":
			profile = 0xA0
			return ipc.Response{OK: true, Profile: profile}
		case "gmode":
			if profile == hal.ProfileGMode {
				profile = 0xA0
			} else {
				profile = hal.ProfileGMode
			}
			return ipc.Response{OK: true, Profile: profile}
		case "reset":
			profile = 0xA0
			return ipc.Response{OK: true}
		default:
			return ipc.Response{OK: false, Error: "unknown"}
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	go func() { _ = srv.Serve() }()

	c, err := NewLinuxIPCClient(sock)
	if err != nil {
		t.Fatalf("NewLinuxIPCClient: %v", err)
	}
	if c.Caps().BalancedID != 0xA0 {
		t.Fatalf("unexpected caps: %+v", c.Caps())
	}
	entered, err := c.ToggleGMode()
	if err != nil || !entered {
		t.Fatalf("ToggleGMode on = (%t, %v), want (true, nil)", entered, err)
	}
	st, err := c.Status()
	if err != nil || st.Profile != hal.ProfileGMode {
		t.Fatalf("Status = (%+v, %v), want G-Mode", st, err)
	}
	if err := c.Reset(); err != nil {
		t.Fatalf("Reset: %v", err)
	}
	if err := c.SetProfile(0xA0); err != nil {
		t.Fatalf("SetProfile: %v", err)
	}
}
