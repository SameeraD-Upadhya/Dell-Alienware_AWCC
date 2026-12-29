package hal

import "fmt"

const MethodThermalControl = "Thermal_Control"

// writeAllowlist is the compile-time allowlist for AWCC WMI write calls.
// Forbidden methods (FWUpdateGPIOtoggle, MemoryOCControl) are never included.
// Fan boost (Thermal_Control 0x02) is deferred until Phase 7.
var writeAllowlist = map[string]map[byte]bool{
	MethodThermalControl: {
		0x01: true, // set active profile a1
	},
	MethodGameShiftStatus: {
		0x01: true, // toggle Game Shift
	},
}

// IsWriteAllowed reports whether (method, op) is in the compile-time write allowlist.
func IsWriteAllowed(method string, op byte) bool {
	ops, ok := writeAllowlist[method]
	if !ok {
		return false
	}
	return ops[op]
}

// WriteInvoker wraps a WMICaller with the compile-time write allowlist
// and firmware sentinel error checking.
type WriteInvoker struct {
	call WMICaller
}

func NewWriteInvoker(call WMICaller) *WriteInvoker {
	return &WriteInvoker{call: call}
}

func (inv *WriteInvoker) Call(method string, op, a1, a2 byte) (uint32, error) {
	if !IsWriteAllowed(method, op) {
		return 0, fmt.Errorf("wmi write allowlist denied %s op 0x%02X", method, op)
	}
	arg2 := EncodeArg2(op, a1, a2)
	argr, err := inv.call(method, arg2)
	if err != nil {
		return 0, fmt.Errorf("%s(0x%08X): %w", method, arg2, err)
	}
	return CheckWMIResult(argr)
}
