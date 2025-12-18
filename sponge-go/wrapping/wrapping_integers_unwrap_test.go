package wrapping

import "testing"

// TestUnwrap tests the Unwrap function
// C++ Original: tests/wrapping_integers_unwrap.cc
func TestUnwrap(t *testing.T) {
	tests := []struct {
		name       string
		n          WrappingInt32
		isn        WrappingInt32
		checkpoint uint64
		expected   uint64
	}{
		{
			name:       "unwrap first byte after ISN",
			n:          NewWrappingInt32(1),
			isn:        NewWrappingInt32(0),
			checkpoint: 0,
			expected:   1,
		},
		{
			name:       "unwrap first byte after first wrap",
			n:          NewWrappingInt32(1),
			isn:        NewWrappingInt32(0),
			checkpoint: 0xFFFFFFFF,
			expected:   (1 << 32) + 1,
		},
		{
			name:       "unwrap last byte before third wrap",
			n:          NewWrappingInt32(0xFFFFFFFF - 1),
			isn:        NewWrappingInt32(0),
			checkpoint: 3 * (1 << 32),
			expected:   3*(1<<32) - 2,
		},
		{
			name:       "unwrap 10th from last byte before third wrap",
			n:          NewWrappingInt32(0xFFFFFFFF - 10),
			isn:        NewWrappingInt32(0),
			checkpoint: 3 * (1 << 32),
			expected:   3*(1<<32) - 11,
		},
		{
			name:       "non-zero ISN",
			n:          NewWrappingInt32(0xFFFFFFFF),
			isn:        NewWrappingInt32(10),
			checkpoint: 3 * (1 << 32),
			expected:   3*(1<<32) - 11,
		},
		{
			name:       "big unwrap",
			n:          NewWrappingInt32(0xFFFFFFFF),
			isn:        NewWrappingInt32(0),
			checkpoint: 0,
			expected:   0xFFFFFFFF,
		},
		{
			name:       "unwrap a non-zero ISN",
			n:          NewWrappingInt32(16),
			isn:        NewWrappingInt32(16),
			checkpoint: 0,
			expected:   0,
		},
		{
			name:       "big unwrap with non-zero ISN (case 1)",
			n:          NewWrappingInt32(15),
			isn:        NewWrappingInt32(16),
			checkpoint: 0,
			expected:   0xFFFFFFFF,
		},
		{
			name:       "big unwrap with non-zero ISN (case 2)",
			n:          NewWrappingInt32(0),
			isn:        NewWrappingInt32(0x7FFFFFFF),
			checkpoint: 0,
			expected:   uint64(0x7FFFFFFF) + 2,
		},
		{
			name:       "barely big unwrap with non-zero ISN",
			n:          NewWrappingInt32(0xFFFFFFFF),
			isn:        NewWrappingInt32(0x7FFFFFFF),
			checkpoint: 0,
			expected:   1 << 31,
		},
		{
			name:       "nearly big unwrap with non-zero ISN",
			n:          NewWrappingInt32(0xFFFFFFFF),
			isn:        NewWrappingInt32(1 << 31),
			checkpoint: 0,
			expected:   0xFFFFFFFF >> 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Unwrap(tt.n, tt.isn, tt.checkpoint)
			if result != tt.expected {
				t.Errorf("Unwrap(%d, %d, %d) = %d, expected %d",
					tt.n.RawValue(), tt.isn.RawValue(), tt.checkpoint, result, tt.expected)
			}
		})
	}
}
