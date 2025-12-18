package bytestream

import "testing"

// TestByteStreamConstruction tests basic construction and initialization
// C++ Original: tests/byte_stream_construction.cc
func TestByteStreamConstruction(t *testing.T) {
	t.Run("construction", func(t *testing.T) {
		h := NewHarness(t, "construction", 15)
		h.Execute(&InputEnded{Expected: false})
		h.Execute(&BufferEmpty{Expected: true})
		h.Execute(&Eof{Expected: false})
		h.Execute(&BytesRead{Expected: 0})
		h.Execute(&BytesWritten{Expected: 0})
		h.Execute(&RemainingCapacity{Expected: 15})
		h.Execute(&BufferSize{Expected: 0})
	})

	t.Run("construction-end", func(t *testing.T) {
		h := NewHarness(t, "construction-end", 15)
		h.Execute(&EndInput{})
		h.Execute(&InputEnded{Expected: true})
		h.Execute(&BufferEmpty{Expected: true})
		h.Execute(&Eof{Expected: true})
		h.Execute(&BytesRead{Expected: 0})
		h.Execute(&BytesWritten{Expected: 0})
		h.Execute(&RemainingCapacity{Expected: 15})
		h.Execute(&BufferSize{Expected: 0})
	})
}
