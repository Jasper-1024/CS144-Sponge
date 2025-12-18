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
func (sr *StreamReassembler) PushSubstring(data []byte, index uint64, eof bool) {
	// set eof index, only accept first eof
	if eof && !sr.eofReceived {
		sr.eofIndex = index + uint64(len(data))
		// Special case: FIN without data beyond current assembled position
		// This indicates FIN marks a future position where stream should end
		if len(data) == 0 && index > sr.assembled {
			sr.eofIndex = index + 1
		}
		sr.eofReceived = true
	}

	// check if can EndInput immediately
	if sr.eofReceived && sr.assembled >= sr.eofIndex {
		sr.output.EndInput()
		if len(data) == 0 {
			return
		}
	}

	// no data
	if len(data) <= 0 {
		return
	}
	// segment start beyond capacity
	if index >= sr.assembled+uint64(sr.capacity) {
		return
	}
	// already assembled
	if index+uint64(len(data)) <= sr.assembled {
		return
	}
	// segment start before assembled
	if index < sr.assembled {
		data = data[sr.assembled-index:]
		index = sr.assembled
	}
	// segment end beyond EOF
	if sr.eofReceived {
		if index >= sr.eofIndex {
			return // completely beyond EOF
		}
		if index+uint64(len(data)) > sr.eofIndex {
			data = data[:sr.eofIndex-index] // trim to EOF
		}
	}
	// segment end beyond capacity
	if index+uint64(len(data)) > sr.assembled+uint64(sr.capacity) {
		data = data[:sr.assembled+uint64(sr.capacity)-index]
	}

	// fast path
	if index == sr.assembled && sr.unassembled.Len() == 0 {
		n, err := sr.output.Write(data)
		if err != nil {
			sr.SetError(err)
			return
		}
		sr.assembled += uint64(n)
		if n < len(data) {
			sr.unassembled.Set(Substring{Index: sr.assembled, Data: data[n:]})
			sr.unassembledBytes += len(data) - n
		}
		if sr.eofReceived && sr.assembled >= sr.eofIndex {
			sr.output.EndInput()
		}
		return
	}

	dataIsFragmented := false
	unassembledBytes := 0

	// [assembled, index) range - check for overlapping segments before current data
	sr.unassembled.Ascend(Substring{Index: sr.assembled}, func(substring Substring) bool {
		if substring.Index >= index {
			return false // stop when we reach or pass the target index
		}
		segEnd := substring.Index + uint64(len(substring.Data))
		// no overlap
		if segEnd < index {
			return true
		}
		// data is fragmented (existing segment covers our data)
		if segEnd >= index+uint64(len(data)) {
			dataIsFragmented = true
			return false
		}
		// overlap, truncate data
		data = data[segEnd-index:]
		index = segEnd
		return false // break
	})
	if dataIsFragmented {
		return // data is fragmented, return
	}

	toDelete := []Substring{}
	// [index, index+len(data)) range - find overlapping segments to delete
	sr.unassembled.Ascend(Substring{Index: index}, func(substring Substring) bool {
		if substring.Index >= index+uint64(len(data)) {
			return false // stop when we pass the end of our data
		}
		segEnd := substring.Index + uint64(len(substring.Data))

		if segEnd <= index+uint64(len(data)) { // substring overlapped with data, del
			toDelete = append(toDelete, substring)
			return true
		}

		data = data[:substring.Index-index]
		return false
	})
	for _, substring := range toDelete {
		unassembledBytes -= len(substring.Data) // update unassembledBytes
		sr.unassembled.Delete(substring)
	}

	if len(data) == 0 { // data is empty, return
		return
	}
	sr.unassembled.Set(Substring{Index: index, Data: data}) // insert data
	unassembledBytes += len(data)

	// ordered write to output
	for {
		substring, ok := sr.unassembled.Get(Substring{Index: sr.assembled})
		if !ok {
			break // no data to write
		}
		if sr.output.RemainingCapacity() <= 0 {
			break // output is full, return
		}
		tempData := substring.Data

		n, err := sr.output.Write(tempData)
		if err != nil {
			sr.SetError(err)
			return
		}
		if n == 0 {
			break // no data to write
		}

		sr.assembled += uint64(n)
		unassembledBytes -= n

		sr.unassembled.Delete(substring)
		if n < len(tempData) {
			sr.unassembled.Set(Substring{Index: sr.assembled, Data: tempData[n:]})
			break
		}
		if sr.eofReceived && sr.assembled >= sr.eofIndex {
			sr.output.EndInput()
		}
	}

	sr.unassembledBytes += unassembledBytes
	if sr.eofReceived && sr.assembled >= sr.eofIndex {
		sr.output.EndInput()
	}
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
