package receiver

import (
	"sponge-go/wrapping"
	"testing"
)

// TestRecvWindow tests window size handling
// C++ Original: tests/recv_window.cc
func TestRecvWindow(t *testing.T) {
	// Test 1: Window size decreases appropriately
	t.Run("window-decreases", func(t *testing.T) {
		cap := 4000
		isn := uint32(23452)
		h := NewHarness(t, "window-decreases", cap)

		h.Execute((&SegmentArrives{}).WithSYN().WithSeqnoU32(isn).WithResult(SegmentResultOK))
		ackno1 := wrapping.NewWrappingInt32(isn + 1)
		h.Execute(&ExpectAckno{Expected: &ackno1})
		h.Execute(&ExpectWindow{Expected: cap})

		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 1).WithData("abcd").WithResult(SegmentResultOK))
		ackno2 := wrapping.NewWrappingInt32(isn + 5)
		h.Execute(&ExpectAckno{Expected: &ackno2})
		h.Execute(&ExpectWindow{Expected: cap - 4})

		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 9).WithData("ijkl").WithResult(SegmentResultOK))
		h.Execute(&ExpectAckno{Expected: &ackno2})
		h.Execute(&ExpectWindow{Expected: cap - 4})

		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 5).WithData("efgh").WithResult(SegmentResultOK))
		ackno3 := wrapping.NewWrappingInt32(isn + 13)
		h.Execute(&ExpectAckno{Expected: &ackno3})
		h.Execute(&ExpectWindow{Expected: cap - 12})
	})

	// Test 2: Window size expands upon read
	t.Run("window-expands-on-read", func(t *testing.T) {
		cap := 4000
		isn := uint32(23452)
		h := NewHarness(t, "window-expands-on-read", cap)

		h.Execute((&SegmentArrives{}).WithSYN().WithSeqnoU32(isn).WithResult(SegmentResultOK))
		ackno1 := wrapping.NewWrappingInt32(isn + 1)
		h.Execute(&ExpectAckno{Expected: &ackno1})
		h.Execute(&ExpectWindow{Expected: cap})

		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 1).WithData("abcd").WithResult(SegmentResultOK))
		ackno2 := wrapping.NewWrappingInt32(isn + 5)
		h.Execute(&ExpectAckno{Expected: &ackno2})
		h.Execute(&ExpectWindow{Expected: cap - 4})

		h.Execute(&ExpectBytes{Expected: "abcd"})
		h.Execute(&ExpectAckno{Expected: &ackno2})
		h.Execute(&ExpectWindow{Expected: cap})
	})

	// Test 3: Almost-high-seqno segment is accepted
	t.Run("almost-high-seqno-accepted", func(t *testing.T) {
		cap := 2
		isn := uint32(23452)
		h := NewHarness(t, "almost-high-seqno-accepted", cap)

		h.Execute((&SegmentArrives{}).WithSYN().WithSeqnoU32(isn).WithResult(SegmentResultOK))
		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 2).WithData("bc").WithResult(SegmentResultOK))
		h.Execute(&ExpectTotalAssembledBytes{Expected: 0})

		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 1).WithData("a").WithResult(SegmentResultOK))
		ackno := wrapping.NewWrappingInt32(isn + 3)
		h.Execute(&ExpectAckno{Expected: &ackno})
		h.Execute(&ExpectWindow{Expected: 0})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 2})
		h.Execute(&ExpectBytes{Expected: "ab"})
		h.Execute(&ExpectWindow{Expected: 2})
	})

	// Test 4: Almost-low-seqno segment is accepted
	t.Run("almost-low-seqno-accepted", func(t *testing.T) {
		cap := 4
		isn := uint32(294058)
		h := NewHarness(t, "almost-low-seqno-accepted", cap)

		h.Execute((&SegmentArrives{}).WithSYN().WithSeqnoU32(isn).WithResult(SegmentResultOK))
		h.Execute((&SegmentArrives{}).WithData("ab").WithSeqnoU32(isn + 1).WithResult(SegmentResultOK))
		h.Execute(&ExpectTotalAssembledBytes{Expected: 2})
		h.Execute(&ExpectWindow{Expected: cap - 2})

		h.Execute((&SegmentArrives{}).WithData("abc").WithSeqnoU32(isn + 1).WithResult(SegmentResultOK))
		h.Execute(&ExpectTotalAssembledBytes{Expected: 3})
		h.Execute(&ExpectWindow{Expected: cap - 3})
	})

	// Test 5: Segment overflowing window on left side
	t.Run("segment-overflow-left", func(t *testing.T) {
		cap := 4
		isn := uint32(23452)
		h := NewHarness(t, "segment-overflow-left", cap)

		h.Execute((&SegmentArrives{}).WithSYN().WithSeqnoU32(isn).WithResult(SegmentResultOK))
		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 1).WithData("ab").WithResult(SegmentResultOK))
		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 3).WithData("cdef").WithResult(SegmentResultOK))
	})

	// Test 6: Segment matching window
	t.Run("segment-matches-window", func(t *testing.T) {
		cap := 4
		isn := uint32(23452)
		h := NewHarness(t, "segment-matches-window", cap)

		h.Execute((&SegmentArrives{}).WithSYN().WithSeqnoU32(isn).WithResult(SegmentResultOK))
		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 1).WithData("ab").WithResult(SegmentResultOK))
		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 3).WithData("cd").WithResult(SegmentResultOK))
	})

	// Test 7: Byte with invalid stream index should be ignored (credit: Jared Wasserman)
	t.Run("invalid-index-ignored", func(t *testing.T) {
		cap := 4
		isn := uint32(23452)
		h := NewHarness(t, "invalid-index-ignored", cap)

		h.Execute((&SegmentArrives{}).WithSYN().WithSeqnoU32(isn).WithResult(SegmentResultOK))
		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn).WithData("a").WithResult(SegmentResultOK))
		h.Execute(&ExpectTotalAssembledBytes{Expected: 0})
	})
}
