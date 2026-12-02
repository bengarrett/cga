package com_test

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/bengarrett/cga/internal/com"
)

const (
	cgaSize = 16384
	comOrg  = 0x0100
)

func makePayload(marker byte) []byte {
	buf := make([]byte, cgaSize)
	buf[0] = marker
	buf[len(buf)-1] = marker ^ 0xFF
	return buf
}

func appendLE16(b []byte, v uint16) []byte {
	var tmp [2]byte
	binary.LittleEndian.PutUint16(tmp[:], v)
	return append(b, tmp[:]...)
}

func TestDecode(t *testing.T) {
	t.Parallel()

	t.Run("b800_mov_si", func(t *testing.T) {
		t.Parallel()
		const off = 32
		stub := make([]byte, off)
		// mov ax, 0xB800; mov es, ax; mov si, comOrg+off
		code := []byte{0xB8, 0x00, 0xB8, 0x8E, 0xC0, 0xBE}
		code = appendLE16(code, comOrg+off)
		copy(stub, code)

		want := makePayload(0x11)
		got, ok := com.Decode(append(stub, want...))
		if !ok || !bytes.Equal(got, want) {
			t.Fatalf("Decode() ok=%v, payload match=%v", ok, bytes.Equal(got, want))
		}
	})

	t.Run("b800_mov_ax_si", func(t *testing.T) {
		t.Parallel()
		const off = 32
		stub := make([]byte, off)
		// mov ax, 0xB800; mov es, ax; mov ax, comOrg+off; mov si, ax
		code := []byte{0xB8, 0x00, 0xB8, 0x8E, 0xC0, 0xB8}
		code = appendLE16(code, comOrg+off)
		code = append(code, 0x8B, 0xF0)
		copy(stub, code)

		want := makePayload(0x22)
		got, ok := com.Decode(append(stub, want...))
		if !ok || !bytes.Equal(got, want) {
			t.Fatalf("Decode() ok=%v, payload match=%v", ok, bytes.Equal(got, want))
		}
	})

	t.Run("viewer_mov_ax_mode4", func(t *testing.T) {
		t.Parallel()
		const off = 24
		stub := make([]byte, off)
		// mov ax, 4; int 10h; mov ax, 0xB800; push ax; pop es; mov si, comOrg+off
		code := []byte{0xB8, 0x04, 0x00, 0xCD, 0x10, 0xB8, 0x00, 0xB8, 0x50, 0x07, 0xBE}
		code = appendLE16(code, comOrg+off)
		copy(stub, code)

		want := makePayload(0x33)
		got, ok := com.Decode(append(stub, want...))
		if !ok || !bytes.Equal(got, want) {
			t.Fatalf("Decode() ok=%v, payload match=%v", ok, bytes.Equal(got, want))
		}
	})

	t.Run("viewer_mov_al_mode4_skips_oob_be", func(t *testing.T) {
		t.Parallel()
		const off = 24
		stub := make([]byte, off)
		// mov al, 4; int 10h; mov ax, 0xB800; push ax; pop es;
		// stray 0xBE with out-of-bounds 0x9000; then real mov si, comOrg+off
		code := []byte{0xB0, 0x04, 0xCD, 0x10, 0xB8, 0x00, 0xB8, 0x50, 0x07, 0xBE, 0x00, 0x90, 0xBE}
		code = appendLE16(code, comOrg+off)
		copy(stub, code)

		want := makePayload(0x44)
		got, ok := com.Decode(append(stub, want...))
		if !ok || !bytes.Equal(got, want) {
			t.Fatalf("Decode() ok=%v, payload match=%v", ok, bytes.Equal(got, want))
		}
	})

	t.Run("jmp_fallback", func(t *testing.T) {
		t.Parallel()
		for _, op := range []byte{0xE9, 0xEB} {
			stub := make([]byte, 64)
			stub[0] = op
			want := makePayload(op)
			got, ok := com.Decode(append(stub, want...))
			if !ok || !bytes.Equal(got, want) {
				t.Fatalf("op=0x%X Decode() ok=%v, payload match=%v", op, ok, bytes.Equal(got, want))
			}
		}
	})

	t.Run("invalid", func(t *testing.T) {
		t.Parallel()
		if _, ok := com.Decode(make([]byte, cgaSize-1)); ok {
			t.Fatal("expected false for short input")
		}
		if _, ok := com.Decode(make([]byte, cgaSize+64)); ok {
			t.Fatal("expected false for unrecognized input")
		}
	})
}
