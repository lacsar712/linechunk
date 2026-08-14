package pipeline_test

import (
	"testing"

	"example.com/linechunk/internal/pipeline"
)

func TestRun(t *testing.T) {
	if n := pipeline.Run([]byte("hello"), 2); n != 3 {
		t.Fatalf("n=%d", n)
	}
}
