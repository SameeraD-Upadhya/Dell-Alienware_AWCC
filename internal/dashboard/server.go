package dashboard

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/core"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

const DefaultIdleTimeout = 5 * time.Minute

// StatusPayload holds the JSON telemetry snapshot returned by /api/status.
type StatusPayload struct {
	Version      string           `json:"version"`
	Profile      byte             `json:"profile"`
	BalancedID   byte             `json:"balanced_id"`
	GameShift    bool             `json:"gameshift"`
	ReadOnly     bool             `json:"read_only"`
	AWCCProcess  string           `json:"awcc_process,omitempty"`
	HasBoost     bool             `json:"has_boost"`
	HasGameShift bool             `json:"has_gameshift"`
	Fans         []hal.Fan        `json:"fans"`
	Sensors      []hal.Sensor     `json:"sensors"`
	Profiles     []hal.Profile    `json:"profiles"`
	Temps        map[byte]int     `json:"temps"`
	RPMs         map[byte]int     `json:"rpms"`
	Boosts       map[byte]byte    `json:"boosts"`
	Charge       hal.ChargeStatus `json:"charge"`
}

// Controller decouples the local HTTP dashboard from Windows or Linux backends.
type Controller interface {
	Caps() hal.Capabilities
	Status() (StatusPayload, error)
	SetProfile(id byte) error
	ToggleGMode() (bool, error)
	Reset() error
	GetCurve() core.Curve
	SetCurve(c core.Curve) error
	SetChargeMode(mode hal.ChargeMode, customStart, customStop int) error
	FailsafeLimits() (cpuC, gpuC, releaseOffset int)
}

// Server serves the local dashboard on 127.0.0.1 with a random per-session token.
type Server struct {
	ctrl        Controller
	limiter     *core.Limiter
	listener    net.Listener
	httpSrv     *http.Server
	addr        string
	token       string
	idleTimeout time.Duration
	lastMu      sync.Mutex
	lastActive  time.Time
	done        chan struct{}
	once        sync.Once
}

func NewServer(ctrl Controller) (*Server, error) {
	return NewServerWithIdle(ctrl, DefaultIdleTimeout)
}

func NewServerWithIdle(ctrl Controller, idleTimeout time.Duration) (*Server, error) {
	if idleTimeout <= 0 {
		idleTimeout = DefaultIdleTimeout
	}
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return nil, err
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	s := &Server{
		ctrl:        ctrl,
		limiter:     core.NewLimiter(nil),
		listener:    ln,
		addr:        ln.Addr().String(),
		token:       hex.EncodeToString(tokenBytes),
		idleTimeout: idleTimeout,
		lastActive:  time.Now(),
		done:        make(chan struct{}),
	}
	staticSub, err := fs.Sub(staticFS, "static")
	if err != nil {
		_ = ln.Close()
		return nil, err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleIndex)
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticSub))))
	mux.HandleFunc("/api/status", s.handleStatus)
	mux.HandleFunc("/api/profile", s.handleProfile)
	mux.HandleFunc("/api/gmode", s.handleGMode)
	mux.HandleFunc("/api/reset", s.handleReset)
	mux.HandleFunc("/api/curve", s.handleCurve)
	mux.HandleFunc("/api/charge", s.handleCharge)
	s.httpSrv = &http.Server{Handler: s.securityMiddleware(s.authMiddleware(mux))}
	return s, nil
}

func (s *Server) Addr() string  { return s.addr }
func (s *Server) Token() string { return s.token }
func (s *Server) URL() string   { return fmt.Sprintf("http://%s/?token=%s", s.addr, s.token) }

func (s *Server) Start() {
	go func() {
		defer s.once.Do(func() { close(s.done) })
		_ = s.httpSrv.Serve(s.listener)
	}()
	go s.watchIdle()
}

func (s *Server) Done() <-chan struct{} {
	return s.done
}

func (s *Server) touchActivity() {
	s.lastMu.Lock()
	s.lastActive = time.Now()
	s.lastMu.Unlock()
}

