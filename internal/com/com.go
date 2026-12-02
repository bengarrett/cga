package com

import (
	"bytes"
	"encoding/binary"
)

const (
	cgaSize    = 16384
	bankSize   = 8192
	bankActive = 8000
	comOrg     = 0x0100
	jmpNear    = 0xE9
	jmpShrt    = 0xEB
)

const (
	scanMax     = 4096
	windowBack  = 12
	windowAhead = 10
	minMovSi    = 3
	opMovSi     = 0xBE
	opMovAx     = 0xB8
	opMovReg    = 0x8B
	modRmSiAx   = 0xF0
	headerScan  = 24
)

// Decode extracts a 16 KB CGA frame from a self-displaying DOS .COM viewer.
func Decode(data []byte) ([]byte, bool) {
	if len(data) < cgaSize {
		return nil, false
	}

	if off, ok := b800Offset(data); ok {
		return copyPadded(data[off:]), true
	}
	if off, ok := viewerOffset(data); ok {
		return copyPadded(data[off:]), true
	}
	// Fallback for .COM viewers that start with a jump and store the 16 KB
	// CGA frame at the end of the file. Note: this will also match non-viewer
	// DOS .COM executables >= 16 KB, producing garbled output.
	if data[0] == jmpNear || data[0] == jmpShrt {
		return copyPadded(data[len(data)-cgaSize:]), true
	}
	return nil, false
}

// copyPadded copies data into a 16 KB CGA buffer, zero-padding if shorter.
func copyPadded(data []byte) []byte {
	out := make([]byte, cgaSize)
	copy(out, data)
	return out
}

// b800Offset scans the first 4 KB for a write to CGA segment 0xB800 and
// returns the nearby source offset loaded into SI.
func b800Offset(data []byte) (int, bool) {
	const minBytes = 8
	n := min(len(data), scanMax)
	if n < minBytes {
		return 0, false
	}
	for i := 0; i+4 < n; i++ {
		if !pointsToCGA(data, i) {
			continue
		}
		lo := max(0, i-windowBack)
		hi := min(n-minMovSi, i+windowAhead)
		for j := lo; j <= hi; j++ {
			if si, ok := readSourceAddr(data, n, j); ok && si >= comOrg && si-comOrg+bankSize+bankActive <= len(data) {
				return si - comOrg, true
			}
		}
	}
	return 0, false
}

// readSourceAddr reads a 16-bit address loaded into SI directly or via AX.
func readSourceAddr(data []byte, n, j int) (int, bool) {
	isDirect := data[j] == opMovSi
	isViaAX := j+4 < n && data[j] == opMovAx && data[j+3] == opMovReg && data[j+4] == modRmSiAx
	if !isDirect && !isViaAX {
		return 0, false
	}
	return int(binary.LittleEndian.Uint16(data[j+1 : j+3])), true
}

// pointsToCGA reports whether data[i:] is "mov ax, 0xB800; mov es, ax".
func pointsToCGA(data []byte, i int) bool {
	return data[i] == 0xB8 && data[i+1] == 0x00 && data[i+2] == 0xB8 &&
		data[i+3] == 0x8E && data[i+4] == 0xC0
}

// viewerOffset matches minimal .COM viewers that switch to CGA mode 4,
// reference 0xB800, and load the image offset into SI within the first 24 bytes.
func viewerOffset(data []byte) (int, bool) {
	const sanity = 16

	if len(data) < sanity {
		return 0, false
	}

	hdr := data[:min(len(data), headerScan)]
	rest, ok := trimMode4(hdr)
	if !ok || !bytes.Contains(rest, []byte{0xB8, 0x00, 0xB8}) {
		return 0, false
	}

	for i := 0; i+2 < len(rest); i++ {
		if rest[i] != opMovSi {
			continue
		}
		si := int(binary.LittleEndian.Uint16(rest[i+1 : i+3]))
		if si >= comOrg && si-comOrg+bankSize+bankActive <= len(data) {
			return si - comOrg, true
		}
	}
	return 0, false
}

//nolint:gochecknoglobals
var (
	movAxMode4 = []byte{0xB8, 0x04, 0x00, 0xCD, 0x10}
	movAlMode4 = []byte{0xB0, 0x04, 0xCD, 0x10}
)

// trimMode4 strips a leading BIOS mode-4 switch (int 10h) from hdr.
func trimMode4(hdr []byte) ([]byte, bool) {
	if bytes.HasPrefix(hdr, movAxMode4) {
		return hdr[len(movAxMode4):], true
	}
	if bytes.HasPrefix(hdr, movAlMode4) {
		return hdr[len(movAlMode4):], true
	}
	return nil, false
}
