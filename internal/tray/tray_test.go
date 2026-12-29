package tray

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestIconsValidPNGAndICO(t *testing.T) {
	pngMagic := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n'}
	for _, gm := range []bool{false, true} {
		pngBytes := renderPNG(gm)
		if !bytes.HasPrefix(pngBytes, pngMagic) {
			t.Fatalf("gmode=%t: invalid PNG header", gm)
		}
		ico := wrapPNGAsICO(pngBytes, 32)
		if len(ico) != 22+len(pngBytes) {
			t.Fatalf("gmode=%t: unexpected ICO length %d", gm, len(ico))
		}
		if binary.LittleEndian.Uint16(ico[0:2]) != 0 || binary.LittleEndian.Uint16(ico[2:4]) != 1 || binary.LittleEndian.Uint16(ico[4:6]) != 1 {
			t.Fatalf("gmode=%t: invalid ICO header", gm)
		}
		if !bytes.HasPrefix(ico[22:], pngMagic) {
			t.Fatalf("gmode=%t: ICO payload is not PNG", gm)
		}
	}
}
