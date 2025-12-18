package wrapping

import (
	"math/rand"
	"testing"
)

// checkRoundtrip verifies that unwrap(wrap(value, isn), isn, checkpoint) equals value
func checkRoundtrip(t *testing.T, isn WrappingInt32, value uint64, checkpoint uint64) {
	t.Helper()
	wrapped := Wrap(value, isn)
	unwrapped := Unwrap(wrapped, isn, checkpoint)
	if unwrapped != value {
		t.Errorf("Roundtrip failed: unwrap(wrap(%d, %d), %d, %d) = %d, expected %d (difference from checkpoint: %d)",
			value, isn.RawValue(), isn.RawValue(), checkpoint, unwrapped, value, int64(value)-int64(checkpoint))
	}
}

// TestRoundtrip tests that wrap and unwrap are inverses of each other
// C++ Original: tests/wrapping_integers_roundtrip.cc
func TestRoundtrip(t *testing.T) {
	// Seed for reproducibility
	rng := rand.New(rand.NewSource(1234567890))

	const bigOffset uint64 = (1 << 31) - 1

	for i := 0; i < 1000000; i++ {
		// Generate random ISN (full 32-bit range)
		isn := NewWrappingInt32(rng.Uint32())

		// Generate random value (63-bit to avoid overflow)
		val := uint64(rng.Int63())

		// Generate random offset (31-bit)
		offset := uint64(rng.Int31())

		// Test various checkpoint scenarios
		checkRoundtrip(t, isn, val, val)
		checkRoundtrip(t, isn, val+1, val)
		if val > 0 {
			checkRoundtrip(t, isn, val-1, val)
		}
		checkRoundtrip(t, isn, val+offset, val)
		if val >= offset {
			checkRoundtrip(t, isn, val-offset, val)
		}
		checkRoundtrip(t, isn, val+bigOffset, val)
		if val >= bigOffset {
			checkRoundtrip(t, isn, val-bigOffset, val)
		}
	}
}
