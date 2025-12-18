package receiver

import (
	"sponge-go/wrapping"
	"testing"
)

// TestRecvReorder tests handling of out-of-order segments
// C++ Original: tests/recv_reorder.cc
func TestRecvReorder(t *testing.T) {
	// Test 1: An in-window, but later segment
	t.Run("later-segment", func(t *testing.T) {
		cap := 2358
		h := NewHarness(t, "later-segment", cap)

		isn := uint32(0) // Will be set randomly in C++, but we use 0 for simplicity
		h.Execute((&SegmentArrives{}).WithSYN().WithSeqnoU32(isn).WithResult(SegmentResultOK))
		ackno1 := wrapping.NewWrappingInt32(isn + 1)
		h.Execute(&ExpectAckno{Expected: &ackno1})

		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 10).WithData("abcd").WithResult(SegmentResultOK))
		h.Execute(&ExpectAckno{Expected: &ackno1})
		h.Execute(&ExpectBytes{Expected: ""})
		h.Execute(&ExpectUnassembledBytes{Expected: 4})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 0})
	})

	// Test 2: An in-window, but later segment, then the hole is filled
	t.Run("later-segment-then-fill", func(t *testing.T) {
		cap := 2358
		h := NewHarness(t, "later-segment-then-fill", cap)

		isn := uint32(0)
		h.Execute((&SegmentArrives{}).WithSYN().WithSeqnoU32(isn).WithResult(SegmentResultOK))
		ackno1 := wrapping.NewWrappingInt32(isn + 1)
		h.Execute(&ExpectAckno{Expected: &ackno1})

		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 5).WithData("efgh").WithResult(SegmentResultOK))
		h.Execute(&ExpectAckno{Expected: &ackno1})
		h.Execute(&ExpectBytes{Expected: ""})
		h.Execute(&ExpectUnassembledBytes{Expected: 4})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 0})

		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 1).WithData("abcd").WithResult(SegmentResultOK))
		ackno2 := wrapping.NewWrappingInt32(isn + 9)
		h.Execute(&ExpectAckno{Expected: &ackno2})
		h.Execute(&ExpectBytes{Expected: "abcdefgh"})
		h.Execute(&ExpectUnassembledBytes{Expected: 0})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 8})
	})

	// Test 3: An in-window, but later segment, then the hole is filled, bit by bit
	t.Run("later-segment-then-fill-bit-by-bit", func(t *testing.T) {
		cap := 2358
		h := NewHarness(t, "later-segment-then-fill-bit-by-bit", cap)

		isn := uint32(0)
		h.Execute((&SegmentArrives{}).WithSYN().WithSeqnoU32(isn).WithResult(SegmentResultOK))
		ackno1 := wrapping.NewWrappingInt32(isn + 1)
		h.Execute(&ExpectAckno{Expected: &ackno1})

		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 5).WithData("efgh").WithResult(SegmentResultOK))
		h.Execute(&ExpectAckno{Expected: &ackno1})
		h.Execute(&ExpectBytes{Expected: ""})
		h.Execute(&ExpectUnassembledBytes{Expected: 4})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 0})

		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 1).WithData("ab").WithResult(SegmentResultOK))
		ackno2 := wrapping.NewWrappingInt32(isn + 3)
		h.Execute(&ExpectAckno{Expected: &ackno2})
		h.Execute(&ExpectBytes{Expected: "ab"})
		h.Execute(&ExpectUnassembledBytes{Expected: 4})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 2})

		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 3).WithData("cd").WithResult(SegmentResultOK))
		ackno3 := wrapping.NewWrappingInt32(isn + 9)
		h.Execute(&ExpectAckno{Expected: &ackno3})
		h.Execute(&ExpectBytes{Expected: "cdefgh"})
		h.Execute(&ExpectUnassembledBytes{Expected: 0})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 8})
	})

	// Test 4: Many gaps, then filled bit by bit
	t.Run("many-gaps-then-fill", func(t *testing.T) {
		cap := 2358
		h := NewHarness(t, "many-gaps-then-fill", cap)

		isn := uint32(0)
		h.Execute((&SegmentArrives{}).WithSYN().WithSeqnoU32(isn).WithResult(SegmentResultOK))
		ackno1 := wrapping.NewWrappingInt32(isn + 1)
		h.Execute(&ExpectAckno{Expected: &ackno1})

		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 5).WithData("e").WithResult(SegmentResultOK))
		h.Execute(&ExpectAckno{Expected: &ackno1})
		h.Execute(&ExpectBytes{Expected: ""})
		h.Execute(&ExpectUnassembledBytes{Expected: 1})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 0})

		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 7).WithData("g").WithResult(SegmentResultOK))
		h.Execute(&ExpectAckno{Expected: &ackno1})
		h.Execute(&ExpectBytes{Expected: ""})
		h.Execute(&ExpectUnassembledBytes{Expected: 2})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 0})

		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 3).WithData("c").WithResult(SegmentResultOK))
		h.Execute(&ExpectAckno{Expected: &ackno1})
		h.Execute(&ExpectBytes{Expected: ""})
		h.Execute(&ExpectUnassembledBytes{Expected: 3})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 0})

		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 1).WithData("ab").WithResult(SegmentResultOK))
		ackno2 := wrapping.NewWrappingInt32(isn + 4)
		h.Execute(&ExpectAckno{Expected: &ackno2})
		h.Execute(&ExpectBytes{Expected: "abc"})
		h.Execute(&ExpectUnassembledBytes{Expected: 2})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 3})

		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 6).WithData("f").WithResult(SegmentResultOK))
		h.Execute(&ExpectUnassembledBytes{Expected: 3})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 3})
		h.Execute(&ExpectBytes{Expected: ""})

		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 4).WithData("d").WithResult(SegmentResultOK))
		h.Execute(&ExpectUnassembledBytes{Expected: 0})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 7})
		h.Execute(&ExpectBytes{Expected: "defg"})
	})

	// Test 5: Many gaps, then subsumed
	t.Run("many-gaps-then-subsume", func(t *testing.T) {
		cap := 2358
		h := NewHarness(t, "many-gaps-then-subsume", cap)

		isn := uint32(0)
		h.Execute((&SegmentArrives{}).WithSYN().WithSeqnoU32(isn).WithResult(SegmentResultOK))
		ackno1 := wrapping.NewWrappingInt32(isn + 1)
		h.Execute(&ExpectAckno{Expected: &ackno1})

		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 5).WithData("e").WithResult(SegmentResultOK))
		h.Execute(&ExpectAckno{Expected: &ackno1})
		h.Execute(&ExpectBytes{Expected: ""})
		h.Execute(&ExpectUnassembledBytes{Expected: 1})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 0})

		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 7).WithData("g").WithResult(SegmentResultOK))
		h.Execute(&ExpectAckno{Expected: &ackno1})
		h.Execute(&ExpectBytes{Expected: ""})
		h.Execute(&ExpectUnassembledBytes{Expected: 2})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 0})

		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 3).WithData("c").WithResult(SegmentResultOK))
		h.Execute(&ExpectAckno{Expected: &ackno1})
		h.Execute(&ExpectBytes{Expected: ""})
		h.Execute(&ExpectUnassembledBytes{Expected: 3})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 0})

		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 1).WithData("abcdefgh").WithResult(SegmentResultOK))
		ackno2 := wrapping.NewWrappingInt32(isn + 9)
		h.Execute(&ExpectAckno{Expected: &ackno2})
		h.Execute(&ExpectBytes{Expected: "abcdefgh"})
		h.Execute(&ExpectUnassembledBytes{Expected: 0})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 8})
	})
}
