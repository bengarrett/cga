package cga_test

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bengarrett/cga"
	"github.com/bengarrett/cga/testutil"
	"golang.org/x/image/bmp"
)

// native downsamples a nearest-neighbor scaled paletted image back to CGA's native 320x200.
func native(t *testing.T, img image.Image) *image.Paletted {
	t.Helper()

	src, ok := img.(*image.Paletted)
	if !ok {
		t.Fatalf("expected *image.Paletted, got %T", img)
	}
	dst := image.NewPaletted(image.Rect(0, 0, cga.Width, cga.Height), src.Palette)
	for y := range cga.Height {
		for x := range cga.Width {
			dst.SetColorIndex(x, y, src.ColorIndexAt(x*cga.Scale, y*cga.Scale))
		}
	}
	return dst
}

func TestDecode(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		input   string
		want    string
		palette color.Palette
		scale   int
	}{
		{"COM", "COM", "COM.bmp", nil, 0},
		{"VRAM", "VRAM", "VRAM.bmp", nil, 0},
		{"SPI", "SPI", "SPI.bmp", nil, 0},
		{"VRAM.2x.cyan", "VRAM", "VRAM.2x.cyan", cga.PaletteCyan, 2},
		{"VRAM.2x.cyan.png", "VRAM", "VRAM.2x.cyan.png", cga.PaletteCyan, 2},
		{"VRAM.green", "VRAM", "VRAM.green", cga.PaletteGreen, 1},
		{"VRAM.red", "VRAM", "VRAM.red", cga.PaletteRed, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			f, err := os.Open(testutil.TestData(t, tc.input))
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()

			var img image.Image
			if tc.scale == 0 {
				img, err = cga.Decode(f)
				if err != nil {
					t.Fatal(err)
				}
				if b := img.Bounds(); b.Dx() != cga.Width*cga.Scale || b.Dy() != cga.Height*cga.Scale {
					t.Fatalf("unexpected size %v", b)
				}
				img = native(t, img)
			} else {
				cfg := cga.CGA{Palette: tc.palette, Scale: tc.scale}
				img, err = cfg.Decode(f)
				if err != nil {
					t.Fatal(err)
				}
				if b := img.Bounds(); b.Dx() != cga.Width*tc.scale || b.Dy() != cga.Height*tc.scale {
					t.Fatalf("unexpected size %v", b)
				}
			}

			got := filepath.Join(t.TempDir(), tc.want)

			wf, err := os.OpenFile(filepath.Clean(got), os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0o600)
			if err != nil {
				t.Fatalf("open file: %v", err)
			}
			if strings.EqualFold(filepath.Ext(tc.want), ".png") {
				if err := png.Encode(wf, img); err != nil {
					_ = wf.Close()
					t.Fatalf("encode png: %v", err)
				}
			} else if err := bmp.Encode(wf, img); err != nil {
				_ = wf.Close()
				t.Fatalf("encode bmp: %v", err)
			}
			if err := wf.Close(); err != nil {
				t.Fatalf("close file: %v", err)
			}

			if !testutil.Dupe(t, got, testutil.TestData(t, tc.want)) {
				t.Errorf("%s output differs from %s", tc.name, tc.want)
			}
		})
	}
}
