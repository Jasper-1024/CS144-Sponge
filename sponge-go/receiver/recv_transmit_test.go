package receiver

import (
	"sponge-go/wrapping"
	"testing"
)

// TestRecvTransmit tests basic data transmission
// C++ Original: tests/recv_transmit.cc
func TestRecvTransmit(t *testing.T) {
	// Test 1: Single segment with data
	t.Run("single-segment", func(t *testing.T) {
		cap := 4000
		isn := uint32(0)
		h := NewHarness(t, "single-segment", cap)

		h.Execute((&SegmentArrives{}).WithSYN().WithSeqnoU32(isn).WithResult(SegmentResultOK))
		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 1).WithData("abcd").WithResult(SegmentResultOK))

		ackno := wrapping.NewWrappingInt32(isn + 5)
		h.Execute(&ExpectAckno{Expected: &ackno})
		h.Execute(&ExpectBytes{Expected: "abcd"})
		h.Execute(&ExpectUnassembledBytes{Expected: 0})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 4})
	})

	// Test 2: Multiple segments (first part)
	t.Run("multiple-segments-part1", func(t *testing.T) {
		cap := 4000
		isn := uint32(384678)
		h := NewHarness(t, "multiple-segments-part1", cap)

		h.Execute((&SegmentArrives{}).WithSYN().WithSeqnoU32(isn).WithResult(SegmentResultOK))
		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 1).WithData("abcd").WithResult(SegmentResultOK))

		ackno := wrapping.NewWrappingInt32(isn + 5)
		h.Execute(&ExpectAckno{Expected: &ackno})
		h.Execute(&ExpectUnassembledBytes{Expected: 0})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 4})
		h.Execute(&ExpectBytes{Expected: "abcd"})

		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 5).WithData("efgh").WithResult(SegmentResultOK))
		ackno2 := wrapping.NewWrappingInt32(isn + 9)
		h.Execute(&ExpectAckno{Expected: &ackno2})
		h.Execute(&ExpectUnassembledBytes{Expected: 0})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 8})
		h.Execute(&ExpectBytes{Expected: "efgh"})
	})

	// Test 3: Multiple segments (combined read)
	t.Run("multiple-segments-combined", func(t *testing.T) {
		cap := 4000
		isn := uint32(5)
		h := NewHarness(t, "multiple-segments-combined", cap)

		h.Execute((&SegmentArrives{}).WithSYN().WithSeqnoU32(isn).WithResult(SegmentResultOK))
		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 1).WithData("abcd").WithResult(SegmentResultOK))

		ackno := wrapping.NewWrappingInt32(isn + 5)
		h.Execute(&ExpectAckno{Expected: &ackno})
		h.Execute(&ExpectUnassembledBytes{Expected: 0})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 4})

		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 5).WithData("efgh").WithResult(SegmentResultOK))
		ackno2 := wrapping.NewWrappingInt32(isn + 9)
		h.Execute(&ExpectAckno{Expected: &ackno2})
		h.Execute(&ExpectUnassembledBytes{Expected: 0})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 8})
		h.Execute(&ExpectBytes{Expected: "abcdefgh"})
	})

	// Test 4: Many (arrive/read)s
	t.Run("many-arrive-read", func(t *testing.T) {
		cap := 4000
		maxBlockSize := uint32(10)
		nRounds := uint32(10000)
		isn := uint32(893472)
		bytesSent := uint64(0)

		h := NewHarness(t, "many-arrive-read", cap)
		h.Execute((&SegmentArrives{}).WithSYN().WithSeqnoU32(isn).WithResult(SegmentResultOK))

		for i := uint32(0); i < nRounds; i++ {
			var data []byte
			blockSize := uint32(1 + (i % maxBlockSize)) // Simplified random
			for j := uint32(0); j < blockSize; j++ {
				c := byte('a' + ((i + j) % 26))
				data = append(data, c)
			}

			ackno := wrapping.NewWrappingInt32(isn + uint32(bytesSent) + 1)
			h.Execute(&ExpectAckno{Expected: &ackno})
			h.Execute(&ExpectTotalAssembledBytes{Expected: uint64(bytesSent)})

			h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + uint32(bytesSent) + 1).WithData(string(data)).WithResult(SegmentResultOK))
			bytesSent += uint64(blockSize)

			h.Execute(&ExpectBytes{Expected: string(data)})
		}
	})

	// Test 5: Many arrives, one read
	t.Run("many-arrives-one-read", func(t *testing.T) {
		maxBlockSize := uint32(10)
		nRounds := uint32(100)
		isn := uint32(238)
		bytesSent := uint64(0)

		cap := int(maxBlockSize * nRounds)
		h := NewHarness(t, "many-arrives-one-read", cap)
		h.Execute((&SegmentArrives{}).WithSYN().WithSeqnoU32(isn).WithResult(SegmentResultOK))

		var allData []byte
		for i := uint32(0); i < nRounds; i++ {
			var data []byte
			blockSize := uint32(1 + (i % maxBlockSize))
			for j := uint32(0); j < blockSize; j++ {
				c := byte('a' + ((i + j) % 26))
				data = append(data, c)
				allData = append(allData, c)
			}

			ackno := wrapping.NewWrappingInt32(isn + uint32(bytesSent) + 1)
			h.Execute(&ExpectAckno{Expected: &ackno})
			h.Execute(&ExpectTotalAssembledBytes{Expected: uint64(bytesSent)})

			h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + uint32(bytesSent) + 1).WithData(string(data)).WithResult(SegmentResultOK))
			bytesSent += uint64(blockSize)
		}

		h.Execute(&ExpectBytes{Expected: string(allData)})
	})
}
