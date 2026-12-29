package hal

import "testing"

func fakeAWCC(responses map[string]map[uint32]uint32) WMICaller {
	return func(method string, arg2 uint32) (uint32, error) {
		if m, ok := responses[method]; ok {
			if v, ok := m[arg2]; ok {
				return v, nil
			}
		}
		return 0xFFFFFFFF, nil
	}
}

func TestAWCCReaderDiscover(t *testing.T) {
	r := NewAWCCReader(fakeAWCC(map[string]map[uint32]uint32{
		MethodThermalInfo: {
			EncodeArg2(0x02, 0, 0):    uint32(2) | uint32(2)<<8 | uint32(1)<<16 | uint32(2)<<24,
			EncodeArg2(0x03, 0, 0):    0x32,
			EncodeArg2(0x03, 1, 0):    0x33,
			EncodeArg2(0x03, 2, 0):    0x01,
			EncodeArg2(0x03, 3, 0):    0x06,
			EncodeArg2(0x03, 5, 0):    0xA0, // index 4 is unknown
			EncodeArg2(0x03, 6, 0):    0xAB,
			EncodeArg2(0x0A, 0, 0):    0xA0,
			EncodeArg2(0x0C, 0x32, 0): 0,
		},
		MethodGetFanSensors: {
			EncodeArg2(0x01, 0x32, 0): 1,
			EncodeArg2(0x02, 0x32, 0): 0x01,
			EncodeArg2(0x01, 0x33, 0): 1,
			EncodeArg2(0x02, 0x33, 0): 0x06,
		},
		MethodGameShiftStatus: {
			EncodeArg2(0x02, 0, 0): 0,
		},
	}))

	caps, err := r.Discover()
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(caps.Fans) != 2 || caps.Fans[0].ID != 0x32 || caps.Fans[0].Name != "CPU Fan" || caps.Fans[1].Name != "GPU Fan" {
		t.Fatalf("unexpected fans: %+v", caps.Fans)
	}
	if len(caps.Sensors) != 2 || caps.Sensors[0].Name != "CPU" || caps.Sensors[1].Name != "GPU" {
		t.Fatalf("unexpected sensors: %+v", caps.Sensors)
	}
	if len(caps.Profiles) != 2 || caps.Profiles[0].Name != "Balanced" || caps.Profiles[1].Name != "G-Mode" {
		t.Fatalf("unexpected profiles: %+v", caps.Profiles)
	}
	if caps.BalancedID != 0xA0 || !caps.HasBoost || !caps.HasGameShift {
		t.Fatalf("unexpected caps flags: %+v", caps)
	}
}

func TestAWCCProfileOrdering(t *testing.T) {
	r := NewAWCCReader(fakeAWCC(map[string]map[uint32]uint32{
		MethodThermalInfo: {
			EncodeArg2(0x02, 0, 0): uint32(4) << 24,
			EncodeArg2(0x03, 0, 0): 0xA0, // Balanced
			EncodeArg2(0x03, 1, 0): 0xA1, // Performance
			EncodeArg2(0x03, 2, 0): 0xA5, // Battery
			EncodeArg2(0x03, 3, 0): 0xA3, // Quiet
			EncodeArg2(0x0A, 0, 0): 0xA0,
		},
	}))

	caps, err := r.Discover()
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	want := []string{"Battery", "Quiet", "Balanced", "Performance"}
	if len(caps.Profiles) != len(want) {
		t.Fatalf("got %+v, want %v", caps.Profiles, want)
	}
	for i, name := range want {
		if caps.Profiles[i].Name != name {
			t.Errorf("profile[%d] = %q, want %q", i, caps.Profiles[i].Name, name)
		}
	}
}

func TestAWCCReaderReadings(t *testing.T) {
	r := NewAWCCReader(fakeAWCC(map[string]map[uint32]uint32{
		MethodThermalInfo: {
			EncodeArg2(0x04, 0x01, 0): 67,
			EncodeArg2(0x05, 0x32, 0): 3100,
			EncodeArg2(0x0B, 0, 0):    0xA0,
			EncodeArg2(0x0C, 0x32, 0): 40,
		},
	}))

	if temp, err := r.ReadTemp(0x01); err != nil || temp != 67 {
		t.Fatalf("ReadTemp = (%d, %v), want (67, nil)", temp, err)
	}
	if rpm, err := r.ReadRPM(0x32); err != nil || rpm != 3100 {
		t.Fatalf("ReadRPM = (%d, %v), want (3100, nil)", rpm, err)
	}
	if p, err := r.ReadProfile(); err != nil || p != 0xA0 {
		t.Fatalf("ReadProfile = (0x%X, %v), want (0xA0, nil)", p, err)
	}
	if b, err := r.ReadBoost(0x32); err != nil || b != 40 {
		t.Fatalf("ReadBoost = (%d, %v), want (40, nil)", b, err)
	}
}

func TestAWCCReaderGameShift(t *testing.T) {
	off := NewAWCCReader(fakeAWCC(map[string]map[uint32]uint32{
		MethodGameShiftStatus: {EncodeArg2(0x02, 0, 0): 0},
	}))
	if gs, err := off.ReadGameShift(); err != nil || gs {
		t.Fatalf("expected (false, nil), got (%v, %v)", gs, err)
	}

	on := NewAWCCReader(fakeAWCC(map[string]map[uint32]uint32{
		MethodGameShiftStatus: {EncodeArg2(0x02, 0, 0): 1},
	}))
	if gs, err := on.ReadGameShift(); err != nil || !gs {
		t.Fatalf("expected (true, nil), got (%v, %v)", gs, err)
	}
}
