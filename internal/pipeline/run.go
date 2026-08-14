package pipeline

import "example.com/linechunk/internal/chunker"

// Run splits payload and returns total chunk count.
func Run(payload []byte, max int) int {
	return len(chunker.SplitBytes(payload, chunker.Config{MaxBytes: max}))
}
