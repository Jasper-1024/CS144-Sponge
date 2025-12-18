package bytestream

import "testing"

// TestByteStreamCapacity tests capacity limits and overflow handling
// C++ Original: tests/byte_stream_capacity.cc
func TestByteStreamCapacity(t *testing.T) {
	t.Run("overwrite", func(t *testing.T) {
		h := NewHarness(t, "overwrite", 2)

		h.Execute((&Write{Data: "cat"}).WithBytesWritten(2))

		h.Execute(&InputEnded{Expected: false})
		h.Execute(&BufferEmpty{Expected: false})
		h.Execute(&Eof{Expected: false})
		h.Execute(&BytesRead{Expected: 0})
		h.Execute(&BytesWritten{Expected: 2})
		h.Execute(&RemainingCapacity{Expected: 0})
		h.Execute(&BufferSize{Expected: 2})
		h.Execute(&Peek{Expected: "ca"})

		h.Execute((&Write{Data: "t"}).WithBytesWritten(0))

		h.Execute(&InputEnded{Expected: false})
		h.Execute(&BufferEmpty{Expected: false})
		h.Execute(&Eof{Expected: false})
		h.Execute(&BytesRead{Expected: 0})
		h.Execute(&BytesWritten{Expected: 2})
		h.Execute(&RemainingCapacity{Expected: 0})
		h.Execute(&BufferSize{Expected: 2})
		h.Execute(&Peek{Expected: "ca"})
	})

	t.Run("overwrite-clear-overwrite", func(t *testing.T) {
		h := NewHarness(t, "overwrite-clear-overwrite", 2)

		h.Execute((&Write{Data: "cat"}).WithBytesWritten(2))
		h.Execute(&Pop{Len: 2})
		h.Execute((&Write{Data: "tac"}).WithBytesWritten(2))

		h.Execute(&InputEnded{Expected: false})
		h.Execute(&BufferEmpty{Expected: false})
		h.Execute(&Eof{Expected: false})
		h.Execute(&BytesRead{Expected: 2})
		h.Execute(&BytesWritten{Expected: 4})
		h.Execute(&RemainingCapacity{Expected: 0})
		h.Execute(&BufferSize{Expected: 2})
		h.Execute(&Peek{Expected: "ta"})
	})

	t.Run("overwrite-pop-overwrite", func(t *testing.T) {
		h := NewHarness(t, "overwrite-pop-overwrite", 2)

		h.Execute((&Write{Data: "cat"}).WithBytesWritten(2))
		h.Execute(&Pop{Len: 1})
		h.Execute((&Write{Data: "tac"}).WithBytesWritten(1))

		h.Execute(&InputEnded{Expected: false})
		h.Execute(&BufferEmpty{Expected: false})
		h.Execute(&Eof{Expected: false})
		h.Execute(&BytesRead{Expected: 1})
		h.Execute(&BytesWritten{Expected: 3})
		h.Execute(&RemainingCapacity{Expected: 0})
		h.Execute(&BufferSize{Expected: 2})
		h.Execute(&Peek{Expected: "at"})
	})

	t.Run("long-stream", func(t *testing.T) {
		h := NewHarness(t, "long-stream", 3)

		h.Execute((&Write{Data: "abcdef"}).WithBytesWritten(3))
		h.Execute(&Peek{Expected: "abc"})
		h.Execute(&Pop{Len: 1})

		for i := 0; i < 99997; i++ {
			h.Execute(&RemainingCapacity{Expected: 1})
			h.Execute(&BufferSize{Expected: 2})
			h.Execute((&Write{Data: "abc"}).WithBytesWritten(1))
			h.Execute(&RemainingCapacity{Expected: 0})
			h.Execute(&Peek{Expected: "bca"})
			h.Execute(&Pop{Len: 1})

			h.Execute(&RemainingCapacity{Expected: 1})
			h.Execute(&BufferSize{Expected: 2})
			h.Execute((&Write{Data: "bca"}).WithBytesWritten(1))
			h.Execute(&RemainingCapacity{Expected: 0})
			h.Execute(&Peek{Expected: "cab"})
			h.Execute(&Pop{Len: 1})

			h.Execute(&RemainingCapacity{Expected: 1})
			h.Execute(&BufferSize{Expected: 2})
			h.Execute((&Write{Data: "cab"}).WithBytesWritten(1))
			h.Execute(&RemainingCapacity{Expected: 0})
			h.Execute(&Peek{Expected: "abc"})
			h.Execute(&Pop{Len: 1})
		}

		h.Execute(&EndInput{})
		h.Execute(&Peek{Expected: "bc"})
		h.Execute(&Pop{Len: 2})
		h.Execute(&Eof{Expected: true})
	})
}
