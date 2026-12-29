package hal

import "testing"

func TestWriteInvokerAllowlist(t *testing.T) {
	var called int
	inv := NewWriteInvoker(func(method string, arg2 uint32) (uint32, error) {
		called++
		return 0, nil
	})

	if _, err := inv.Call(MethodThermalControl, 0x01, 0xA0, 0x00); err != nil {
		t.Fatalf("expected Thermal_Control 0x01 allowed, got %v", err)
	}
	if _, err := inv.Call(MethodThermalControl, 0x02, 0x32, 0x40); err != nil {
		t.Fatalf("expected Thermal_Control 0x02 allowed, got %v", err)
	}
	if _, err := inv.Call(MethodGameShiftStatus, 0x01, 0x00, 0x00); err != nil {
		t.Fatalf("expected GameShiftStatus 0x01 allowed, got %v", err)
	}
	if called != 3 {
		t.Fatalf("expected 3 calls, got %d", called)
	}

	denied := []struct {
		method string
		op     byte
	}{
		{MethodThermalControl, 0x03},
		{MethodThermalInfo, 0x04},     // reads go through ReadOnlyInvoker
		{MethodGameShiftStatus, 0x02}, // read goes through ReadOnlyInvoker
		{"FWUpdateGPIOtoggle", 0x00},
		{"MemoryOCControl", 0x00},
		{"UnknownMethod", 0x01},
	}
	for _, tc := range denied {
		if _, err := inv.Call(tc.method, tc.op, 0, 0); err == nil {
			t.Errorf("expected %s op 0x%02X denied", tc.method, tc.op)
		}
	}
	if called != 3 {
		t.Fatalf("denied write leaked to caller: called=%d, want 3", called)
	}
}
