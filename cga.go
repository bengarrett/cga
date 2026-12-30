// Package cga decodes 320x200 4-color IBM CGA graphics and raw 320x200
// 16-color EGA screen dumps into Go image.Image values.
package cga

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"io"

	"github.com/bengarrett/cga/internal/com"
)

const (
	// Width is the native horizontal resolution of CGA 320x200 4-color graphics.
	Width = 320
	// Height is the native vertical resolution of CGA 320x200 4-color graphics.
	Height = 200
	// Scale is the integer nearest-neighbor multiplier applied to decoded CGA images.
	Scale = 4
)

const (
	bankSize = 8192
	cgaSize  = bankSize * 2
	rows     = 80

	spiMin = 16000
	spiLen = 5

	bsaveLen   = 7
	bsaveMagic = 0xFD
	bsaveSegm  = 0xB800

	linearSize = Height * rows // 16000 bytes
	linearLen  = 6
	linearBPP  = 2

	jmpNear = 0xE9
	jmpShrt = 0xEB
)

// ErrUnsupported indicates the input does not contain a recognized CGA graphics dump.
var ErrUnsupported = errors.New("cga: unsupported graphics dump")

// Standard IBM CGA RGBI hardware colors.
//
//nolint:mnd,gochecknoglobals
var (
	cgaBlack        = color.NRGBA{R: 0, G: 0, B: 0, A: 255}       // #000000
	cgaGreen        = color.NRGBA{R: 0, G: 170, B: 0, A: 255}     // #00AA00
	cgaCyan         = color.NRGBA{R: 0, G: 170, B: 170, A: 255}   // #00AAAA
	cgaRed          = color.NRGBA{R: 170, G: 0, B: 0, A: 255}     // #AA0000
	cgaMagenta      = color.NRGBA{R: 170, G: 0, B: 170, A: 255}   // #AA00AA
	cgaBrown        = color.NRGBA{R: 170, G: 85, B: 0, A: 255}    // #AA5500
	cgaLightGray    = color.NRGBA{R: 170, G: 170, B: 170, A: 255} // #AAAAAA
	cgaLightGreen   = color.NRGBA{R: 85, G: 255, B: 85, A: 255}   // #55FF55
	cgaLightCyan    = color.NRGBA{R: 85, G: 255, B: 255, A: 255}  // #55FFFF
	cgaLightRed     = color.NRGBA{R: 255, G: 85, B: 85, A: 255}   // #FF5555
	cgaLightMagenta = color.NRGBA{R: 255, G: 85, B: 255, A: 255}  // #FF55FF
	cgaYellow       = color.NRGBA{R: 255, G: 255, B: 85, A: 255}  // #FFFF55
	cgaWhite        = color.NRGBA{R: 255, G: 255, B: 255, A: 255} // #FFFFFF
)

// Standard 4-color CGA graphics palettes (Mode 4 Palettes 0 & 1 and Mode 5, high and low intensity).
// For a visualization of the palettes, see https://en.wikipedia.org/wiki/Color_Graphics_Adapter#320_%C3%97_200
//
//nolint:gochecknoglobals
var (
	// PaletteCyan is CGA mode 4, palette 1, high intensity.
	PaletteCyan = color.Palette{cgaBlack, cgaLightCyan, cgaLightMagenta, cgaWhite}
	// PaletteCyanLow is CGA mode 4, palette 1, low intensity.
	PaletteCyanLow = color.Palette{cgaBlack, cgaCyan, cgaMagenta, cgaLightGray}
	// PaletteGreen is CGA mode 4, palette 0, high intensity.
	PaletteGreen = color.Palette{cgaBlack, cgaLightGreen, cgaLightRed, cgaYellow}
	// PaletteGreenLow is CGA mode 4, palette 0, low intensity.
	PaletteGreenLow = color.Palette{cgaBlack, cgaGreen, cgaRed, cgaBrown}
	// PaletteRed is CGA mode 5, high intensity.
	PaletteRed = color.Palette{cgaBlack, cgaLightCyan, cgaLightRed, cgaWhite}
	// PaletteRedLow is CGA mode 5, low intensity.
	PaletteRedLow = color.Palette{cgaBlack, cgaCyan, cgaRed, cgaLightGray}
)

// CGA configures how a 320x200 4-color CGA screen is decoded.
type CGA struct {
	// Palette selects the 4-color CGA palette (defaults to PaletteCyan).
	Palette color.Palette
	// Scale sets the integer nearest-neighbor multiplier from 1 to 4 (defaults to 4).
	Scale int
}

// Decode reads a binary CGA image from r and returns it as an *image.Paletted.
func (c CGA) Decode(r io.Reader) (image.Image, error) {
	const format = "cga decode reader: %w"
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf(format, err)
	}
	d := decoder{
		data:  data,
		p:     c.Palette,
		scale: c.Scale,
		mode6: false,
		ega:   false,
	}

	out := d.decode()
	if len(out) < 1 {
		return nil, ErrUnsupported
	}

	return d.paletted(out), nil
}

