package wrapping

import "testing"

// TestComparison tests WrappingInt32 comparison and arithmetic operations
// C++ Original: tests/wrapping_integers_cmp.cc
func TestComparison(t *testing.T) {
	// Test basic equality
	t.Run("equality", func(t *testing.T) {
		a := NewWrappingInt32(100)
		b := NewWrappingInt32(100)
		c := NewWrappingInt32(200)

		if !a.Equal(b) {
			t.Errorf("Expected %d to equal %d", a.RawValue(), b.RawValue())
		}

		if a.Equal(c) {
			t.Errorf("Expected %d to not equal %d", a.RawValue(), c.RawValue())
		}
	})

	// Test offset calculation
	t.Run("offset", func(t *testing.T) {
		tests := []struct {
			name     string
			a        WrappingInt32
			b        WrappingInt32
			expected int32
		}{
			{
				name:     "simple positive offset",
				a:        NewWrappingInt32(100),
				b:        NewWrappingInt32(150),
				expected: 50,
			},
			{
				name:     "simple negative offset",
				a:        NewWrappingInt32(150),
				b:        NewWrappingInt32(100),
				expected: -50,
			},
			{
				name:     "wrap around forward",
				a:        NewWrappingInt32(0xFFFFFFFF),
				b:        NewWrappingInt32(5),
				expected: 6,
			},
			{
				name:     "wrap around backward",
				a:        NewWrappingInt32(5),
				b:        NewWrappingInt32(0xFFFFFFFF),
				expected: -6,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				result := tt.a.Offset(tt.b)
				if result != tt.expected {
					t.Errorf("Offset from %d to %d = %d, expected %d",
						tt.a.RawValue(), tt.b.RawValue(), result, tt.expected)
				}
			})
		}
	})

	// Test Add and Sub operations
	t.Run("add and sub", func(t *testing.T) {
		tests := []struct {
			name     string
			start    WrappingInt32
			add      uint32
			expected WrappingInt32
		}{
			{
				name:     "simple addition",
				start:    NewWrappingInt32(100),
				add:      50,
				expected: NewWrappingInt32(150),
			},
			{
				name:     "addition with wrap",
				start:    NewWrappingInt32(0xFFFFFFF0),
				add:      0x20,
				expected: NewWrappingInt32(0x10),
			},
			{
				name:     "add zero",
				start:    NewWrappingInt32(12345),
				add:      0,
				expected: NewWrappingInt32(12345),
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				result := tt.start.Add(tt.add)
				if !result.Equal(tt.expected) {
					t.Errorf("%d + %d = %d, expected %d",
						tt.start.RawValue(), tt.add, result.RawValue(), tt.expected.RawValue())
				}

				// Test that Sub reverses Add
				reversed := result.Sub(tt.add)
				if !reversed.Equal(tt.start) {
					t.Errorf("(%d + %d) - %d = %d, expected %d",
						tt.start.RawValue(), tt.add, tt.add, reversed.RawValue(), tt.start.RawValue())
				}
			})
		}
	})
}
