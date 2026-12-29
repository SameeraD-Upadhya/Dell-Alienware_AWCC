package hal

import "testing"

func TestEncodeArg2(t *testing.T) {
	tests := []struct {
		op, a1, a2 byte
		want       uint32
	}{
		{0x02, 0x00, 0x00, 0x00000002},
		{0x03, 0x01, 0x00, 0x00000103},
		{0x02, 0x32, 0xFF, 0x00FF3202},
		{0x01, 0xAB, 0x00, 0x0000AB01},
	}
	for _, tc := range tests {
		if got := EncodeArg2(tc.op, tc.a1, tc.a2); got != tc.want {
			t.Errorf("EncodeArg2(0x%02X, 0x%02X, 0x%02X) = 0x%08X, want 0x%08X",
				tc.op, tc.a1, tc.a2, got, tc.want)
		}
	}
}

func TestCheckWMIResult(t *testing.T) {
	if v, err := CheckWMIResult(0x1234); err != nil || v != 0x1234 {
		t.Fatalf("unexpected result (%#x, %v)", v, err)
	}
	if _, err := CheckWMIResult(0xFFFFFFFF); err == nil {
		t.Fatal("expected error for 0xFFFFFFFF")
	}
	if _, err := CheckWMIResult(0xFFFFFFFE); err == nil {
		t.Fatal("expected error for 0xFFFFFFFE")
	}
}
