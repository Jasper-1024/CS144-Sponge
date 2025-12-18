package bytestream

import "testing"

// TestByteStreamTwoWrites tests two consecutive write operations
// C++ Original: tests/byte_stream_two_writes.cc
func TestByteStreamTwoWrites(t *testing.T) {
	t.Run("write-write-end-pop-pop", func(t *testing.T) {
		h := NewHarness(t, "write-write-end-pop-pop", 15)

		h.Execute(&Write{Data: "cat"})

		h.Execute(&InputEnded{Expected: false})
		h.Execute(&BufferEmpty{Expected: false})
		h.Execute(&Eof{Expected: false})
		h.Execute(&BytesRead{Expected: 0})
		h.Execute(&BytesWritten{Expected: 3})
		h.Execute(&RemainingCapacity{Expected: 12})
		h.Execute(&BufferSize{Expected: 3})
		h.Execute(&Peek{Expected: "cat"})

		h.Execute(&Write{Data: "tac"})

		h.Execute(&InputEnded{Expected: false})
		h.Execute(&BufferEmpty{Expected: false})
		h.Execute(&Eof{Expected: false})
		h.Execute(&BytesRead{Expected: 0})
		h.Execute(&BytesWritten{Expected: 6})
		h.Execute(&RemainingCapacity{Expected: 9})
		h.Execute(&BufferSize{Expected: 6})
		h.Execute(&Peek{Expected: "cattac"})

		h.Execute(&EndInput{})

		h.Execute(&InputEnded{Expected: true})
		h.Execute(&BufferEmpty{Expected: false})
		h.Execute(&Eof{Expected: false})
		h.Execute(&BytesRead{Expected: 0})
		h.Execute(&BytesWritten{Expected: 6})
		h.Execute(&RemainingCapacity{Expected: 9})
		h.Execute(&BufferSize{Expected: 6})
		h.Execute(&Peek{Expected: "cattac"})

		h.Execute(&Pop{Len: 2})

		h.Execute(&InputEnded{Expected: true})
		h.Execute(&BufferEmpty{Expected: false})
		h.Execute(&Eof{Expected: false})
		h.Execute(&BytesRead{Expected: 2})
		h.Execute(&BytesWritten{Expected: 6})
		h.Execute(&RemainingCapacity{Expected: 11})
		h.Execute(&BufferSize{Expected: 4})
		h.Execute(&Peek{Expected: "ttac"})

		h.Execute(&Pop{Len: 4})

		h.Execute(&InputEnded{Expected: true})
		h.Execute(&BufferEmpty{Expected: true})
		h.Execute(&Eof{Expected: true})
		h.Execute(&BytesRead{Expected: 6})
		h.Execute(&BytesWritten{Expected: 6})
		h.Execute(&RemainingCapacity{Expected: 15})
		h.Execute(&BufferSize{Expected: 0})
	})

	t.Run("write-pop-write-end-pop", func(t *testing.T) {
		h := NewHarness(t, "write-pop-write-end-pop", 15)

		h.Execute(&Write{Data: "cat"})

		h.Execute(&InputEnded{Expected: false})
		h.Execute(&BufferEmpty{Expected: false})
		h.Execute(&Eof{Expected: false})
		h.Execute(&BytesRead{Expected: 0})
		h.Execute(&BytesWritten{Expected: 3})
		h.Execute(&RemainingCapacity{Expected: 12})
		h.Execute(&BufferSize{Expected: 3})
		h.Execute(&Peek{Expected: "cat"})

		h.Execute(&Pop{Len: 2})

		h.Execute(&InputEnded{Expected: false})
		h.Execute(&BufferEmpty{Expected: false})
		h.Execute(&Eof{Expected: false})
		h.Execute(&BytesRead{Expected: 2})
		h.Execute(&BytesWritten{Expected: 3})
		h.Execute(&RemainingCapacity{Expected: 14})
		h.Execute(&BufferSize{Expected: 1})
		h.Execute(&Peek{Expected: "t"})

		h.Execute(&Write{Data: "tac"})

		h.Execute(&InputEnded{Expected: false})
		h.Execute(&BufferEmpty{Expected: false})
		h.Execute(&Eof{Expected: false})
		h.Execute(&BytesRead{Expected: 2})
		h.Execute(&BytesWritten{Expected: 6})
		h.Execute(&RemainingCapacity{Expected: 11})
		h.Execute(&BufferSize{Expected: 4})
		h.Execute(&Peek{Expected: "ttac"})

		h.Execute(&EndInput{})

		h.Execute(&InputEnded{Expected: true})
		h.Execute(&BufferEmpty{Expected: false})
		h.Execute(&Eof{Expected: false})
		h.Execute(&BytesRead{Expected: 2})
		h.Execute(&BytesWritten{Expected: 6})
		h.Execute(&RemainingCapacity{Expected: 11})
		h.Execute(&BufferSize{Expected: 4})
		h.Execute(&Peek{Expected: "ttac"})

		h.Execute(&Pop{Len: 4})

		h.Execute(&InputEnded{Expected: true})
		h.Execute(&BufferEmpty{Expected: true})
		h.Execute(&Eof{Expected: true})
		h.Execute(&BytesRead{Expected: 6})
		h.Execute(&BytesWritten{Expected: 6})
		h.Execute(&RemainingCapacity{Expected: 15})
		h.Execute(&BufferSize{Expected: 0})
	})
}
