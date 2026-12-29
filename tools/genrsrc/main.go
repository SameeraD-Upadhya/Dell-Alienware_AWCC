// genrsrc generates a minimal x86_64 Windows COFF .syso resource file containing
// an application icon (RT_ICON + RT_GROUP_ICON) and manifest (RT_MANIFEST) using
// only the Go standard library (zero external dependencies, no C compiler).
package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"sort"
)

const (
	coffMachineAMD64      = 0x8664
	scnCntInitializedData = 0x00000040
	scnMemRead            = 0x40000000
	relAMD64Addr32NB      = 0x0003
	symClassStatic        = 3
	rtIcon                = 3
	rtGroupIcon           = 14
	rtManifest            = 24
	langENU               = 0x0409
)

type resourceEntry struct {
	resType uint32
	id      uint32
	lang    uint32
	data    []byte
}

func renderIconPNG() []byte {
	const size = 32
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	bg := color.NRGBA{R: 0x16, G: 0x65, B: 0x80, A: 0xFF}
	fg := color.NRGBA{R: 0xE6, G: 0xF7, B: 0xFF, A: 0xFF}
	cx, cy := float64(size-1)/2, float64(size-1)/2
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx, dy := float64(x)-cx, float64(y)-cy
			r2 := dx*dx + dy*dy
			if r2 <= 14.5*14.5 {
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

func buildGroupIcon(pngLen int, iconID uint16) []byte {
	buf := make([]byte, 20)
	binary.LittleEndian.PutUint16(buf[0:2], 0) // reserved
	binary.LittleEndian.PutUint16(buf[2:4], 1) // type: icon
	binary.LittleEndian.PutUint16(buf[4:6], 1) // count: 1
	buf[6] = 32                                // width
	buf[7] = 32                                // height
	buf[8] = 0                                 // color count
	buf[9] = 0                                 // reserved
	binary.LittleEndian.PutUint16(buf[10:12], 1)
	binary.LittleEndian.PutUint16(buf[12:14], 32)
	binary.LittleEndian.PutUint32(buf[14:18], uint32(pngLen))
	binary.LittleEndian.PutUint16(buf[18:20], iconID)
	return buf
}

// buildCOFF packs sorted resource entries into a valid x86_64 COFF object file.
func buildCOFF(entries []resourceEntry) ([]byte, error) {
	sorted := append([]resourceEntry(nil), entries...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].resType != sorted[j].resType {
			return sorted[i].resType < sorted[j].resType
		}
		if sorted[i].id != sorted[j].id {
			return sorted[i].id < sorted[j].id
		}
		return sorted[i].lang < sorted[j].lang
	})

	// Group by resource type (each type has 1 ID -> 1 language entry for our usage).
	type group struct {
		resType uint32
		items   []resourceEntry
	}
	var groups []group
	for _, e := range sorted {
		if len(groups) == 0 || groups[len(groups)-1].resType != e.resType {
			groups = append(groups, group{resType: e.resType})
		}
		groups[len(groups)-1].items = append(groups[len(groups)-1].items, e)
	}

	dirSize := func(n int) int { return 16 + n*8 }

	// Compute section offsets for the 3-level resource tree:
	// [root dir] [type->id dirs...] [id->lang dirs...] [data entries...] [payloads...]
	rootOff := 0
	idDirOffs := make([]int, len(groups))
	pos := dirSize(len(groups))
	for i, g := range groups {
		idDirOffs[i] = pos
		pos += dirSize(len(g.items))
	}
	langDirOffs := make([]int, len(sorted))
	for i := range sorted {
		langDirOffs[i] = pos
		pos += dirSize(1)
	}
	dataEntryOffs := make([]int, len(sorted))
	for i := range sorted {
		dataEntryOffs[i] = pos
		pos += 16
	}
	payloadOffs := make([]int, len(sorted))
	for i, e := range sorted {
		// 4-byte align payloads.
		if rem := pos % 4; rem != 0 {
			pos += 4 - rem
		}
		payloadOffs[i] = pos
		pos += len(e.data)
	}
	if rem := pos % 4; rem != 0 {
		pos += 4 - rem
	}

	rsrc := make([]byte, pos)
	putDir := func(off, idCount int) {
		binary.LittleEndian.PutUint16(rsrc[off+14:off+16], uint16(idCount))
	}
	putEntry := func(off int, id, target uint32, isDir bool) {
		binary.LittleEndian.PutUint32(rsrc[off:off+4], id)
		if isDir {
			target |= 0x80000000
		}
		binary.LittleEndian.PutUint32(rsrc[off+4:off+8], target)
	}

	putDir(rootOff, len(groups))
	entryIdx := 0
	type reloc struct {
		virtualAddr uint32
		symbolIdx   uint32
		typ         uint16
	}
	var relocs []reloc

	for gi, g := range groups {
		putEntry(rootOff+16+gi*8, g.resType, uint32(idDirOffs[gi]), true)
		putDir(idDirOffs[gi], len(g.items))
		for ii, item := range g.items {
			putEntry(idDirOffs[gi]+16+ii*8, item.id, uint32(langDirOffs[entryIdx]), true)
			putDir(langDirOffs[entryIdx], 1)
			putEntry(langDirOffs[entryIdx]+16, item.lang, uint32(dataEntryOffs[entryIdx]), false)

			de := dataEntryOffs[entryIdx]
			binary.LittleEndian.PutUint32(rsrc[de:de+4], uint32(payloadOffs[entryIdx]))
			binary.LittleEndian.PutUint32(rsrc[de+4:de+8], uint32(len(item.data)))
			// Relocate OffsetToData (RVA relative to image base) against .rsrc symbol index 0.
			relocs = append(relocs, reloc{
				virtualAddr: uint32(de),
				symbolIdx:   0,
				typ:         relAMD64Addr32NB,
			})

			copy(rsrc[payloadOffs[entryIdx]:], item.data)
			entryIdx++
		}
	}

	// COFF layout: FileHeader (20) + SectionHeader (40) + RawData + Relocs (10*N) + SymbolTable (18) + StringTable (4)
	const headerSize = 20
	const secHeaderSize = 40
	rawDataOff := headerSize + secHeaderSize
	relocOff := rawDataOff + len(rsrc)
	symTableOff := relocOff + len(relocs)*10

	var out bytes.Buffer
	// File header
	binary.Write(&out, binary.LittleEndian, uint16(coffMachineAMD64))
	binary.Write(&out, binary.LittleEndian, uint16(1))           // NumberOfSections
	binary.Write(&out, binary.LittleEndian, uint32(0))           // TimeDateStamp
	binary.Write(&out, binary.LittleEndian, uint32(symTableOff)) // PointerToSymbolTable
	binary.Write(&out, binary.LittleEndian, uint32(1))           // NumberOfSymbols
	binary.Write(&out, binary.LittleEndian, uint16(0))           // SizeOfOptionalHeader
	binary.Write(&out, binary.LittleEndian, uint16(0))           // Characteristics

	// Section header for ".rsrc"
	var secName [8]byte
	copy(secName[:], ".rsrc")
	out.Write(secName[:])
	binary.Write(&out, binary.LittleEndian, uint32(0))                                // VirtualSize
	binary.Write(&out, binary.LittleEndian, uint32(0))                                // VirtualAddress
	binary.Write(&out, binary.LittleEndian, uint32(len(rsrc)))                        // SizeOfRawData
	binary.Write(&out, binary.LittleEndian, uint32(rawDataOff))                       // PointerToRawData
	binary.Write(&out, binary.LittleEndian, uint32(relocOff))                         // PointerToRelocations
	binary.Write(&out, binary.LittleEndian, uint32(0))                                // PointerToLinenumbers
	binary.Write(&out, binary.LittleEndian, uint16(len(relocs)))                      // NumberOfRelocations
	binary.Write(&out, binary.LittleEndian, uint16(0))                                // NumberOfLinenumbers
	binary.Write(&out, binary.LittleEndian, uint32(scnCntInitializedData|scnMemRead)) // Characteristics

	out.Write(rsrc)
	for _, rl := range relocs {
		binary.Write(&out, binary.LittleEndian, rl.virtualAddr)
		binary.Write(&out, binary.LittleEndian, rl.symbolIdx)
		binary.Write(&out, binary.LittleEndian, rl.typ)
	}

	// Single static symbol for section ".rsrc" (section index 1).
	out.Write(secName[:])
	binary.Write(&out, binary.LittleEndian, uint32(0))
	binary.Write(&out, binary.LittleEndian, int16(1))
	binary.Write(&out, binary.LittleEndian, uint16(0))
	binary.Write(&out, binary.LittleEndian, uint8(symClassStatic))
	binary.Write(&out, binary.LittleEndian, uint8(0))

	// Empty string table (size = 4).
	binary.Write(&out, binary.LittleEndian, uint32(4))

	return out.Bytes(), nil
}

func main() {
	manifestPath := flag.String("manifest", "", "path to Windows application manifest XML")
	outPath := flag.String("out", "", "output .syso path")
	flag.Parse()

	if *manifestPath == "" || *outPath == "" {
		fmt.Fprintln(os.Stderr, "usage: genrsrc -manifest <file> -out <file.syso>")
		os.Exit(1)
	}
	manifest, err := os.ReadFile(*manifestPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read manifest: %v\n", err)
		os.Exit(1)
	}
	iconPNG := renderIconPNG()
	entries := []resourceEntry{
		{resType: rtIcon, id: 1, lang: langENU, data: iconPNG},
		{resType: rtGroupIcon, id: 1, lang: langENU, data: buildGroupIcon(len(iconPNG), 1)},
		{resType: rtManifest, id: 1, lang: langENU, data: manifest},
	}
	coff, err := buildCOFF(entries)
	if err != nil {
		fmt.Fprintf(os.Stderr, "build coff: %v\n", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*outPath, coff, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write %s: %v\n", *outPath, err)
		os.Exit(1)
	}
	fmt.Printf("wrote %s (%d bytes)\n", *outPath, len(coff))
}
