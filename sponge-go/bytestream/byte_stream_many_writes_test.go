package bytestream

import (
	"math/rand"
	"os"
	"strconv"
	"testing"
	"time"
)

// TestByteStreamManyWrites performs stress testing with many random writes
// C++ Original: tests/byte_stream_many_writes.cc
func TestByteStreamManyWrites(t *testing.T) {
	const (
		nreps    = 1000
		minWrite = 10
		maxWrite = 200
		capacity = maxWrite * nreps
	)

	t.Run("many-writes", func(t *testing.T) {
		h := NewHarness(t, "many-writes", capacity)

		// Use seed from environment variable SEED for reproducibility,
		// or time-based seed for randomness
		seed := time.Now().UnixNano()
		if seedStr := os.Getenv("SEED"); seedStr != "" {
			if parsedSeed, err := strconv.ParseInt(seedStr, 10, 64); err == nil {
				seed = parsedSeed
				t.Logf("Using SEED from environment: %d", seed)
			}
		}

		rng := rand.New(rand.NewSource(seed))
		acc := uint64(0)

		for i := 0; i < nreps; i++ {
			size := minWrite + rng.Intn(maxWrite-minWrite)
			data := make([]byte, size)
			for j := range data {
				data[j] = 'a' + byte(rng.Intn(26))
			}

			h.Execute((&Write{Data: string(data)}).WithBytesWritten(size))
			acc += uint64(size)

			h.Execute(&InputEnded{Expected: false})
			h.Execute(&BufferEmpty{Expected: false})
			h.Execute(&Eof{Expected: false})
			h.Execute(&BytesRead{Expected: 0})
			h.Execute(&BytesWritten{Expected: acc})
			h.Execute(&RemainingCapacity{Expected: capacity - int(acc)})
			h.Execute(&BufferSize{Expected: int(acc)})
		}
	})
}
