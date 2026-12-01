package testutil

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// TestData returns the directory path to the named file in the testdata directory.
func TestData(tb testing.TB, name string) string {
	tb.Helper()

	dir := filepath.Join("testutil", "testdata")
	if name == "" {
		return dir
	}
	return filepath.Join(dir, name)
}

// BMP24 writes img as an uncompressed bottom-up 24-bit BMP.
func BMP24(tb testing.TB, img image.Image, ppm uint32) []byte {
	tb.Helper()

	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	rowSize := (w*3 + 3) &^ 3
	const hdr = 54
	var buf bytes.Buffer
	buf.WriteString("BM")
	le := binary.LittleEndian
	_ = binary.Write(&buf, le, []uint32{uint32(hdr + rowSize*h), 0, hdr, 40, uint32(w), uint32(h)})
	_ = binary.Write(&buf, le, []uint16{1, 24})
	_ = binary.Write(&buf, le, []uint32{0, uint32(rowSize * h), ppm, ppm, 0, 0})
	row := make([]byte, rowSize)
	for y := b.Max.Y - 1; y >= b.Min.Y; y-- {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			i := (x - b.Min.X) * 3
			row[i], row[i+1], row[i+2] = byte(bl>>8), byte(g>>8), byte(r>>8)
		}
		buf.Write(row)
	}
	return buf.Bytes()
}

// Dupe returns true when the content of path1 matches path2.
func Dupe(tb testing.TB, path1, path2 string) bool {
	tb.Helper()

	f1, err := os.Open(path1)
	if err != nil {
		tb.Fatal(err)
	}
	defer f1.Close()

	f2, err := os.Open(path2)
	if err != nil {
		tb.Fatal(err)
	}
	defer f2.Close()

	// 1. Quick check: compare file sizes
	info1, err := f1.Stat()
	if err != nil {
		tb.Fatal(err)
	}
	info2, err := f2.Stat()
	if err != nil {
		tb.Fatal(err)
	}
	if info1.Size() != info2.Size() {
		return false
	}

	// 2. Stream content chunk by chunk (32KB buffer)
	const chunkSize = 32 * 1024
	buf1 := make([]byte, chunkSize)
	buf2 := make([]byte, chunkSize)

	for {
		n1, err1 := io.ReadFull(f1, buf1)
		n2, err2 := io.ReadFull(f2, buf2)

		// Compare the bytes read in this chunk
		if !bytes.Equal(buf1[:n1], buf2[:n2]) {
			return false
		}

		// Handle EOF or unexpected errors
		done1 := errors.Is(err1, io.EOF) || errors.Is(err1, io.ErrUnexpectedEOF)
		done2 := errors.Is(err2, io.EOF) || errors.Is(err2, io.ErrUnexpectedEOF)
		if err1 != nil && !done1 {
			tb.Fatal(err1)
		}
		if err2 != nil && !done2 {
			tb.Fatal(err2)
		}
		if done1 || done2 {
			break
		}
	}

	return true
}
