package hal

import "testing"

func TestParseAndOrderChargeModes(t *testing.T) {
	cases := map[string]ChargeMode{
		"adaptive":      ChargeModeAdaptive,
		"always-ac":     ChargeModeAlwaysAC,
		"PrimAcUse":     ChargeModeAlwaysAC,
		"express":       ChargeModeExpress,
		"ExpressCharge": ChargeModeExpress,
		"standard":      ChargeModeStandard,
		"custom":        ChargeModeCustom,
		"long_life":     ChargeModeAlwaysAC,
	}
	for in, want := range cases {
		got, err := ParseChargeMode(in)
		if err != nil || got != want {
			t.Fatalf("ParseChargeMode(%q) = (%q, %v), want %q", in, got, err, want)
		}
	}
	if _, err := ParseChargeMode("turbo"); err == nil {
		t.Fatal("expected error for unknown charge mode")
	}

	ordered := OrderChargeModes([]ChargeMode{ChargeModeCustom, ChargeModeStandard, ChargeModeAdaptive, ChargeMode("Bogus"), ChargeModeExpress, ChargeModeAlwaysAC, ChargeModeAdaptive})
	want := []ChargeMode{ChargeModeAdaptive, ChargeModeAlwaysAC, ChargeModeExpress, ChargeModeStandard, ChargeModeCustom}
	if len(ordered) != len(want) {
		t.Fatalf("OrderChargeModes len = %d, want %d (%v)", len(ordered), len(want), ordered)
	}
	for i := range want {
		if ordered[i] != want[i] {
			t.Fatalf("OrderChargeModes[%d] = %s, want %s", i, ordered[i], want[i])
		}
	}
}

func TestValidateChargeRequestAndOrdering(t *testing.T) {
	caps := ChargeCapabilities{
		Supported: true,
		Modes:     []ChargeMode{ChargeModeAdaptive, ChargeModeStandard, ChargeModeCustom},
		MinStart:  50,
		MaxStart:  95,
		MinStop:   55,
		MaxStop:   100,
	}
	if err := ValidateChargeRequest(caps, ChargeModeAdaptive, 0, 0); err != nil {
		t.Fatalf("valid adaptive rejected: %v", err)
	}
	if err := ValidateChargeRequest(caps, ChargeModeExpress, 0, 0); err == nil {
		t.Fatal("expected unsupported firmware mode rejected")
	}
	if err := ValidateChargeRequest(caps, ChargeModeCustom, 49, 80); err == nil {
		t.Fatal("expected start < 50 rejected")
	}
	if err := ValidateChargeRequest(caps, ChargeModeCustom, 70, 101); err == nil {
		t.Fatal("expected stop > 100 rejected")
	}
	if err := ValidateChargeRequest(caps, ChargeModeCustom, 80, 84); err == nil {
		t.Fatal("expected gap < 5 rejected")
	}
	if err := ValidateChargeRequest(caps, ChargeModeCustom, 75, 80); err != nil {
		t.Fatalf("valid custom 75-80 rejected: %v", err)
	}
	if !ChargeThresholdWriteOrder(70, 80, 85, 95) {
		t.Fatal("expected stop-first when raising range 70-80 -> 85-95")
	}
	if ChargeThresholdWriteOrder(70, 80, 50, 60) {
		t.Fatal("expected start-first when lowering range 70-80 -> 50-60")
	}
}

func TestMockCharge(t *testing.T) {
	mc := NewMockCharge()
	if err := mc.SetChargeMode(ChargeModeCustom, 60, 85); err != nil {
		t.Fatalf("SetChargeMode: %v", err)
	}
	st, err := mc.ReadCharge()
	if err != nil {
		t.Fatalf("ReadCharge: %v", err)
	}
	if st.Mode != ChargeModeCustom || st.CustomStart != 60 || st.CustomStop != 85 {
		t.Fatalf("unexpected status: %+v", st)
	}
}
