package tray

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"runtime"
)

// Icon returns encoded tray icon bytes (ICO wrapping PNG on Windows, PNG elsewhere).
func Icon(gmode bool) []byte {
	pngBytes := renderPNG(gmode)
	if runtime.GOOS == "windows" {
		return wrapPNGAsICO(pngBytes, 32)
	}
	return pngBytes
}

func renderPNG(gmode bool) []byte {
	const size = 32
	img := image.NewNRGBA(image.Rect(0, 0, size, size))

	bg := color.NRGBA{R: 0x16, G: 0x65, B: 0x80, A: 0xFF} // cool teal for normal
	fg := color.NRGBA{R: 0xE6, G: 0xF7, B: 0xFF, A: 0xFF}
	if gmode {
		bg = color.NRGBA{R: 0xC2, G: 0x2A, B: 0x2A, A: 0xFF} // crimson for G-Mode
		fg = color.NRGBA{R: 0xFF, G: 0xF2, B: 0xCC, A: 0xFF}
	}

	cx, cy := float64(size-1)/2, float64(size-1)/2
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) - cx
			dy := float64(y) - cy
			r2 := dx*dx + dy*dy
			if r2 <= 14.5*14.5 {
				// Inner ring accents the active mode cleanly at 16px and 32px.
				if r2 >= 7.0*7.0 && r2 <= 10.0*10.0 {
					img.SetNRGBA(x, y, fg)
				} else {
					img.SetNRGBA(x, y, bg)
				}
			}
		}
	}

	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

// wrapPNGAsICO embeds a PNG payload in a single-image ICO container.
func wrapPNGAsICO(pngData []byte, size byte) []byte {
	out := make([]byte, 22+len(pngData))
	// ICONDIR
	binary.LittleEndian.PutUint16(out[0:2], 0) // reserved
	binary.LittleEndian.PutUint16(out[2:4], 1) // type: icon
	binary.LittleEndian.PutUint16(out[4:6], 1) // count: 1
	// ICONDIRENTRY
	out[6] = size
	out[7] = size
	out[8] = 0
	out[9] = 0
	binary.LittleEndian.PutUint16(out[10:12], 1)  // color planes
	binary.LittleEndian.PutUint16(out[12:14], 32) // bits per pixel
	binary.LittleEndian.PutUint32(out[14:18], uint32(len(pngData)))
	binary.LittleEndian.PutUint32(out[18:22], 22) // offset to image data
	copy(out[22:], pngData)
	return out
}
