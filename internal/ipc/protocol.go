package ipc

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/core"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

const (
	DefaultSocketPath = "/run/g15ctrl/g15ctrl.sock"
	MaxLineBytes      = 4096
)

type Request struct {
	Cmd         string         `json:"cmd"`
	Arg         string         `json:"arg,omitempty"`
	Curve       *core.Curve    `json:"curve,omitempty"`
	ChargeMode  hal.ChargeMode `json:"charge_mode,omitempty"`
	ChargeStart int            `json:"charge_start,omitempty"`
	ChargeStop  int            `json:"charge_stop,omitempty"`
}

type Response struct {
	OK             bool              `json:"ok"`
	Error          string            `json:"error,omitempty"`
	Message        string            `json:"message,omitempty"`
	Profile        byte              `json:"profile,omitempty"`
	GameShift      bool              `json:"gameshift,omitempty"`
	ReadOnly       bool              `json:"read_only,omitempty"`
	Temps          map[byte]int      `json:"temps,omitempty"`
	RPMs           map[byte]int      `json:"rpms,omitempty"`
	Boosts         map[byte]byte     `json:"boosts,omitempty"`
	BalancedID     byte              `json:"balanced_id,omitempty"`
	HasBoost       bool              `json:"has_boost,omitempty"`
	HasGameShift   bool              `json:"has_gameshift,omitempty"`
	Fans           []hal.Fan         `json:"fans,omitempty"`
	Sensors        []hal.Sensor      `json:"sensors,omitempty"`
	Profiles       []hal.Profile     `json:"profiles,omitempty"`
	Curve          *core.Curve       `json:"curve,omitempty"`
	Charge         *hal.ChargeStatus `json:"charge,omitempty"`
	FailsafeCPUC   int               `json:"failsafe_cpu_c,omitempty"`
	FailsafeGPUC   int               `json:"failsafe_gpu_c,omitempty"`
	FailsafeOffset int               `json:"failsafe_release_offset_c,omitempty"`
}

// WriteJSON writes v as a single newline-delimited JSON line.
func WriteJSON(w io.Writer, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if len(data)+1 > MaxLineBytes {
		return fmt.Errorf("ipc message exceeds %d bytes", MaxLineBytes)
	}
	data = append(data, '\n')
	_, err = w.Write(data)
	return err
}

// ReadJSON reads one newline-delimited JSON line up to MaxLineBytes into v.
func ReadJSON(r io.Reader, v any) error {
	lr := io.LimitReader(r, MaxLineBytes+1)
	br := bufio.NewReader(lr)
	line, err := br.ReadBytes('\n')
	if err != nil && err != io.EOF {
		return err
	}
	if len(line) > MaxLineBytes {
		return fmt.Errorf("ipc message exceeds %d bytes", MaxLineBytes)
	}
	if len(line) == 0 {
		return io.EOF
	}
	return json.Unmarshal(line, v)
}
