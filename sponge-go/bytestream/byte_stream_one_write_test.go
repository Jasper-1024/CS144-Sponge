package bytestream

import "testing"

// TestByteStreamOneWrite tests single write operations
// C++ Original: tests/byte_stream_one_write.cc
func TestByteStreamOneWrite(t *testing.T) {
	t.Run("write-end-pop", func(t *testing.T) {
		h := NewHarness(t, "write-end-pop", 15)

		h.Execute(&Write{Data: "cat"})

		h.Execute(&InputEnded{Expected: false})
		h.Execute(&BufferEmpty{Expected: false})
		h.Execute(&Eof{Expected: false})
		h.Execute(&BytesRead{Expected: 0})
		h.Execute(&BytesWritten{Expected: 3})
		h.Execute(&RemainingCapacity{Expected: 12})
		h.Execute(&BufferSize{Expected: 3})
		h.Execute(&Peek{Expected: "cat"})

		h.Execute(&EndInput{})

		h.Execute(&InputEnded{Expected: true})
		h.Execute(&BufferEmpty{Expected: false})
		h.Execute(&Eof{Expected: false})
		h.Execute(&BytesRead{Expected: 0})
		h.Execute(&BytesWritten{Expected: 3})
		h.Execute(&RemainingCapacity{Expected: 12})
		h.Execute(&BufferSize{Expected: 3})
		h.Execute(&Peek{Expected: "cat"})

		h.Execute(&Pop{Len: 3})

		h.Execute(&InputEnded{Expected: true})
		h.Execute(&BufferEmpty{Expected: true})
		h.Execute(&Eof{Expected: true})
		h.Execute(&BytesRead{Expected: 3})
		h.Execute(&BytesWritten{Expected: 3})
		h.Execute(&RemainingCapacity{Expected: 15})
		h.Execute(&BufferSize{Expected: 0})
	})

	t.Run("write-pop-end", func(t *testing.T) {
		h := NewHarness(t, "write-pop-end", 15)

		h.Execute(&Write{Data: "cat"})

		h.Execute(&InputEnded{Expected: false})
		h.Execute(&BufferEmpty{Expected: false})
		h.Execute(&Eof{Expected: false})
		h.Execute(&BytesRead{Expected: 0})
		h.Execute(&BytesWritten{Expected: 3})
		h.Execute(&RemainingCapacity{Expected: 12})
		h.Execute(&BufferSize{Expected: 3})
		h.Execute(&Peek{Expected: "cat"})

		h.Execute(&Pop{Len: 3})

		h.Execute(&InputEnded{Expected: false})
		h.Execute(&BufferEmpty{Expected: true})
		h.Execute(&Eof{Expected: false})
		h.Execute(&BytesRead{Expected: 3})
		h.Execute(&BytesWritten{Expected: 3})
		h.Execute(&RemainingCapacity{Expected: 15})
		h.Execute(&BufferSize{Expected: 0})

		h.Execute(&EndInput{})

		h.Execute(&InputEnded{Expected: true})
		h.Execute(&BufferEmpty{Expected: true})
		h.Execute(&Eof{Expected: true})
		h.Execute(&BytesRead{Expected: 3})
		h.Execute(&BytesWritten{Expected: 3})
		h.Execute(&RemainingCapacity{Expected: 15})
		h.Execute(&BufferSize{Expected: 0})
	})

	t.Run("write-pop2-end", func(t *testing.T) {
		h := NewHarness(t, "write-pop2-end", 15)

		h.Execute(&Write{Data: "cat"})

		h.Execute(&InputEnded{Expected: false})
		h.Execute(&BufferEmpty{Expected: false})
		h.Execute(&Eof{Expected: false})
		h.Execute(&BytesRead{Expected: 0})
		h.Execute(&BytesWritten{Expected: 3})
		h.Execute(&RemainingCapacity{Expected: 12})
		h.Execute(&BufferSize{Expected: 3})
		h.Execute(&Peek{Expected: "cat"})

		h.Execute(&Pop{Len: 1})

		h.Execute(&InputEnded{Expected: false})
		h.Execute(&BufferEmpty{Expected: false})
		h.Execute(&Eof{Expected: false})
		h.Execute(&BytesRead{Expected: 1})
		h.Execute(&BytesWritten{Expected: 3})
		h.Execute(&RemainingCapacity{Expected: 13})
		h.Execute(&BufferSize{Expected: 2})
		h.Execute(&Peek{Expected: "at"})

		h.Execute(&Pop{Len: 2})

		h.Execute(&InputEnded{Expected: false})
		h.Execute(&BufferEmpty{Expected: true})
		h.Execute(&Eof{Expected: false})
		h.Execute(&BytesRead{Expected: 3})
		h.Execute(&BytesWritten{Expected: 3})
		h.Execute(&RemainingCapacity{Expected: 15})
		h.Execute(&BufferSize{Expected: 0})

		h.Execute(&EndInput{})

		h.Execute(&InputEnded{Expected: true})
		h.Execute(&BufferEmpty{Expected: true})
		h.Execute(&Eof{Expected: true})
		h.Execute(&BytesRead{Expected: 3})
		h.Execute(&BytesWritten{Expected: 3})
		h.Execute(&RemainingCapacity{Expected: 15})
		h.Execute(&BufferSize{Expected: 0})
	})
}
