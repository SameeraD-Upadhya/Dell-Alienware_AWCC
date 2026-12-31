//go:build linux

package tray

import (
	"errors"
	"fmt"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/core"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/ipc"
)

// LinuxIPCClient implements tray.Backend by talking to the root daemon over Unix socket IPC.
type LinuxIPCClient struct {
	socketPath string
	caps       hal.Capabilities
}

func NewLinuxIPCClient(socketPath string) (*LinuxIPCClient, error) {
	if socketPath == "" {
		socketPath = ipc.DefaultSocketPath
	}
	resp, err := ipc.Send(socketPath, ipc.Request{Cmd: "caps"})
	if err != nil {
		return nil, fmt.Errorf("connect g15ctrl daemon at %s: %w", socketPath, err)
	}
	if !resp.OK {
		return nil, errors.New(resp.Error)
	}
	return &LinuxIPCClient{
		socketPath: socketPath,
		caps: hal.Capabilities{
			Fans:         resp.Fans,
			Sensors:      resp.Sensors,
			Profiles:     resp.Profiles,
			BalancedID:   resp.BalancedID,
			HasBoost:     resp.HasBoost,
			HasGameShift: resp.HasGameShift,
		},
	}, nil
}

func (c *LinuxIPCClient) Caps() hal.Capabilities {
	return c.caps
}

func (c *LinuxIPCClient) Status() (StatusView, error) {
	resp, err := ipc.Send(c.socketPath, ipc.Request{Cmd: "status"})
	if err != nil {
		return StatusView{}, err
	}
	if !resp.OK {
		return StatusView{}, errors.New(resp.Error)
	}
	st := StatusView{
		Profile:   resp.Profile,
		GameShift: resp.GameShift,
		ReadOnly:  resp.ReadOnly,
		Temps:     resp.Temps,
		RPMs:      resp.RPMs,
		Boosts:    resp.Boosts,
		Charge:    hal.ChargeStatus{BatteryPct: -1},
	}
	if resp.Charge != nil {
		st.Charge = *resp.Charge
	}
	return st, nil
}

func (c *LinuxIPCClient) SetProfile(id byte) error {
	resp, err := ipc.Send(c.socketPath, ipc.Request{Cmd: "mode", Arg: fmt.Sprintf("0x%02X", id)})
	if err != nil {
		return err
	}
	if !resp.OK {
		return errors.New(resp.Error)
	}
	return nil
}

func (c *LinuxIPCClient) ToggleGMode() (bool, error) {
	resp, err := ipc.Send(c.socketPath, ipc.Request{Cmd: "gmode"})
	if err != nil {
		return false, err
	}
	if !resp.OK {
		return false, errors.New(resp.Error)
	}
	return resp.Profile == hal.ProfileGMode, nil
}

func (c *LinuxIPCClient) Reset() error {
	resp, err := ipc.Send(c.socketPath, ipc.Request{Cmd: "reset"})
	if err != nil {
		return err
	}
	if !resp.OK {
		return errors.New(resp.Error)
	}
	return nil
}

func (c *LinuxIPCClient) GetCurve() core.Curve {
	resp, err := ipc.Send(c.socketPath, ipc.Request{Cmd: "curve_get"})
	if err != nil || !resp.OK || resp.Curve == nil {
		return core.DefaultCurve()
	}
	return *resp.Curve
}

func (c *LinuxIPCClient) SetCurve(curve core.Curve) error {
	resp, err := ipc.Send(c.socketPath, ipc.Request{Cmd: "curve_set", Curve: &curve})
	if err != nil {
		return err
	}
	if !resp.OK {
		return errors.New(resp.Error)
	}
	return nil
}

func (c *LinuxIPCClient) SetChargeMode(mode hal.ChargeMode, customStart, customStop int) error {
	resp, err := ipc.Send(c.socketPath, ipc.Request{
		Cmd:         "charge_set",
		ChargeMode:  mode,
		ChargeStart: customStart,
		ChargeStop:  customStop,
	})
	if err != nil {
		return err
	}
	if !resp.OK {
		return errors.New(resp.Error)
	}
	return nil
}

func (c *LinuxIPCClient) FailsafeLimits() (cpuC, gpuC, releaseOffset int) {
	resp, err := ipc.Send(c.socketPath, ipc.Request{Cmd: "curve_get"})
	if err != nil || !resp.OK || resp.FailsafeCPUC == 0 {
		return 95, 87, 8
	}
	return resp.FailsafeCPUC, resp.FailsafeGPUC, resp.FailsafeOffset
}

func (c *LinuxIPCClient) Close() error {
	return nil
}
