package cga_test

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"github.com/bengarrett/cga"
	"github.com/bengarrett/cga/testutil"
)

// native samples the nearest-neighbor scaled image back down to CGA's native 320x200.
type native struct{ image.Image }

func (n native) Bounds() image.Rectangle { return image.Rect(0, 0, cga.Width, cga.Height) }

func (n native) At(x, y int) color.Color {
	return n.Image.At(x*cga.Scale, y*cga.Scale)
}

func TestDecode(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		ppm  uint32 // pixels per metre stored in the reference BMP header
	}{
		{"METRO.COM", 2835},
		{"OPEN", 0},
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
			if err := os.WriteFile(got, testutil.BMP24(t, native{img}, tc.ppm), 0o600); err != nil {
				t.Fatal(err)
			}
			if !testutil.Dupe(t, got, testutil.TestData(t, tc.name+".bmp")) {
				t.Errorf("%s output differs from %s.bmp", tc.name, tc.name)
			}
		})
	}
}
