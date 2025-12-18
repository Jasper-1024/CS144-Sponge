package reassembler

import (
	"bytes"
	"math/rand"
	"testing"
)

// TestStreamReassemblerWin tests with overlapping segments (window test)
// C++ Original: tests/fsm_stream_reassembler_win.cc
func TestStreamReassemblerWin(t *testing.T) {
	// Test: Overlapping segments in random order
	t.Run("overlapping-segments", func(t *testing.T) {
		const nreps = 32
		const nsegs = 128
		const maxSegLen = 2048

		for repNo := 0; repNo < nreps; repNo++ {
			r := NewStreamReassembler(nsegs * maxSegLen)

			// Generate random segments with overlaps
			type segment struct {
				offset uint64
				size   uint64
			}
			var seqSize []segment
			var offset uint64 = 0

			for i := 0; i < nsegs; i++ {
				size := uint64(1 + rand.Intn(maxSegLen-1))
				var offs uint64
				if offset > 0 {
					offs = uint64(rand.Intn(int(offset) + 1))
					if offs > 1023 {
						offs = 1023
					}
					if offs > offset {
						offs = offset
					}
				}
				seqSize = append(seqSize, segment{offset - offs, size + offs})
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
				t.Errorf("test 2 - number of RX bytes is incorrect: got %d, expected %d",
					r.StreamOut().BytesWritten(), offset)
			}
			if !bytes.Equal(result, data) {
				t.Errorf("test 2 - content of RX bytes is incorrect")
			}
		}
	})
}
