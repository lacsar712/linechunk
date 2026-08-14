package main

import (
	"fmt"
	"os"

	"example.com/linechunk/internal/chunker"
)

func main() {
	data := []byte("abcdefghij")
	chunks := chunker.SplitBytes(data, chunker.Config{MaxBytes: 3})
	for i, c := range chunks {
		fmt.Fprintf(os.Stdout, "%d: %q\n", i, c)
	}
}
