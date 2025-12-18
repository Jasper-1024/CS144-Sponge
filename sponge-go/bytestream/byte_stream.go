package bytestream

import "io"

// ByteStream is a reliable, in-order byte stream with bounded capacity.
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
func (bs *ByteStream) Write(data []byte) (int, error) {
	if bs.inputEnded {
		return 0, io.EOF
	}

	available := bs.capacity - bs.size
	n := min(len(data), available)
	if n == 0 {
		return 0, nil
	}

	// Write data (may wrap around)
	if bs.writePos+n <= bs.capacity {
		// Single contiguous write
		copy(bs.buffer[bs.writePos:], data[:n])
		bs.writePos += n
		if bs.writePos == bs.capacity {
			bs.writePos = 0
		}
	} else {
		// Two-part write (wraps around)
		firstPart := bs.capacity - bs.writePos
		copy(bs.buffer[bs.writePos:], data[:firstPart])
		copy(bs.buffer[0:], data[firstPart:n])
		bs.writePos = n - firstPart
	}

	bs.size += n
	bs.bytesWritten += uint64(n)

	return n, nil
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
func (bs *ByteStream) Peek(n int) ([]byte, error) {
	readLen := min(n, bs.size)
	if readLen == 0 {
		return nil, nil
	}

	// Check if data is contiguous (common case: zero-copy)
	if bs.readPos+readLen <= bs.capacity {
		// Data is contiguous, return slice reference (zero-copy!)
		return bs.buffer[bs.readPos : bs.readPos+readLen], nil
	}

	// Rare case: data wraps around, must copy to temporary buffer
	result := make([]byte, readLen)
	firstPart := bs.capacity - bs.readPos
	copy(result, bs.buffer[bs.readPos:])
	copy(result[firstPart:], bs.buffer[:readLen-firstPart])
	return result, nil
}

// Pop removes n bytes from the buffer
func (bs *ByteStream) Pop(n int) error {
	readLen := min(n, bs.size)
	if readLen == 0 {
		return nil
	}

	bs.readPos += readLen
	if bs.readPos >= bs.capacity {
		bs.readPos -= bs.capacity
	}
	bs.size -= readLen
	bs.bytesRead += uint64(readLen)

	return nil
}

// Read reads data from the stream and removes it.
// Implements io.Reader interface.
func (bs *ByteStream) Read(p []byte) (int, error) {
	if bs.size == 0 {
		if bs.inputEnded {
			return 0, io.EOF
		}
		return 0, nil
	}

	readLen := min(len(p), bs.size)

	// Read data (may wrap around)
	if bs.readPos+readLen <= bs.capacity {
		// Single contiguous read
		n := copy(p, bs.buffer[bs.readPos:bs.readPos+readLen])
		bs.readPos += n
		if bs.readPos == bs.capacity {
			bs.readPos = 0
		}
		bs.size -= n
		bs.bytesRead += uint64(n)
		return n, nil
	}

	// Two-part read (wraps around)
	firstPart := bs.capacity - bs.readPos
	n := copy(p, bs.buffer[bs.readPos:])
	n += copy(p[firstPart:], bs.buffer[:readLen-firstPart])
	bs.readPos = readLen - firstPart
	bs.size -= n
	bs.bytesRead += uint64(n)
	return n, nil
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
