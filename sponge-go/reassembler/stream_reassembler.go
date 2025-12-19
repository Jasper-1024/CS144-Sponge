package reassembler

import (
	"sponge-go/bytestream"

	"github.com/tidwall/btree"
)

type Substring struct {
	Index uint64
	Data  []byte
}

// substringLess is the comparison function for Substring
func substringLess(a, b Substring) bool {
	return a.Index < b.Index
}

// StreamReassembler reassembles a series of excerpts from a byte stream
// (possibly out of order, possibly overlapping) into an in-order byte stream.
type StreamReassembler struct {
	output   *bytestream.ByteStream // The reassembled in-order byte stream
	capacity int                    // The maximum number of bytes (both reassembled and unassembled)

	unassembled *btree.BTreeG[Substring] // all unassembled substrings (generic btree)

	unassembledBytes int    // the number of bytes in the substrings stored but not yet reassembled
	assembled        uint64 // the next index to be assembled
	eofIndex         uint64 // the index of the last byte of the entire stream
	eofReceived      bool   // whether the eof has been received

	err error // Error state flag (corresponds to C++ error handling)
}

// NewStreamReassembler creates a new StreamReassembler with given capacity.
// The capacity limits both the bytes that have been reassembled,
// and those that have not yet been reassembled.
func NewStreamReassembler(capacity int) *StreamReassembler {
	return &StreamReassembler{
		output:      bytestream.NewByteStream(capacity),
		capacity:    capacity,
		unassembled: btree.NewBTreeG(substringLess),
	}
}

// PushSubstring receives a substring and writes any newly contiguous bytes into the stream.
// The StreamReassembler will stay within the memory limits of the capacity.
// Bytes that would exceed the capacity are silently discarded.
//
// If writing to the output stream fails, the error will be captured and can be
// retrieved via the Error() method.
//
// Parameters:
//   - data: the substring
//   - index: indicates the index (place in sequence) of the first byte in data
//   - eof: the last byte of data will be the last byte in the entire stream
//
// TODO: Your code here
//
// Key requirements:
// 1. Handle EOF:
//   - If eof is true and not already received, record eofIndex = index + len(data)
//   - If assembled >= eofIndex, call output.EndInput()
//
// 2. Validate and trim data:
//   - Discard if data is empty
//   - Discard if segment starts beyond capacity (index >= assembled + capacity)
//   - Discard if already assembled (index + len(data) <= assembled)
//   - Trim data that starts before assembled position
//   - Trim data that extends beyond capacity
//   - Trim data that extends beyond EOF
//
// 3. Fast path: if index == assembled and no unassembled data:
//   - Write directly to output
//   - Update assembled position
//   - Store any overflow in unassembled
//
// 4. Handle overlapping segments:
//   - Check for segments before current data that overlap
//   - Remove segments that are completely covered by new data
//   - Merge/trim as needed
//
// 5. Write contiguous data to output:
//   - While there's a segment at assembled position
//   - Write to output and update assembled
//   - Check for EOF condition
func (sr *StreamReassembler) PushSubstring(data []byte, index uint64, eof bool) {
	panic("not implemented")
}

// UnassembledBytes returns the number of bytes in the substrings stored
// but not yet reassembled.
//
// If the byte at a particular index has been pushed more than once, it
// should only be counted once for the purpose of this function.
func (sr *StreamReassembler) UnassembledBytes() int {
	return sr.unassembledBytes
}

// Empty returns true if no substrings are waiting to be assembled
// (other than the output stream).
func (sr *StreamReassembler) Empty() bool {
	return sr.UnassembledBytes() == 0
}

// StreamOut returns the reassembled byte stream (for reading)
func (sr *StreamReassembler) StreamOut() *bytestream.ByteStream {
	return sr.output
}

// SetError marks the reassembler as having encountered an error.
// This will also set the error on the underlying ByteStream.
func (sr *StreamReassembler) SetError(err error) {
	sr.err = err
	if sr.output != nil {
		sr.output.SetError(err)
	}
}

// Error returns the error state of the reassembler.
// This checks both the reassembler's error and the underlying ByteStream's error.
func (sr *StreamReassembler) Error() error {
	if sr.err != nil {
		return sr.err
	}
	if sr.output != nil {
		return sr.output.Error()
	}
	return nil
}
