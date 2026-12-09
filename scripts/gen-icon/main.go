package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

func main() {
	root, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	sizes := []int{16, 32, 48, 256}
	pngFrames := make([][]byte, len(sizes))
	for i, sz := range sizes {
		img := renderIcon(sz)
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			panic(err)
		}
		pngFrames[i] = buf.Bytes()
	}

	icoPath := filepath.Join(root, "assets", "icon.ico")
	if err := os.MkdirAll(filepath.Dir(icoPath), 0o755); err != nil {
		panic(err)
	}
	if err := os.WriteFile(icoPath, buildICO(sizes, pngFrames), 0o644); err != nil {
		panic(err)
	}

	svgPath := filepath.Join(root, "web", "favicon.svg")
	if err := os.WriteFile(svgPath, []byte(faviconSVG), 0o644); err != nil {
		panic(err)
	}

	sysoPath := filepath.Join(root, "cmd", "arena-converter", "rsrc_windows_amd64.syso")
	if err := os.WriteFile(sysoPath, buildWindowsIconSYSO(sizes, pngFrames), 0o644); err != nil {
		panic(err)
	}

	fmt.Printf("Generated:\n  %s\n  %s\n  %s\n", icoPath, svgPath, sysoPath)
}

const faviconSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64">
  <defs>
    <linearGradient id="bg" x1="0" y1="0" x2="1" y2="1">
      <stop offset="0%" stop-color="#14192b"/>
      <stop offset="100%" stop-color="#07090f"/>
    </linearGradient>
    <linearGradient id="screen" x1="0" y1="0" x2="1" y2="0.4">
      <stop offset="0%" stop-color="#6d4aff"/>
      <stop offset="55%" stop-color="#2563eb"/>
      <stop offset="100%" stop-color="#22d3ee"/>
    </linearGradient>
  </defs>
  <rect x="2" y="2" width="60" height="60" rx="14" fill="url(#bg)" stroke="#6d4aff" stroke-opacity="0.45" stroke-width="2"/>
  <rect x="7" y="22" width="50" height="20" rx="4" fill="url(#screen)"/>
  <polygon points="28,27 39,32 28,37" fill="#ffffff"/>
