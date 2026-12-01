package cga_test

import (
	"image"
	"os"
	"path/filepath"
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
		name string
	}{
		{"COM"},
		{"VRAM"},
		{"SPI"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			f, err := os.Open(testutil.TestData(t, tc.name))
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()

			img, err := cga.Decode(f)
			if err != nil {
				t.Fatal(err)
			}
			if b := img.Bounds(); b.Dx() != cga.Width*cga.Scale || b.Dy() != cga.Height*cga.Scale {
				t.Fatalf("unexpected size %v", b)
			}

			got := filepath.Join(t.TempDir(), tc.name+".bmp")

			wf, err := os.OpenFile(filepath.Clean(got), os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0o600)
			if err != nil {
				t.Fatalf("open file: %v", err)
			}
			if err := bmp.Encode(wf, native(t, img)); err != nil {
				_ = wf.Close()
				t.Fatalf("encode bmp: %v", err)
			}
			if err := wf.Close(); err != nil {
				t.Fatalf("close file: %v", err)
			}

			if !testutil.Dupe(t, got, testutil.TestData(t, tc.name+".bmp")) {
				t.Errorf("%s output differs from %s.bmp", tc.name, tc.name)
			}
		})
	}
}
