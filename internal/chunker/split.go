package chunker

// Config controls byte chunking.
type Config struct {
	MaxBytes int
}

func (c Config) withDefaults() Config {
	if c.MaxBytes <= 0 {
		c.MaxBytes = 1024
	}
	return c
}

// SplitBytes partitions data into chunks of at most MaxBytes.
// Each chunk must be an independent copy of the bytes.
func SplitBytes(data []byte, cfg Config) [][]byte {
	cfg = cfg.withDefaults()
	if len(data) == 0 {
		return nil
	}
	var out [][]byte
	for i := 0; i < len(data); i += cfg.MaxBytes {
		j := i + cfg.MaxBytes
		if j > len(data) {
			j = len(data)
		}
		chunk := make([]byte, j-i)
		copy(chunk, data[i:j])
		out = append(out, chunk)
	}
	return out
}
