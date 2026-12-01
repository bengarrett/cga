package testutil

import (
	"bytes"
	"errors"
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
