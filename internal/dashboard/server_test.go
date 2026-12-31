package dashboard

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/core"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

type fakeController struct {
	caps    hal.Capabilities
	profile byte
	gs      bool
	resets  int
	curve   core.Curve
	charge  hal.ChargeStatus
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
		curve:   core.DefaultCurve(),
		charge:  hal.NewMockCharge().Status,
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
		Charge:     f.charge,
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
func (f *fakeController) GetCurve() core.Curve        { return f.curve }
func (f *fakeController) SetCurve(c core.Curve) error { f.curve = c; return nil }
func (f *fakeController) SetChargeMode(mode hal.ChargeMode, start, stop int) error {
	f.charge.Mode = mode
	if mode == hal.ChargeModeCustom {
		f.charge.CustomStart = start
		f.charge.CustomStop = stop
	}
	return nil
}
func (f *fakeController) FailsafeLimits() (int, int, int) { return 95, 87, 8 }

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

func TestServerControlEndpointsAndRateLimit(t *testing.T) {
	fc := newFakeController()
	srv, err := NewServer(fc)
	if err != nil {
		t.Fatal(err)
	}
	srv.Start()
	defer srv.Close()

	post := func(path, body string) *http.Response {
		req, _ := http.NewRequest(http.MethodPost, "http://"+srv.Addr()+path, strings.NewReader(body))
		req.Header.Set("Origin", "http://"+srv.Addr())
		req.Header.Set("X-G15Ctrl-Token", srv.Token())
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}

	// Valid profile switch returns fresh status payload.
	r := post("/api/profile", `{"id":161}`) // 0xA1
	var profResp map[string]any
	_ = json.NewDecoder(r.Body).Decode(&profResp)
	r.Body.Close()
	if r.StatusCode != http.StatusOK || fc.profile != 0xA1 {
		t.Fatalf("profile switch: status=%d profile=0x%02X", r.StatusCode, fc.profile)
	}
	if _, ok := profResp["status"].(map[string]any); !ok {
		t.Fatalf("expected fresh status in /api/profile response, got %v", profResp)
	}

	// Immediate second write is rate limited (429).
	r = post("/api/profile", `{"id":160}`)
	r.Body.Close()
	if r.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on rapid profile write, got %d", r.StatusCode)
	}

	// G-Mode toggle succeeds, second immediate toggle hits 3s cooldown (429).
	r = post("/api/gmode", `{}`)
	r.Body.Close()
	if r.StatusCode != http.StatusOK || !fc.gs {
		t.Fatalf("gmode toggle: status=%d gs=%t", r.StatusCode, fc.gs)
	}
	r = post("/api/gmode", `{}`)
	r.Body.Close()
	if r.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on rapid gmode toggle, got %d", r.StatusCode)
	}

	// Reset always bypasses rate limit.
	r = post("/api/reset", `{}`)
	r.Body.Close()
	if r.StatusCode != http.StatusOK || fc.resets != 1 || fc.profile != 0xA0 || fc.gs {
		t.Fatalf("reset failed: status=%d resets=%d prof=0x%02X gs=%t", r.StatusCode, fc.resets, fc.profile, fc.gs)
	}
}

func TestServerIdleShutdown(t *testing.T) {
	srv, err := NewServerWithIdle(newFakeController(), 60*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	srv.Start()

	select {
	case <-srv.Done():
	case <-time.After(1 * time.Second):
		_ = srv.Close()
		t.Fatal("expected dashboard server to shut down after idle timeout")
	}
}

func TestServerCurveEndpoint(t *testing.T) {
	fc := newFakeController()
	srv, err := NewServer(fc)
	if err != nil {
		t.Fatal(err)
	}
	srv.Start()
	defer srv.Close()

	req, _ := http.NewRequest(http.MethodGet, "http://"+srv.Addr()+"/api/curve", nil)
	req.Header.Set("X-G15Ctrl-Token", srv.Token())
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/curve: got %d, want 200", resp.StatusCode)
	}

	postCurve := func(body string) int {
		r, _ := http.NewRequest(http.MethodPost, "http://"+srv.Addr()+"/api/curve", strings.NewReader(body))
		r.Header.Set("Origin", "http://"+srv.Addr())
		r.Header.Set("X-G15Ctrl-Token", srv.Token())
		r.Header.Set("Content-Type", "application/json")
		rs, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		rs.Body.Close()
		return rs.StatusCode
	}

	if code := postCurve(`{"enabled":true,"points":[{"temp_c":50,"boost":80},{"temp_c":60,"boost":20}]}`); code != http.StatusBadRequest {
		t.Fatalf("invalid curve: got %d, want 400", code)
	}
	if code := postCurve(`{"enabled":true,"points":[{"temp_c":50,"boost":10},{"temp_c":80,"boost":90}]}`); code != http.StatusOK {
		t.Fatalf("valid curve: got %d, want 200", code)
	}
	if !fc.curve.Enabled || len(fc.curve.Points) != 2 {
		t.Fatalf("curve not updated: %+v", fc.curve)
	}
}

func TestServerChargeEndpoint(t *testing.T) {
	fc := newFakeController()
	srv, err := NewServer(fc)
	if err != nil {
		t.Fatal(err)
	}
	srv.Start()
	defer srv.Close()

	postCharge := func(body string) (int, map[string]any) {
		r, _ := http.NewRequest(http.MethodPost, "http://"+srv.Addr()+"/api/charge", strings.NewReader(body))
		r.Header.Set("Origin", "http://"+srv.Addr())
		r.Header.Set("X-G15Ctrl-Token", srv.Token())
		r.Header.Set("Content-Type", "application/json")
		rs, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer rs.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(rs.Body).Decode(&out)
		return rs.StatusCode, out
	}

	if code, _ := postCharge(`{"mode":"Bogus"}`); code != http.StatusBadRequest {
		t.Fatalf("invalid mode: got %d, want 400", code)
	}
	code, resp := postCharge(`{"mode":"Custom","custom_start":65,"custom_stop":85}`)
	if code != http.StatusOK {
		t.Fatalf("valid custom charge: got %d, want 200", code)
	}
	if fc.charge.Mode != hal.ChargeModeCustom || fc.charge.CustomStart != 65 || fc.charge.CustomStop != 85 {
		t.Fatalf("charge not updated: %+v", fc.charge)
	}
	if _, ok := resp["status"].(map[string]any); !ok {
		t.Fatalf("expected fresh status in /api/charge response, got %v", resp)
	}
}
