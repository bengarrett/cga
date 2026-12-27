package cga_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"io"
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

func readInput(t *testing.T, name string, wrap func(testing.TB, []byte) []byte) io.Reader {
	t.Helper()

	raw, err := os.ReadFile(testutil.TestData(t, name))
	if err != nil {
		t.Fatal(err)
	}
	if wrap != nil {
		raw = wrap(t, raw)
	}
	return bytes.NewReader(raw)
}

func writeImage(t *testing.T, path string, img image.Image) {
	t.Helper()

	wf, err := os.OpenFile(filepath.Clean(path), os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		t.Fatalf("open file: %v", err)
	}
	encode := bmp.Encode
	if strings.EqualFold(filepath.Ext(path), ".png") {
		encode = png.Encode
	}
	if err := encode(wf, img); err != nil {
		_ = wf.Close()
		t.Fatalf("encode %s: %v", filepath.Ext(path), err)
	}
	if err := wf.Close(); err != nil {
		t.Fatalf("close file: %v", err)
	}
}

func TestDecode(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		input   string
		want    string
		palette color.Palette
		scale   int
		wrap    func(testing.TB, []byte) []byte
	}{
		{"COM", "COM", "COM.bmp", nil, 0, nil},
		{"VRAM", "VRAM", "VRAM.bmp", nil, 0, nil},
		{"SPI", "SPI", "SPI.bmp", nil, 0, nil},
		{"BSAVE.16384", "VRAM", "VRAM.bmp", nil, 0, func(tb testing.TB, b []byte) []byte { tb.Helper(); return testutil.BSave(tb, b, 16384) }},
		{"BSAVE.16192", "VRAM", "VRAM.bmp", nil, 0, func(tb testing.TB, b []byte) []byte { tb.Helper(); return testutil.BSave(tb, b, 16192) }},
		{"Get", "VRAM", "VRAM.bmp", nil, 0, testutil.Get},
		{"Linear", "VRAM", "VRAM.bmp", nil, 0, testutil.Linear},
		{"VRAM.2x.cyan", "VRAM", "VRAM.2x.cyan", cga.PaletteCyan, 2, nil},
		{"VRAM.2x.cyan.png", "VRAM", "VRAM.2x.cyan.png", cga.PaletteCyan, 2, nil},
		{"VRAM.green", "VRAM", "VRAM.green", cga.PaletteGreen, 1, nil},
		{"VRAM.red", "VRAM", "VRAM.red", cga.PaletteRed, 1, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := readInput(t, tc.input, tc.wrap)
			var (
				img image.Image
				err error
			)
			wantScale := tc.scale
			if tc.scale == 0 {
				wantScale = cga.Scale
				img, err = cga.Decode(r)
			} else {
				img, err = cga.CGA{Palette: tc.palette, Scale: tc.scale}.Decode(r)
			}
			if err != nil {
				t.Fatal(err)
			}
			if b := img.Bounds(); b.Dx() != cga.Width*wantScale || b.Dy() != cga.Height*wantScale {
				t.Fatalf("unexpected size %v", b)
			}
			if tc.scale == 0 {
				img = native(t, img)
			}

			got := filepath.Join(t.TempDir(), tc.want)
			writeImage(t, got, img)

			if !testutil.Dupe(t, got, testutil.TestData(t, tc.want)) {
				t.Errorf("%s output differs from %s", tc.name, tc.want)
			}
		})
	}
}