</svg>
`

// renderIcon draws a crisp antialiased Arena Converter icon at size x size using 4x supersampling.
func renderIcon(size int) image.Image {
	const ss = 4
	img := image.NewNRGBA(image.Rect(0, 0, size, size))

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			var rSum, gSum, bSum, aSum float64
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					u := (float64(x) + (float64(sx)+0.5)/ss) / float64(size)
					v := (float64(y) + (float64(sy)+0.5)/ss) / float64(size)
					r, g, b, a := sampleIcon(u, v)
					rSum += r * a
					gSum += g * a
					bSum += b * a
					aSum += a
				}
			}
			n := float64(ss * ss)
			a := aSum / n
			if a <= 0.0001 {
				continue
			}
			r := clampByte((rSum / aSum) * 255)
			g := clampByte((gSum / aSum) * 255)
			b := clampByte((bSum / aSum) * 255)
			img.SetNRGBA(x, y, color.NRGBA{R: r, G: g, B: b, A: clampByte(a * 255)})
		}
	}
	return img
}

func sampleIcon(u, v float64) (r, g, b, a float64) {
	// Outer rounded square container
	dOuter := sdRoundedBox(u-0.5, v-0.5, 0.46, 0.46, 0.21)
	if dOuter > 0 {
		return 0, 0, 0, 0
	}

	// Dark slate gradient background
	tBg := clamp01((u + v) * 0.5)
	r = lerp(0.082, 0.027, tBg)
	g = lerp(0.102, 0.035, tBg)
	b = lerp(0.176, 0.059, tBg)
	a = 1.0

	// Subtle violet/cyan top-left & bottom-right radial aura
	dGlow1 := math.Hypot(u-0.2, v-0.25)
	if dGlow1 < 0.55 {
		k := (1 - dGlow1/0.55) * 0.22
		r += k * 0.43
		g += k * 0.29
		b += k * 1.0
	}
	dGlow2 := math.Hypot(u-0.82, v-0.75)
	if dGlow2 < 0.5 {
		k := (1 - dGlow2/0.5) * 0.16
		r += k * 0.13
		g += k * 0.83
		b += k * 0.93
	}

	// Crisp border stroke
	if dOuter > -0.032 {
		r = lerp(r, 0.43, 0.55)
		g = lerp(g, 0.30, 0.55)
		b = lerp(b, 0.98, 0.55)
	}

	// Wide 3:1 LED arena screen strip in the middle
	dScreen := sdRoundedBox(u-0.5, v-0.5, 0.39, 0.155, 0.055)
	if dScreen <= 0 {
		ts := clamp01((u - 0.11) / 0.78)
		if ts < 0.55 {
			k := ts / 0.55
			r = lerp(0.427, 0.145, k)
			g = lerp(0.290, 0.388, k)
			b = lerp(1.000, 0.922, k)
		} else {
			k := (ts - 0.55) / 0.45
			r = lerp(0.145, 0.133, k)
			g = lerp(0.388, 0.827, k)
			b = lerp(0.922, 0.933, k)
		}
	}

	// White centered play triangle inside the LED screen
	if pointInTriangle(u, v, 0.445, 0.415, 0.445, 0.585, 0.60, 0.50) {
		r, g, b = 1.0, 1.0, 1.0
	}

	return clamp01(r), clamp01(g), clamp01(b), a
}

func sdRoundedBox(px, py, bx, by, rad float64) float64 {
	qx := math.Abs(px) - bx + rad
	qy := math.Abs(py) - by + rad
	return math.Hypot(math.Max(qx, 0), math.Max(qy, 0)) + math.Min(math.Max(qx, qy), 0) - rad
}

func pointInTriangle(px, py, ax, ay, bx, by, cx, cy float64) bool {
	d1 := (px-bx)*(ay-by) - (ax-bx)*(py-by)
	d2 := (px-cx)*(by-cy) - (bx-cx)*(py-cy)
	d3 := (px-ax)*(cy-ay) - (cx-ax)*(py-ay)
	hasNeg := (d1 < 0) || (d2 < 0) || (d3 < 0)
	hasPos := (d1 > 0) || (d2 > 0) || (d3 > 0)
	return !(hasNeg && hasPos)
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }
func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
func clampByte(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(math.Round(v))
}

func buildICO(sizes []int, frames [][]byte) []byte {
	var buf bytes.Buffer
	_ = binary.Write(&buf, binary.LittleEndian, uint16(0))            // reserved
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))            // type: icon
	_ = binary.Write(&buf, binary.LittleEndian, uint16(len(frames)))  // count

	offset := uint32(6 + len(frames)*16)
	for i, sz := range sizes {
		dim := uint8(sz)
		if sz >= 256 {
			dim = 0
		}
		buf.WriteByte(dim)                                              // width
		buf.WriteByte(dim)                                              // height
		buf.WriteByte(0)                                                // color count
		buf.WriteByte(0)                                                // reserved
		_ = binary.Write(&buf, binary.LittleEndian, uint16(1))          // planes
		_ = binary.Write(&buf, binary.LittleEndian, uint16(32))         // bit count
		_ = binary.Write(&buf, binary.LittleEndian, uint32(len(frames[i])))
		_ = binary.Write(&buf, binary.LittleEndian, offset)
		offset += uint32(len(frames[i]))
	}
	for _, fr := range frames {
		buf.Write(fr)
	}
	return buf.Bytes()
}

// buildWindowsIconSYSO builds a minimal valid COFF amd64 .rsrc object containing RT_ICON + RT_GROUP_ICON (id=1).
func buildWindowsIconSYSO(sizes []int, frames [][]byte) []byte {
	// Build RT_GROUP_ICON payload (GRPICONDIR + GRPICONDIRENTRY[])
	var grp bytes.Buffer
	_ = binary.Write(&grp, binary.LittleEndian, uint16(0))
	_ = binary.Write(&grp, binary.LittleEndian, uint16(1))
	_ = binary.Write(&grp, binary.LittleEndian, uint16(len(frames)))
	for i, sz := range sizes {
		dim := uint8(sz)
		if sz >= 256 {
			dim = 0
		}
		grp.WriteByte(dim)
		grp.WriteByte(dim)
		grp.WriteByte(0)
		grp.WriteByte(0)
		_ = binary.Write(&grp, binary.LittleEndian, uint16(1))
		_ = binary.Write(&grp, binary.LittleEndian, uint16(32))
		_ = binary.Write(&grp, binary.LittleEndian, uint32(len(frames[i])))
		_ = binary.Write(&grp, binary.LittleEndian, uint16(i+1)) // RT_ICON id
	}
	groupBytes := grp.Bytes()

	// Layout inside .rsrc section:
	// 1) Root dir: 16 + 2*8 = 32 bytes (RT_ICON=3, RT_GROUP_ICON=14)
	// 2) Type=3 (RT_ICON) name dir: 16 + N*8
	// 3) Type=14 (RT_GROUP_ICON) name dir: 16 + 1*8 = 24
	// 4) N lang dirs for RT_ICON: each 16 + 8 = 24
	// 5) 1 lang dir for RT_GROUP_ICON: 24
	// 6) (N+1) IMAGE_RESOURCE_DATA_ENTRY: each 16 bytes
	// 7) Data blobs (each padded to 4 bytes)
	n := len(frames)
	offRoot := uint32(0)
	offIconDir := offRoot + 32
	offGroupDir := offIconDir + uint32(16+n*8)
	offIconLangs := offGroupDir + 24
	offGroupLang := offIconLangs + uint32(n*24)
	offDataEntries := offGroupLang + 24
	offBlobs := offDataEntries + uint32((n+1)*16)

	var rsrc bytes.Buffer
	writeDirHeader := func(numID uint16) {
		_ = binary.Write(&rsrc, binary.LittleEndian, uint32(0)) // Characteristics
		_ = binary.Write(&rsrc, binary.LittleEndian, uint32(0)) // TimeDateStamp
		_ = binary.Write(&rsrc, binary.LittleEndian, uint16(0)) // MajorVersion
		_ = binary.Write(&rsrc, binary.LittleEndian, uint16(0)) // MinorVersion
		_ = binary.Write(&rsrc, binary.LittleEndian, uint16(0)) // NumberOfNamedEntries
		_ = binary.Write(&rsrc, binary.LittleEndian, numID)     // NumberOfIdEntries
	}
	writeEntry := func(id, offset uint32, isDir bool) {
		_ = binary.Write(&rsrc, binary.LittleEndian, id)
		if isDir {
			offset |= 0x80000000
		}
		_ = binary.Write(&rsrc, binary.LittleEndian, offset)
	}

	// Root dir
	writeDirHeader(2)
	writeEntry(3, offIconDir, true)   // RT_ICON
	writeEntry(14, offGroupDir, true) // RT_GROUP_ICON

	// RT_ICON name dir
	writeDirHeader(uint16(n))
	for i := 0; i < n; i++ {
		writeEntry(uint32(i+1), offIconLangs+uint32(i*24), true)
	}

	// RT_GROUP_ICON name dir
	writeDirHeader(1)
	writeEntry(1, offGroupLang, true)

	// Lang dirs for RT_ICON (lang 0x0409)
	for i := 0; i < n; i++ {
		writeDirHeader(1)
		writeEntry(0x0409, offDataEntries+uint32(i*16), false)
	}
	// Lang dir for RT_GROUP_ICON
	writeDirHeader(1)
	writeEntry(0x0409, offDataEntries+uint32(n*16), false)

	// Compute blob offsets and emit IMAGE_RESOURCE_DATA_ENTRYs + collect relocation offsets
	allBlobs := make([][]byte, 0, n+1)
	allBlobs = append(allBlobs, frames...)
	allBlobs = append(allBlobs, groupBytes)

	relocOffsets := make([]uint32, 0, len(allBlobs))
	curBlobOff := offBlobs
	for i, blob := range allBlobs {
		relocOffsets = append(relocOffsets, offDataEntries+uint32(i*16))
		_ = binary.Write(&rsrc, binary.LittleEndian, curBlobOff)       // OffsetToData (relocated via ADDR32NB)
		_ = binary.Write(&rsrc, binary.LittleEndian, uint32(len(blob))) // Size
		_ = binary.Write(&rsrc, binary.LittleEndian, uint32(0))        // CodePage
		_ = binary.Write(&rsrc, binary.LittleEndian, uint32(0))        // Reserved
		curBlobOff += align4(uint32(len(blob)))
	}

	// Emit padded blobs
	for _, blob := range allBlobs {
		rsrc.Write(blob)
		for rsrc.Len()%4 != 0 {
			rsrc.WriteByte(0)
		}
	}

	rsrcBytes := rsrc.Bytes()
	const headerSize = 20 + 40
	ptrRelocs := uint32(headerSize + len(rsrcBytes))
	ptrSymbols := ptrRelocs + uint32(len(relocOffsets)*10)

	var coff bytes.Buffer
	// COFF File Header (20 bytes)
	_ = binary.Write(&coff, binary.LittleEndian, uint16(0x8664)) // IMAGE_FILE_MACHINE_AMD64
	_ = binary.Write(&coff, binary.LittleEndian, uint16(1))      // NumberOfSections
	_ = binary.Write(&coff, binary.LittleEndian, uint32(0))      // TimeDateStamp
	_ = binary.Write(&coff, binary.LittleEndian, ptrSymbols)     // PointerToSymbolTable
	_ = binary.Write(&coff, binary.LittleEndian, uint32(1))      // NumberOfSymbols
	_ = binary.Write(&coff, binary.LittleEndian, uint16(0))      // SizeOfOptionalHeader
	_ = binary.Write(&coff, binary.LittleEndian, uint16(0))      // Characteristics

	// Section Header ".rsrc" (40 bytes)
	coff.Write([]byte{'.', 'r', 's', 'r', 'c', 0, 0, 0})
	_ = binary.Write(&coff, binary.LittleEndian, uint32(len(rsrcBytes))) // VirtualSize
	_ = binary.Write(&coff, binary.LittleEndian, uint32(0))              // VirtualAddress
	_ = binary.Write(&coff, binary.LittleEndian, uint32(len(rsrcBytes))) // SizeOfRawData
	_ = binary.Write(&coff, binary.LittleEndian, uint32(headerSize))     // PointerToRawData
	_ = binary.Write(&coff, binary.LittleEndian, ptrRelocs)              // PointerToRelocations
	_ = binary.Write(&coff, binary.LittleEndian, uint32(0))              // PointerToLinenumbers
	_ = binary.Write(&coff, binary.LittleEndian, uint16(len(relocOffsets)))
	_ = binary.Write(&coff, binary.LittleEndian, uint16(0))          // NumberOfLinenumbers
	_ = binary.Write(&coff, binary.LittleEndian, uint32(0x40000040)) // INITIALIZED_DATA | MEM_READ

	// Section Raw Data
	coff.Write(rsrcBytes)

	// Relocations (10 bytes each): IMAGE_REL_AMD64_ADDR32NB = 3, SymbolTableIndex = 0
	for _, rvaOff := range relocOffsets {
		_ = binary.Write(&coff, binary.LittleEndian, rvaOff)
		_ = binary.Write(&coff, binary.LittleEndian, uint32(0)) // SymbolTableIndex (.rsrc)
		_ = binary.Write(&coff, binary.LittleEndian, uint16(3)) // IMAGE_REL_AMD64_ADDR32NB
	}

	// Symbol Table (1 symbol = 18 bytes): ".rsrc"
	coff.Write([]byte{'.', 'r', 's', 'r', 'c', 0, 0, 0})
	_ = binary.Write(&coff, binary.LittleEndian, uint32(0)) // Value
	_ = binary.Write(&coff, binary.LittleEndian, int16(1))  // SectionNumber (1-based)
	_ = binary.Write(&coff, binary.LittleEndian, uint16(0)) // Type
	coff.WriteByte(3)                                       // StorageClass: IMAGE_SYM_CLASS_STATIC
	coff.WriteByte(0)                                       // NumberOfAuxSymbols

	// String Table (4-byte size = 4, empty)
	_ = binary.Write(&coff, binary.LittleEndian, uint32(4))

	return coff.Bytes()
}

func align4(v uint32) uint32 {
	if rem := v % 4; rem != 0 {
		return v + (4 - rem)
	}
	return v
}
