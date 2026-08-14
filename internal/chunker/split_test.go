package chunker_test

import (
	"bytes"
	"testing"

	"example.com/linechunk/internal/chunker"
)

func TestSplitBytesCounts(t *testing.T) {
	data := []byte("abcdefghij")
	got := chunker.SplitBytes(data, chunker.Config{MaxBytes: 3})
	if len(got) != 4 {
		t.Fatalf("chunks=%d want 4", len(got))
	}
	if len(got[3]) != 1 {
		t.Fatalf("last=%d want 1", len(got[3]))
	}
}

func TestSplitBytesIndependent(t *testing.T) {
	data := []byte("abcdefghij")
	got := chunker.SplitBytes(data, chunker.Config{MaxBytes: 3})
	if len(got) < 2 {
		t.Fatal("need >=2 chunks")
	}
	got[0][0] = 'Z'
	if data[0] == 'Z' {
		t.Fatalf("mutating chunk mutated source: %q", data)
	}
	if !bytes.Equal(got[1], []byte("def")) {
		t.Fatalf("chunk1 corrupted: %q", got[1])
	}
}
