package bytestream

import "io"

// ByteStream is a reliable, in-order byte stream with bounded capacity.
//
// Bytes are written on the "input" side and read from the "output" side.
// The byte stream is single-threaded (for use by one thread at a time).
//
// The writer can end the input, and then no more bytes can be written.
// The reader can read bytes until the stream is empty and input has ended.
//
// Implements Ring Buffer for zero-copy and zero-reallocation performance.
type ByteStream struct {
	buffer   []byte // Fixed-size ring buffer
	readPos  int    // Read pointer
	writePos int    // Write pointer
	size     int    // Current data size (to distinguish empty from full)
	capacity int    // Buffer capacity

	inputEnded bool // Whether input has ended

	bytesWritten uint64 // Total bytes written
	bytesRead    uint64 // Total bytes read

	err error // Error state flag
}

// NewByteStream creates a new ByteStream with given capacity
func NewByteStream(capacity int) *ByteStream {
	return &ByteStream{
		buffer:   make([]byte, capacity), // Pre-allocate fixed-size buffer
		readPos:  0,
		writePos: 0,
		size:     0,
		capacity: capacity,
	}
}

// Write writes data into the stream. Returns number of bytes written.
// Implements io.Writer interface.
//
// TODO: Your code here
//
// Steps:
// 1. If input has ended, return (0, io.EOF)
// 2. Calculate available space: capacity - size
// 3. Write min(len(data), available) bytes
// 4. Handle ring buffer wrap-around:
//   - If writePos + n <= capacity: single contiguous write
//   - Otherwise: two-part write (wrap around)
//
// 5. Update size, writePos, and bytesWritten
func (bs *ByteStream) Write(data []byte) (int, error) {
	panic("not implemented")
}

// RemainingCapacity returns available capacity for writing
func (bs *ByteStream) RemainingCapacity() int {
	return bs.capacity - bs.size
}

// EndInput signals that the stream has reached its ending
func (bs *ByteStream) EndInput() {
	bs.inputEnded = true
}

// Peek returns next n bytes without removing them.
// Returns a slice that shares the underlying array with the buffer when data is contiguous.
// IMPORTANT: Caller must not modify the returned slice.
//
// TODO: Your code here
//
// Steps:
// 1. Calculate readLen = min(n, size)
// 2. If readLen == 0, return nil
// 3. If data is contiguous (readPos + readLen <= capacity):
//   - Return slice reference (zero-copy)
//
// 4. If data wraps around:
//   - Allocate new buffer and copy both parts
func (bs *ByteStream) Peek(n int) ([]byte, error) {
	panic("not implemented")
}

// Pop removes n bytes from the buffer
//
// TODO: Your code here
//
// Steps:
// 1. Calculate readLen = min(n, size)
// 2. Update readPos (handle wrap-around)
// 3. Update size and bytesRead
func (bs *ByteStream) Pop(n int) error {
	panic("not implemented")
}

// Read reads data from the stream and removes it.
// Implements io.Reader interface.
//
// TODO: Your code here
//
// Steps:
// 1. If size == 0:
//   - If inputEnded, return (0, io.EOF)
//   - Otherwise return (0, nil)
//
// 2. Calculate readLen = min(len(p), size)
// 3. Handle ring buffer wrap-around (similar to Write)
// 4. Update readPos, size, and bytesRead
func (bs *ByteStream) Read(p []byte) (int, error) {
	panic("not implemented")
}

// InputEnded returns true if the stream input has ended
func (bs *ByteStream) InputEnded() bool {
	return bs.inputEnded
}

// BufferSize returns the maximum amount that can currently be read from the stream
func (bs *ByteStream) BufferSize() int {
	return bs.size
}

// BufferEmpty returns true if the buffer is empty
func (bs *ByteStream) BufferEmpty() bool {
	return bs.size == 0
}

// Eof returns true if output has reached EOF (input ended and buffer empty)
func (bs *ByteStream) Eof() bool {
	return bs.InputEnded() && bs.BufferEmpty()
}

// BytesWritten returns total number of bytes written
func (bs *ByteStream) BytesWritten() uint64 {
	return bs.bytesWritten
}

// BytesRead returns total number of bytes read (popped)
func (bs *ByteStream) BytesRead() uint64 {
	return bs.bytesRead
}

// SetError marks the stream as having encountered an error
func (bs *ByteStream) SetError(err error) {
	bs.err = err
}

// Error returns the error state of the stream
func (bs *ByteStream) Error() error {
	return bs.err
}

// Ensure ByteStream implements io.Reader and io.Writer
var _ io.Reader = (*ByteStream)(nil)
var _ io.Writer = (*ByteStream)(nil)
