package wrapping

import "testing"

// TestWrap tests the Wrap function
// C++ Original: tests/wrapping_integers_wrap.cc
func TestWrap(t *testing.T) {
	tests := []struct {
		name     string
		n        uint64
		isn      WrappingInt32
		expected WrappingInt32
	}{
		{
			name:     "wrap around zero",
			n:        3 * (1 << 32),
			isn:      NewWrappingInt32(0),
			expected: NewWrappingInt32(0),
		},
		{
			name:     "wrap with offset and ISN",
			n:        3*(1<<32) + 17,
			isn:      NewWrappingInt32(15),
			expected: NewWrappingInt32(32),
		},
		{
			name:     "wrap near max with ISN",
			n:        7*(1<<32) - 2,
			isn:      NewWrappingInt32(15),
			expected: NewWrappingInt32(13),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Wrap(tt.n, tt.isn)
			if !result.Equal(tt.expected) {
				t.Errorf("Wrap(%d, %d) = %d, expected %d",
					tt.n, tt.isn.RawValue(), result.RawValue(), tt.expected.RawValue())
			}
		})
	}
}
