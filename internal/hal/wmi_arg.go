package hal

import "fmt"

const (
	wmiErrFail    uint32 = 0xFFFFFFFF
	wmiErrInvalid uint32 = 0xFFFFFFFE
)

// EncodeArg2 packs an AWCC WMI operation code and up to two byte arguments
// into the uint32 arg2 expected by AWCCWmiMethodFunction.
func EncodeArg2(op, a1, a2 byte) uint32 {
	return uint32(op) | uint32(a1)<<8 | uint32(a2)<<16
}

// CheckWMIResult converts firmware sentinel failure values into an error.
func CheckWMIResult(argr uint32) (uint32, error) {
	switch argr {
	case wmiErrFail:
		return 0, fmt.Errorf("wmi firmware error: 0x%X", argr)
	case wmiErrInvalid:
		return 0, fmt.Errorf("wmi invalid argument: 0x%X", argr)
	default:
		return argr, nil
	}
}
