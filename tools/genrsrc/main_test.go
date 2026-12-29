package main

import (
	"encoding/binary"
	"testing"
)

func TestBuildCOFFHeaderAndRelocs(t *testing.T) {
	icon := renderIconPNG()
	coff, err := buildCOFF([]resourceEntry{
		{resType: rtIcon, id: 1, lang: langENU, data: icon},
		{resType: rtGroupIcon, id: 1, lang: langENU, data: buildGroupIcon(len(icon), 1)},
		{resType: rtManifest, id: 1, lang: langENU, data: []byte("<assembly/>")},
	})
	if err != nil {
		t.Fatalf("buildCOFF: %v", err)
	}
	if len(coff) < 60 {
		t.Fatalf("COFF too short: %d", len(coff))
	}
	if got := binary.LittleEndian.Uint16(coff[0:2]); got != coffMachineAMD64 {
		t.Fatalf("machine = 0x%X, want 0x%X", got, coffMachineAMD64)
	}
	if got := binary.LittleEndian.Uint16(coff[2:4]); got != 1 {
		t.Fatalf("sections = %d, want 1", got)
	}
	if name := string(coff[20:25]); name != ".rsrc" {
		t.Fatalf("section name = %q, want .rsrc", name)
	}
	if nReloc := binary.LittleEndian.Uint16(coff[52:54]); nReloc != 3 {
		t.Fatalf("relocations = %d, want 3", nReloc)
	}
}
