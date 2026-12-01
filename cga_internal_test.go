package cga

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bengarrett/cga/testutil"
)

func TestDecoder(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		ppm  uint32 // pixels per metre stored in the reference BMP header
	}{
		{"METRO.COM", 2835},
		{"OPEN", 0},
	} {
		name := tc.name
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			src, err := os.ReadFile(testutil.TestData(t, name))
			if err != nil {
				t.Fatal(err)
			}
			d := decoder{data: src, scale: 1}
			out := d.decode()
			if len(out) < 1 {
				t.Fatal(ErrUnsupported)
			}
			got := filepath.Join(t.TempDir(), name+".bmp")
			if err := os.WriteFile(got, testutil.BMP24(t, d.paletted(out), tc.ppm), 0o600); err != nil {
				t.Fatal(err)
			}
			if !testutil.Dupe(t, got, testutil.TestData(t, name+".bmp")) {
				t.Errorf("%s output differs from %s.bmp", name, name)
			}
		})
	}
}
