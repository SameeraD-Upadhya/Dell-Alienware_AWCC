package dashboard

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

type fakeController struct {
	caps    hal.Capabilities
	profile byte
	gs      bool
	resets  int
}

func newFakeController() *fakeController {
	return &fakeController{
		caps: hal.Capabilities{
			Fans:       []hal.Fan{{ID: 0x32, Name: "CPU Fan"}},
			Sensors:    []hal.Sensor{{ID: 0x01, Name: "CPU"}},
			Profiles:   []hal.Profile{{ID: 0xA0, Name: "Balanced"}, {ID: 0xA1, Name: "Quiet"}},
			BalancedID: 0xA0,
			HasBoost:   true,
		},
		profile: 0xA0,
	}
}

func (f *fakeController) Caps() hal.Capabilities { return f.caps }
func (f *fakeController) Status() (StatusPayload, error) {
	return StatusPayload{
		Version:    "0.7.0-test",
		Profile:    f.profile,
		BalancedID: f.caps.BalancedID,
		GameShift:  f.gs,
		HasBoost:   f.caps.HasBoost,
		Fans:       f.caps.Fans,
		Sensors:    f.caps.Sensors,
		Profiles:   f.caps.Profiles,
		Temps:      map[byte]int{0x01: 60},
		RPMs:       map[byte]int{0x32: 1800},
		Boosts:     map[byte]byte{0x32: 0},
	}, nil
}
func (f *fakeController) SetProfile(id byte) error { f.profile = id; return nil }
func (f *fakeController) ToggleGMode() (bool, error) {
	f.gs = !f.gs
	if f.gs {
		f.profile = hal.ProfileGMode
	} else {
		f.profile = f.caps.BalancedID
	}
	return f.gs, nil
}
func (f *fakeController) Reset() error {
	f.resets++
	f.profile = f.caps.BalancedID
	f.gs = false
	return nil
}

func TestServerLoopbackAndToken(t *testing.T) {
	srv, err := NewServer(newFakeController())
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	srv.Start()
	defer srv.Close()

	if !strings.HasPrefix(srv.Addr(), "127.0.0.1:") {
		t.Fatalf("expected loopback bind, got %s", srv.Addr())
	}

	resp, err := http.Get("http://" + srv.Addr() + "/")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("missing token: got %d, want 401", resp.StatusCode)
	}

	resp, err = http.Get("http://" + srv.Addr() + "/?token=wrong")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("wrong token: got %d, want 401", resp.StatusCode)
	}

	resp, err = http.Get(srv.URL())
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("valid token: got %d, want 200", resp.StatusCode)
	}
}

func TestServerHostAndOriginChecks(t *testing.T) {
	srv, err := NewServer(newFakeController())
	if err != nil {
		t.Fatal(err)
	}
	srv.Start()
	defer srv.Close()

	// Forged Host header (DNS rebinding guard).
	req, _ := http.NewRequest(http.MethodGet, srv.URL(), nil)
	req.Host = "evil.example"
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("forged Host: got %d, want 403", resp.StatusCode)
	}

	// Forged Origin header.
	req, _ = http.NewRequest(http.MethodGet, srv.URL(), nil)
	req.Header.Set("Origin", "http://evil.example")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("forged Origin: got %d, want 403", resp.StatusCode)
	}

	// POST without Origin rejected.
	req, _ = http.NewRequest(http.MethodPost, "http://"+srv.Addr()+"/", nil)
	req.Header.Set("X-G15Ctrl-Token", srv.Token())
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("POST without Origin: got %d, want 403", resp.StatusCode)
	}
}

func TestServerStatusEndpoint(t *testing.T) {
	srv, err := NewServer(newFakeController())
	if err != nil {
		t.Fatal(err)
	}
	srv.Start()
	defer srv.Close()

	req, _ := http.NewRequest(http.MethodGet, "http://"+srv.Addr()+"/api/status", nil)
	req.Header.Set("X-G15Ctrl-Token", srv.Token())
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/status: got %d, want 200", resp.StatusCode)
	}
	var st StatusPayload
	if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if st.Profile != 0xA0 || st.Temps[0x01] != 60 || st.RPMs[0x32] != 1800 {
		t.Fatalf("unexpected status payload: %+v", st)
	}
}
