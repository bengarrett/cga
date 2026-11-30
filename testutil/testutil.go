package testutil

import (
	"bytes"
	"errors"
	"io"
	"os"
	"testing"
)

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
		tb.Fatal(err)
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
		if err1 == io.EOF || err2 == io.EOF {
			break
		}
		if !errors.Is(err1, io.ErrUnexpectedEOF) {
			tb.Fatal(err1)
		}
		if !errors.Is(err2, io.ErrUnexpectedEOF) {
			tb.Fatal(err2)
		}
	}

	return true
}
