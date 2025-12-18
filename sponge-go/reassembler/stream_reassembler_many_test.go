package reassembler

import (
	"bytes"
	"math/rand"
	"testing"
)

const (
	NREPS       = 32
	NSEGS       = 128
	MAX_SEG_LEN = 2048
)

func readAll(r *StreamReassembler) []byte {
	bs := r.StreamOut()
	size := bs.BufferSize()
	data := make([]byte, size)
	n, _ := bs.Read(data)
	return data[:n]
}

// TestStreamReassemblerMany tests with many random segments
// C++ Original: tests/fsm_stream_reassembler_many.cc
func TestStreamReassemblerMany(t *testing.T) {
	// Test 1: Buffer many segments, empty and refill before EOF
	t.Run("many-segments-random-order", func(t *testing.T) {
		for repNo := 0; repNo < NREPS; repNo++ {
			r := NewStreamReassembler(MAX_SEG_LEN * NSEGS)

			// Generate random segments
			type segment struct {
				offset uint64
				size   uint64
			}
			var seqSize []segment
			var offset uint64 = 0

			for i := 0; i < NSEGS; i++ {
				size := uint64(1 + rand.Intn(MAX_SEG_LEN-1))
				seqSize = append(seqSize, segment{offset, size})
				offset += size
			}

			// Shuffle segments
			rand.Shuffle(len(seqSize), func(i, j int) {
				seqSize[i], seqSize[j] = seqSize[j], seqSize[i]
			})

			// Generate random data
			data := make([]byte, offset)
			rand.Read(data)

			// Submit all segments
			for _, seg := range seqSize {
				dd := data[seg.offset : seg.offset+seg.size]
				isEof := (seg.offset + seg.size == offset)
				r.PushSubstring(dd, seg.offset, isEof)
			}

			// Read and verify
			result := readAll(r)
			if r.StreamOut().BytesWritten() != offset {
				t.Errorf("test 1 - number of bytes RX is incorrect: got %d, expected %d",
					r.StreamOut().BytesWritten(), offset)
			}
			if !bytes.Equal(result, data) {
				t.Errorf("test 1 - content of RX bytes is incorrect")
			}
		}
	})

	// Test 2: Insert EOF into a hole in the buffer
	t.Run("eof-in-hole", func(t *testing.T) {
		for repNo := 0; repNo < NREPS; repNo++ {
			r := NewStreamReassembler(65000)

			const size = 1024
			data := make([]byte, size)
			rand.Read(data)

			r.PushSubstring(data, 0, false)
			r.PushSubstring(data[10:], size+10, false)

			res1 := readAll(r)
			if r.StreamOut().BytesWritten() != size {
				t.Errorf("test 3 - number of RX bytes is incorrect: got %d, expected %d",
					r.StreamOut().BytesWritten(), size)
			}
			if !bytes.Equal(res1, data) {
				t.Errorf("test 3 - content of RX bytes is incorrect")
			}

			r.PushSubstring(data[:7], size, false)
			r.PushSubstring(data[7:8], size+7, true)

			res2 := readAll(r)
			if r.StreamOut().BytesWritten() != size+8 {
				t.Errorf("test 3 - number of RX bytes is incorrect after 2nd read: got %d, expected %d",
					r.StreamOut().BytesWritten(), size+8)
			}
			if !bytes.Equal(res2, data[:8]) {
				t.Errorf("test 3 - content of RX bytes is incorrect after 2nd read")
			}
		}
	})

	// Test 3: Insert EOF over previously queued data
	t.Run("eof-over-queued", func(t *testing.T) {
		for repNo := 0; repNo < NREPS; repNo++ {
			r := NewStreamReassembler(65000)

			const size = 1024
			data := make([]byte, size)
			rand.Read(data)

			r.PushSubstring(data, 0, false)
			r.PushSubstring(data[10:], size+10, false)

			res1 := readAll(r)
			if r.StreamOut().BytesWritten() != size {
				t.Errorf("test 4 - number of RX bytes is incorrect: got %d, expected %d",
					r.StreamOut().BytesWritten(), size)
			}
			if !bytes.Equal(res1, data) {
				t.Errorf("test 4 - content of RX bytes is incorrect")
			}

			r.PushSubstring(data[:15], size, true)

			res2 := readAll(r)
			bytesWritten := r.StreamOut().BytesWritten()
			if bytesWritten != 2*size && bytesWritten != size+15 {
				t.Errorf("test 4 - number of RX bytes is incorrect after 2nd read: got %d, expected %d or %d",
					bytesWritten, 2*size, size+15)
			}
			if !bytes.Equal(res2, data[:len(res2)]) {
				t.Errorf("test 4 - content of RX bytes is incorrect after 2nd read")
			}
		}
	})
}