func (s *Server) watchIdle() {
	interval := s.idleTimeout / 4
	if interval < 10*time.Millisecond {
		interval = 10 * time.Millisecond
	}
	if interval > 15*time.Second {
		interval = 15 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-s.done:
			return
		case <-ticker.C:
			s.lastMu.Lock()
			idle := time.Since(s.lastActive)
			s.lastMu.Unlock()
			if idle >= s.idleTimeout {
				_ = s.httpSrv.Close()
				return
			}
		}
	}
}

func (s *Server) Close() error {
	err := s.httpSrv.Close()
	<-s.done
	return err
}

func (s *Server) securityMiddleware(next http.Handler) http.Handler {
	expectedOrigin := "http://" + s.addr
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")

		if r.Host != s.addr {
			http.Error(w, "forbidden host", http.StatusForbidden)
			return
		}
		origin := r.Header.Get("Origin")
		if origin != "" && origin != expectedOrigin {
			http.Error(w, "forbidden origin", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && origin != expectedOrigin {
			http.Error(w, "missing or invalid origin", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/static/") {
			next.ServeHTTP(w, r)
			return
		}
		var supplied string
		if strings.HasPrefix(r.URL.Path, "/api") {
			supplied = r.Header.Get("X-G15Ctrl-Token")
		} else {
			supplied = r.URL.Query().Get("token")
		}
		if subtle.ConstantTimeCompare([]byte(supplied), []byte(s.token)) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		s.touchActivity()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleIndex(w http.ResponseWriter, _ *http.Request) {
	data, err := staticFS.ReadFile("static/index.html")
	if err != nil {
		http.Error(w, "index missing", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	st, err := s.ctrl.Status()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) handleProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := s.limiter.AllowWrite(); err != nil {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": err.Error()})
		return
	}
	var body struct {
		ID byte `json:"id"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}
	if err := core.ValidateProfile(s.ctrl.Caps(), body.ID); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if body.ID == hal.ProfileGMode {
		if err := s.limiter.AllowGMode(); err != nil {
			writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": err.Error()})
			return
		}
		entered, err := s.ctrl.ToggleGMode()
		if err != nil {
			writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		s.limiter.RecordGMode()
		s.limiter.RecordWrite()
		st, _ := s.ctrl.Status()
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "gmode": entered, "status": st})
		return
	}
	if err := s.ctrl.SetProfile(body.ID); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	s.limiter.RecordWrite()
	st, _ := s.ctrl.Status()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "profile": body.ID, "status": st})
}

func (s *Server) handleGMode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := s.limiter.AllowGMode(); err != nil {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": err.Error()})
		return
	}
	entered, err := s.ctrl.ToggleGMode()
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	s.limiter.RecordGMode()
	st, _ := s.ctrl.Status()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "gmode": entered, "status": st})
}

// handleReset bypasses all rate limits per safety invariant #10.
func (s *Server) handleReset(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := s.ctrl.Reset(); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	st, _ := s.ctrl.Status()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "status": st})
}

func (s *Server) handleCurve(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		cpuC, gpuC, rel := s.ctrl.FailsafeLimits()
		writeJSON(w, http.StatusOK, map[string]any{
			"curve":                 s.ctrl.GetCurve(),
			"failsafe_cpu_c":        cpuC,
			"failsafe_gpu_c":        gpuC,
			"failsafe_release_diff": rel,
		})
	case http.MethodPost:
		if err := s.limiter.AllowWrite(); err != nil {
			writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": err.Error()})
			return
		}
		var c core.Curve
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&c); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
			return
		}
		if err := c.Validate(); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		if err := s.ctrl.SetCurve(c); err != nil {
			writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		s.limiter.RecordWrite()
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "curve": c})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleCharge(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := s.limiter.AllowWrite(); err != nil {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": err.Error()})
		return
	}
	var body struct {
		Mode        hal.ChargeMode `json:"mode"`
		CustomStart int            `json:"custom_start"`
		CustomStop  int            `json:"custom_stop"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}
	if !hal.IsAllowedChargeMode(body.Mode) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("invalid charging mode %q", body.Mode)})
		return
	}
	if err := s.ctrl.SetChargeMode(body.Mode, body.CustomStart, body.CustomStop); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	s.limiter.RecordWrite()
	st, _ := s.ctrl.Status()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "mode": body.Mode, "status": st})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