// Decode reads a binary CGA image from r and returns it as an image.Image.
// It uses the default cyan palette and scales the graphics by x4 to create a 1280x800 pixel image.
func Decode(r io.Reader) (image.Image, error) {
	c := CGA{
		Palette: PaletteCyan,
		Scale:   Scale,
	}
	return c.Decode(r)
}

func (d *decoder) paletted(data []byte) *image.Paletted {
	if d.ega {
		return d.palettedEGA(data)
	}
	if d.mode6 {
		return d.palettedMode6(data)
	}
	const minColors = 4
	if len(d.p) < minColors {
		d.p = PaletteCyan
	}
	if d.scale < 1 || d.scale > Scale {
		d.scale = Scale
	}

	x1 := Width * d.scale
	y1 := Height * d.scale
	img := image.NewPaletted(image.Rect(0, 0, x1, y1), d.p)
	const (
		banks = 2
		mask  = 3 // 2-bit mask
		bpp   = 2 // bits per pixel
		shift = 6
		ppb   = 4 // pixel per byte
	)
	for y := range Height {
		bankOffset := (y / banks) * rows
		if y%banks == 1 {
			bankOffset += bankSize
		}
		if bankOffset+rows > len(data) {
			break
		}
		row := data[bankOffset : bankOffset+rows]
		dstRow := y * d.scale * img.Stride
		firstLine := img.Pix[dstRow : dstRow+x1]
		for bx := range rows {
			b := row[bx]
			baseX := bx * ppb * d.scale
			for p := range ppb {
				idx := (b >> (shift - bpp*p)) & mask
				px := baseX + p*d.scale
				for sx := range d.scale {
					firstLine[px+sx] = idx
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

type decoder struct {
	data []byte

	p     color.Palette
	scale int
	mode6 bool
	ega   bool
}

func (d *decoder) palettedMode6(data []byte) *image.Paletted {
	if d.scale < 1 || d.scale > Scale {
		d.scale = Scale
	}
	const (
		width6 = Width * 2
		banks  = 2
		ppb    = 8
		shift  = 7
	)
	pal := color.Palette{cgaBlack, cgaWhite}
	x1 := width6 * d.scale
	y1 := Height * d.scale
	img := image.NewPaletted(image.Rect(0, 0, x1, y1), pal)
	for y := range Height {
		bankOffset := (y / banks) * rows
		if y%banks == 1 {
			bankOffset += bankSize
		}
		if bankOffset+rows > len(data) {
			break
		}
		row := data[bankOffset : bankOffset+rows]
		dstRow := y * d.scale * img.Stride
		firstLine := img.Pix[dstRow : dstRow+x1]
		for bx := range rows {
			b := row[bx]
			baseX := bx * ppb * d.scale
			for p := range ppb {
				idx := (b >> (shift - p)) & 1
				px := baseX + p*d.scale
				for sx := range d.scale {
					firstLine[px+sx] = idx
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

func (d *decoder) isMode6COM() bool {
	const (
		scanWindow = 64
		maxGap     = 32
	)
	if len(d.data) < cgaSize {
		return false
	}
	probe := d.data[:min(len(d.data), scanWindow)]
	vramSig := []byte{0xB8, 0x00, 0xB8, 0x8E, 0xC0}
	for _, modeSig := range [][]byte{
		{0xB0, 0x06, 0xCD, 0x10},
		{0xB8, 0x06, 0x00, 0xCD, 0x10},
	} {
		idx := bytes.Index(probe, modeSig)
		if idx < 0 {
			continue
		}
		start := idx + len(modeSig)
		end := min(start+maxGap, len(probe))
		if bytes.Contains(probe[start:end], vramSig) {
			return true
		}
	}
	return false
}

func (d *decoder) decode() []byte {
	buf, ok := d.decodeSPI()
	if ok {
		return buf
	}
	buf, ok = d.decodeBSave()
	if ok {
		return buf
	}
	buf, ok = d.decodeGet()
	if ok {
		return buf
	}
	buf, ok = d.decodeLinear()
	if ok {
		return buf
	}
	buf, ok = d.decodeLinearWH()
	if ok {
		return buf
	}
	buf, ok = d.decodeVRAM()
	if ok {
		return buf
	}
	if len(d.data) == egaSize {
		d.ega = true
		return d.data
	}
	if d.isMode6COM() {
		if buf, ok = com.Decode(d.data); ok {
			d.mode6 = true
			return buf
		}
	}
	buf, ok = com.Decode(d.data)
	if ok {
		return buf
	}
	// not valid
	return nil
}

func (d *decoder) decodeSPI() ([]byte, bool) {
	sig := []byte("SPI")
	if len(d.data) < spiLen {
		return nil, false
	}
	if d.data[0] != jmpNear && d.data[0] != jmpShrt && !bytes.HasPrefix(d.data, sig) {
		return nil, false
	}

	for searchFrom := 0; ; {
		rel := bytes.Index(d.data[searchFrom:], sig)
		if rel < 0 {
			return nil, false
		}
		idx := searchFrom + rel
		if out, ok := decodeSPI(d.data[idx:]); ok {
			return out, true
		}
		searchFrom = idx + 1
	}
}

func decodeSPI(tail []byte) ([]byte, bool) {
	if len(tail) < spiLen {
		return nil, false
	}
	pairCount := int(binary.LittleEndian.Uint16(tail[3:5]))
	if spiLen+2*pairCount != len(tail) {
		return nil, false
	}
	out := make([]byte, 0, cgaSize)
	for pos := spiLen; pos < len(tail); pos += 2 {
		val := tail[pos]
		rep := int(tail[pos+1]) + 1
		if len(out)+rep > cgaSize {
			return nil, false
		}
		for range rep {
			out = append(out, val)
		}
	}
	if len(out) < spiMin {
		return nil, false
	}
	if len(out) < cgaSize {
		out = append(out, make([]byte, cgaSize-len(out))...)
	}
	return out, true
}

func (d *decoder) decodeBSave() ([]byte, bool) {
	const pair = 2
	const bsaveMin = bankSize + (Height/pair)*rows // 16192 bytes (bank 0 + active bank 1)
	if len(d.data) < bsaveLen+bsaveMin || d.data[0] != bsaveMagic {
		return nil, false
	}
	seg := binary.LittleEndian.Uint16(d.data[1:3])
	payloadLen := int(binary.LittleEndian.Uint16(d.data[5:7]))
	if seg != bsaveSegm || payloadLen < bsaveMin || payloadLen > cgaSize || len(d.data) < bsaveLen+payloadLen {
		return nil, false
	}
	out := make([]byte, cgaSize)
	copy(out, d.data[bsaveLen:bsaveLen+payloadLen])
	return out, true
}

// decodeGet decodes a BASIC BSAVE GET graphics array (320x200 4-color CGA, top-down).
func (d *decoder) decodeGet() ([]byte, bool) {
	const (
		getHdrLen = 4
		banks     = 2
	)
	if len(d.data) < bsaveLen+getHdrLen || d.data[0] != bsaveMagic {
		return nil, false
	}
	payloadLen := int(binary.LittleEndian.Uint16(d.data[5:7]))
	widthBits := int(binary.LittleEndian.Uint16(d.data[bsaveLen : bsaveLen+2]))
	height := int(binary.LittleEndian.Uint16(d.data[bsaveLen+2 : bsaveLen+getHdrLen]))
	if widthBits != Width*linearBPP || height != Height || payloadLen != getHdrLen+linearSize {
		return nil, false
	}
	if len(d.data) < bsaveLen+payloadLen || len(d.data) > bsaveLen+payloadLen+1 {
		return nil, false
	}
	src := d.data[bsaveLen+getHdrLen : bsaveLen+payloadLen]
	out := make([]byte, cgaSize)
	for y := range Height {
		dstOff := (y / banks) * rows
		if y%banks == 1 {
			dstOff += bankSize
		}
		copy(out[dstOff:dstOff+rows], src[y*rows:(y+1)*rows])
	}
	return out, true
}

func (d *decoder) decodeLinear() ([]byte, bool) {
	if len(d.data) < linearLen+linearSize {
		return nil, false
	}
	bpp := binary.LittleEndian.Uint16(d.data[0:2])
	w := binary.LittleEndian.Uint16(d.data[2:4])
	h := binary.LittleEndian.Uint16(d.data[4:6])
	if bpp != linearBPP || w != Width || h != Height {
		return nil, false
	}
	linear := d.data[linearLen : linearLen+linearSize]
	out := make([]byte, cgaSize)
	const banks = 2
	for y := range Height {
		srcRow := Height - 1 - y
		dstOff := (y / banks) * rows
		if y%banks == 1 {
			dstOff += bankSize
		}
		copy(out[dstOff:dstOff+rows], linear[srcRow*rows:(srcRow+1)*rows])
	}
	return out, true
}

// decodeLinearWH decodes a 4-byte-header (uint16 LE width, height) top-down
// linear 320x200 4-color CGA image (16,004 bytes total).
func (d *decoder) decodeLinearWH() ([]byte, bool) {
	const (
		hdrLen = 4
		banks  = 2
	)
	if len(d.data) != hdrLen+linearSize {
		return nil, false
	}
	w := binary.LittleEndian.Uint16(d.data[0:2])
	h := binary.LittleEndian.Uint16(d.data[2:4])
	if w != Width || h != Height {
		return nil, false
	}
	src := d.data[hdrLen:]
	out := make([]byte, cgaSize)
	for y := range Height {
		dstOff := (y / banks) * rows
		if y%banks == 1 {
			dstOff += bankSize
		}
		copy(out[dstOff:dstOff+rows], src[y*rows:(y+1)*rows])
	}
	return out, true
}

func (d *decoder) decodeVRAM() ([]byte, bool) {
	if len(d.data) != cgaSize {
		return nil, false
	}
	out := make([]byte, cgaSize)
	copy(out, d.data)
	return out, true
}
