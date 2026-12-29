package hal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiscoverAndReadLinuxHwmon(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "class", "hwmon", "hwmon3")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"name":        "alienware_wmi\n",
		"temp1_label": "CPU\n",
		"temp1_input": "62000\n",
		"temp2_input": "54000\n",
		"fan1_label":  "CPU Fan\n",
		"fan1_input":  "2800\n",
		"fan1_boost":  "25\n",
	}
	for k, v := range files {
		if err := os.WriteFile(filepath.Join(dir, k), []byte(v), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	info, err := DiscoverLinuxHwmon(root)
	if err != nil {
		t.Fatalf("DiscoverLinuxHwmon: %v", err)
	}
	if len(info.Temps) != 2 || info.Temps[0].Label != "CPU" || info.Temps[1].Label != "Temp 2" {
		t.Fatalf("unexpected temps: %+v", info.Temps)
	}
	if len(info.Fans) != 1 || info.Fans[0].Label != "CPU Fan" {
		t.Fatalf("unexpected fans: %+v", info.Fans)
	}
	if len(info.Boosts) != 1 || info.Boosts[0].Index != 1 {
		t.Fatalf("unexpected boosts: %+v", info.Boosts)
	}

	tempC, err := ReadLinuxTempC(info.Temps[0].Path)
	if err != nil || tempC != 62 {
		t.Fatalf("ReadLinuxTempC = (%d, %v), want (62, nil)", tempC, err)
	}
	rpm, err := ReadLinuxIntFile(info.Fans[0].Path)
	if err != nil || rpm != 2800 {
		t.Fatalf("ReadLinuxIntFile rpm = (%d, %v), want (2800, nil)", rpm, err)
	}
	boost, err := ReadLinuxIntFile(info.Boosts[0].Path)
	if err != nil || boost != 25 {
		t.Fatalf("ReadLinuxIntFile boost = (%d, %v), want (25, nil)", boost, err)
	}
}
