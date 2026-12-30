package cga_test

import (
	"bytes"
	"errors"
	"image"
	"testing"

	"github.com/bengarrett/cga"
)

func TestDecodeEGA(t *testing.T) {
	t.Parallel()

	const (
		planeSize = 8000
		egaSize   = planeSize * 4
	)
	raw := make([]byte, egaSize)
	// Row 0, byte 0: MSB pixel (x=0) = index 1 (blue), x=1 = index 2 (green),
	// x=2 = index 4 (red), x=3 = index 8 (dark gray), x=4 = index 15 (white).
	raw[0] = 0b10001000
	raw[planeSize] = 0b01001000
	raw[2*planeSize] = 0b00101000
	raw[3*planeSize] = 0b00011000

	img, err := cga.CGA{Palette: cga.PaletteEGA, Scale: 1}.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	pal, ok := img.(*image.Paletted)
	if !ok {
		t.Fatalf("expected *image.Paletted, got %T", img)
	}
	if b := pal.Bounds(); b.Dx() != cga.Width || b.Dy() != cga.Height {
		t.Fatalf("unexpected 1x size %v", b)
	}
	want := []uint8{1, 2, 4, 8, 15, 0}
	for x, idx := range want {
		if got := pal.ColorIndexAt(x, 0); got != idx {
			t.Errorf("pixel (%d,0) = %d, want %d", x, got, idx)
		}
	}

	auto, err := cga.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if b := auto.Bounds(); b.Dx() != cga.Width*cga.Scale || b.Dy() != cga.Height*cga.Scale {
		t.Fatalf("unexpected auto-detected size %v", b)
	}

	// Verify 0xEB-prefixed 32,000-byte EGA dumps (like FINP.EGA) aren't hijacked by com.Decode.
	eb := make([]byte, egaSize)
	eb[0] = 0xEB
	ebImg, err := cga.CGA{Palette: cga.PaletteEGA, Scale: 1}.Decode(bytes.NewReader(eb))
	if err != nil {
		t.Fatal(err)
	}
	ebPal, ok := ebImg.(*image.Paletted)
	if !ok || len(ebPal.Palette) != 16 {
		t.Fatalf("0xEB EGA dump was not decoded as 16-color EGA: %T, palette len=%d", ebImg, len(ebPal.Palette))
	}

	for _, sz := range []int{egaSize - 1, egaSize + 1} {
		_, err := cga.Decode(bytes.NewReader(make([]byte, sz)))
		if !errors.Is(err, cga.ErrUnsupported) {
			t.Errorf("Decode(len=%d) err = %v, want ErrUnsupported", sz, err)
		}
	}
}
