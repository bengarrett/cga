package cga_test

import (
	"fmt"
	"image/png"
	"io"
	"os"

	"github.com/bengarrett/cga"
)

func ExampleDecode() {
	f, err := os.Open("testutil/testdata/VRAM")
	if err != nil {
		fmt.Println("open error:", err)
		return
	}
	defer f.Close()

	img, err := cga.Decode(f)
	if err != nil {
		fmt.Println("decode error:", err)
		return
	}

	fmt.Println(img.Bounds())
	// Output:
	// (0,0)-(1280,800)
}

func ExampleCGA_Decode() {
	f, err := os.Open("testutil/testdata/VRAM")
	if err != nil {
		fmt.Println("open error:", err)
		return
	}
	defer f.Close()

	cfg := cga.CGA{
		Palette: cga.PaletteGreen,
		Scale:   2,
	}
	img, err := cfg.Decode(f)
	if err != nil {
		fmt.Println("decode error:", err)
		return
	}

	if err := png.Encode(io.Discard, img); err != nil {
		fmt.Println("encode error:", err)
		return
	}

	fmt.Println(img.Bounds())
	// Output:
	// (0,0)-(640,400)
}
