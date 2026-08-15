package chunker_test

import (
	"bytes"
	"testing"

	"example.com/linechunk/internal/chunker"
)

// TestSplitBytesChunkIsolation verifies that mutating a byte inside the first
// chunk does not dirty the original input or any subsequent chunk. This is the
// core independence guarantee the chunker must provide.
func TestSplitBytesChunkIsolation(t *testing.T) {
	t.Parallel()

	data := []byte("abcdefghij") // 10 bytes
	want := append([]byte(nil), data...)

	got := chunker.SplitBytes(data, chunker.Config{MaxBytes: 3})
	if len(got) != 4 {
		t.Fatalf("chunks=%d want 4", len(got))
	}

	// Mutate a byte inside the first chunk.
	got[0][0] = 'Z'

	// Original input must be untouched.
	if !bytes.Equal(data, want) {
		t.Fatalf("source mutated by chunk edit: got %q want %q", data, want)
	}

	// Subsequent chunks must keep their original content.
	wantRest := [][]byte{[]byte("def"), []byte("ghi"), []byte("j")}
	for i, w := range wantRest {
		if !bytes.Equal(got[i+1], w) {
			t.Fatalf("chunk %d corrupted: got %q want %q", i+1, got[i+1], w)
		}
	}
}

// TestSplitBytesChunksAreIndependentCopies covers the aliasing path that lets
// one chunk dirty another: every chunk shares the source backing array, so a
// chunk's capacity extends over the following chunks' bytes. Appending to an
// early chunk must not overwrite a later chunk's data, and each chunk must be a
// tight copy (cap == len) so it owns no borrowed memory.
func TestSplitBytesChunksAreIndependentCopies(t *testing.T) {
	t.Parallel()

	data := []byte("abcdefghij")
	got := chunker.SplitBytes(data, chunker.Config{MaxBytes: 3})
	if len(got) < 2 {
		t.Fatal("need >=2 chunks")
	}

	// Each chunk must be a tight copy with no excess capacity borrowed from
	// the source array; otherwise an append can write through into a sibling.
	for i, c := range got {
		if cap(c) != len(c) {
			t.Fatalf("chunk %d cap=%d len=%d, not an independent copy", i, cap(c), len(c))
		}
	}

	// Appending to the first chunk must not dirty the second chunk.
	second := append([]byte(nil), got[1]...)
	got[0] = append(got[0], 'X')
	if !bytes.Equal(got[1], second) {
		t.Fatalf("append to chunk 0 dirtied chunk 1: got %q want %q", got[1], second)
	}
}
