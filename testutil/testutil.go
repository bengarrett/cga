package testutil

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

// TestData returns the directory path to the named file in the testdata directory.
func TestData(tb testing.TB, name string) string {
	tb.Helper()

	dir := filepath.Join("testutil", "testdata")
	if name == "" {
		return dir
	}
	return filepath.Join(dir, name)
}

// Dupe returns true when the content of path1 matches path2.
func Dupe(tb testing.TB, path1, path2 string) bool {
	tb.Helper()

	b1, err := os.ReadFile(path1)
	if err != nil {
		tb.Fatal(err)
	}
	b2, err := os.ReadFile(path2)
	if err != nil {
		tb.Fatal(err)
	}
	return bytes.Equal(b1, b2)
}

// BSave wraps raw CGA VRAM bytes in a 7-byte BASIC BSAVE header targeting 0xB800.
func BSave(tb testing.TB, vram []byte, payloadLen uint16) []byte {
	tb.Helper()

	if int(payloadLen) > len(vram) {
		tb.Fatalf("invalid BSAVE payload length %d for %d-byte VRAM", payloadLen, len(vram))
	}
	const hdrLen = 7
	const segment = 0xB800
	out := make([]byte, hdrLen+int(payloadLen))
	out[0] = 0xFD
	binary.LittleEndian.PutUint16(out[1:3], segment)
	binary.LittleEndian.PutUint16(out[3:5], 0)
	binary.LittleEndian.PutUint16(out[5:7], payloadLen)
	copy(out[hdrLen:], vram[:payloadLen])
	return out
}

// Linear converts raw interleaved 320x200 CGA VRAM into a 6-byte header
// followed by 16,000 bytes of bottom-up, non-interleaved pixel data.
func Linear(tb testing.TB, vram []byte) []byte {
	tb.Helper()

	const (
		width    = 320
		height   = 200
		bpp      = 2
		rows     = 80
		bankSize = 8192
		banks    = 2
		hdrLen   = 6
	)
	if len(vram) < bankSize+(height/banks)*rows {
		tb.Fatalf("VRAM too short: %d bytes", len(vram))
	}
	out := make([]byte, hdrLen+height*rows)
	binary.LittleEndian.PutUint16(out[0:2], bpp)
	binary.LittleEndian.PutUint16(out[2:4], width)
	binary.LittleEndian.PutUint16(out[4:6], height)
	for y := range height {
		srcOff := (y / banks) * rows
		if y%banks == 1 {
			srcOff += bankSize
		}
		dstRow := height - 1 - y
		copy(out[hdrLen+dstRow*rows:hdrLen+(dstRow+1)*rows], vram[srcOff:srcOff+rows])
	}
	return out
}

// Get wraps raw interleaved 320x200 CGA VRAM in a BASIC BSAVE GET array header
// followed by 16,000 bytes of top-down, non-interleaved pixel data.
func Get(tb testing.TB, vram []byte) []byte {
	tb.Helper()

	const (
		widthBits = 640
		height    = 200
		rows      = 80
		bankSize  = 8192
		banks     = 2
		bsaveLen  = 7
		getHdrLen = 4
		dataLen   = height * rows
	)
	if len(vram) < bankSize+(height/banks)*rows {
		tb.Fatalf("VRAM too short: %d bytes", len(vram))
	}
	out := make([]byte, bsaveLen+getHdrLen+dataLen)
	out[0] = 0xFD
	binary.LittleEndian.PutUint16(out[5:7], getHdrLen+dataLen)
	binary.LittleEndian.PutUint16(out[bsaveLen:bsaveLen+2], widthBits)
	binary.LittleEndian.PutUint16(out[bsaveLen+2:bsaveLen+getHdrLen], height)
	for y := range height {
		srcOff := (y / banks) * rows
		if y%banks == 1 {
			srcOff += bankSize
		}
		dstOff := bsaveLen + getHdrLen + y*rows
		copy(out[dstOff:dstOff+rows], vram[srcOff:srcOff+rows])
	}
	return out
}
