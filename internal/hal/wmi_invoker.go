package hal

import "fmt"

const (
	MethodThermalInfo     = "Thermal_Information"
	MethodGetFanSensors   = "GetFanSensors"
	MethodGameShiftStatus = "GameShiftStatus"
)

// readOnlyAllowlist is the compile-time allowlist for read-only AWCC WMI calls.
// Write methods (Thermal_Control, GameShiftStatus 0x01) and forbidden methods
// (FWUpdateGPIOtoggle, MemoryOCControl) are intentionally excluded.
var readOnlyAllowlist = map[string]map[byte]bool{
	MethodThermalInfo: {
		0x02: true, // counts: fans, sensors, unknown, profiles
		0x03: true, // resource ID at index a1
		0x04: true, // temperature of sensor a1
		0x05: true, // RPM of fan a1
		0x0A: true, // balanced profile ID
		0x0B: true, // active profile ID
		0x0C: true, // boost of fan a1
	},
	MethodGetFanSensors: {
		0x01: true, // sensor count / first sensors linked to fan a1
		0x02: true, // sensors linked to fan a1
	},
	MethodGameShiftStatus: {
		0x02: true, // read Game Shift status
	},
}

// WMICaller invokes a single AWCC WMI method with uint32 arg2 and returns argr.
type WMICaller func(method string, arg2 uint32) (uint32, error)

// IsReadOnlyAllowed reports whether (method, op) is in the read-only allowlist.
func IsReadOnlyAllowed(method string, op byte) bool {
	ops, ok := readOnlyAllowlist[method]
	if !ok {
		return false
	}
	return ops[op]
}

// ReadOnlyInvoker wraps a WMICaller with the compile-time read-only allowlist
// and firmware sentinel error checking.
type ReadOnlyInvoker struct {
	call WMICaller
}

func NewReadOnlyInvoker(call WMICaller) *ReadOnlyInvoker {
	return &ReadOnlyInvoker{call: call}
}

func (inv *ReadOnlyInvoker) Call(method string, op, a1, a2 byte) (uint32, error) {
	if !IsReadOnlyAllowed(method, op) {
		return 0, fmt.Errorf("wmi read-only allowlist denied %s op 0x%02X", method, op)
	}
	arg2 := EncodeArg2(op, a1, a2)
	argr, err := inv.call(method, arg2)
	if err != nil {
		return 0, fmt.Errorf("%s(0x%08X): %w", method, arg2, err)
	}
	return CheckWMIResult(argr)
}
