package hal

import (
	"testing"
)

func TestReadOnlyInvokerAllowlist(t *testing.T) {
	var called int
	inv := NewReadOnlyInvoker(func(method string, arg2 uint32) (uint32, error) {
		called++
		return 0x42, nil
	})

	// Allowed read-only call
	v, err := inv.Call(MethodThermalInfo, 0x04, 0x01, 0x00)
	if err != nil || v != 0x42 || called != 1 {
		t.Fatalf("expected allowed call to succeed, got (%#x, %v), called=%d", v, err, called)
	}

	// Denied calls must never reach the underlying caller
	denied := []struct {
		method string
		op     byte
	}{
		{"Thermal_Control", 0x01},
		{"Thermal_Control", 0x02},
		{MethodGameShiftStatus, 0x01}, // toggle
		{"FWUpdateGPIOtoggle", 0x00},
		{"MemoryOCControl", 0x00},
		{MethodThermalInfo, 0xFF},
		{"UnknownMethod", 0x02},
	}
	for _, tc := range denied {
		if _, err := inv.Call(tc.method, tc.op, 0, 0); err == nil {
			t.Errorf("expected %s op 0x%02X to be denied", tc.method, tc.op)
		}
	}
	if called != 1 {
		t.Fatalf("denied call leaked to underlying caller: called=%d, want 1", called)
	}
}
