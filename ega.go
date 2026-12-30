package cga

import (
	"image"
	"image/color"
)

const (
	egaRowBytes  = 40
	egaPlaneSize = egaRowBytes * Height     // 8000 bytes
	egaPlanes    = 4                        // B, G, R, I
	egaSize      = egaPlaneSize * egaPlanes // 32000 bytes
)

// Additional IBM EGA RGBI colors not already defined for 4-color CGA palettes.
//
//nolint:mnd,gochecknoglobals
var (
	cgaBlue      = color.NRGBA{R: 0, G: 0, B: 170, A: 255}   // #0000AA
	cgaDarkGray  = color.NRGBA{R: 85, G: 85, B: 85, A: 255}  // #555555
	cgaLightBlue = color.NRGBA{R: 85, G: 85, B: 255, A: 255} // #5555FF
)

// PaletteEGA is the standard 16-color IBM EGA RGBI hardware palette.
//
//nolint:gochecknoglobals
var PaletteEGA = color.Palette{
	cgaBlack, cgaBlue, cgaGreen, cgaCyan,
	cgaRed, cgaMagenta, cgaBrown, cgaLightGray,
	cgaDarkGray, cgaLightBlue, cgaLightGreen, cgaLightCyan,
	cgaLightRed, cgaLightMagenta, cgaYellow, cgaWhite,
}

func (d *decoder) palettedEGA(data []byte) *image.Paletted {
	if len(data) != egaSize {
		return nil
	}
	if d.scale < 1 || d.scale > Scale {
		d.scale = Scale
	}
	const (
		bitsPerByte = 8
		bit2        = 2
		bit3        = 3
	)
	x1 := Width * d.scale
	y1 := Height * d.scale
	img := image.NewPaletted(image.Rect(0, 0, x1, y1), PaletteEGA)
	for y := range Height {
		dstRow := y * d.scale * img.Stride
		firstLine := img.Pix[dstRow : dstRow+x1]
		for bx := range egaRowBytes {
			idx := y*egaRowBytes + bx
			p0 := data[idx]
			p1 := data[egaPlaneSize+idx]
			p2 := data[bit2*egaPlaneSize+idx]
			p3 := data[bit3*egaPlaneSize+idx]
			baseX := bx * bitsPerByte * d.scale
			for bit := range bitsPerByte {
				sh := bitsPerByte - 1 - bit
				col := ((p0 >> sh) & 1) |
					(((p1 >> sh) & 1) << 1) |
					(((p2 >> sh) & 1) << bit2) |
					(((p3 >> sh) & 1) << bit3)
				px := baseX + bit*d.scale
				for sx := range d.scale {
					firstLine[px+sx] = col
				}
			}
		}
		for sy := 1; sy < d.scale; sy++ {
			nextRow := dstRow + sy*img.Stride
			copy(img.Pix[nextRow:nextRow+x1], firstLine)
		}
	}
	return img
}
