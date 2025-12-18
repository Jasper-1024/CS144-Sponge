package receiver

import (
	"sponge-go/tcp"
	"sponge-go/wrapping"
	"testing"
)

// TestRecvSpecial tests special/edge cases
// C++ Original: tests/recv_special.cc
func TestRecvSpecial(t *testing.T) {
	// Test 1: segment before SYN
	t.Run("segment-before-syn", func(t *testing.T) {
		cap := 4000
		h := NewHarness(t, "segment-before-syn", cap)

		isn := uint32(0)
		h.Execute(&ExpectState{Expected: tcp.TCPReceiverStateSummaryListen})
		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 1).WithData("hello").WithResult(SegmentResultNotSYN))
		h.Execute(&ExpectState{Expected: tcp.TCPReceiverStateSummaryListen})
		h.Execute(&ExpectUnassembledBytes{Expected: 0})
		h.Execute(&ExpectBytes{Expected: ""})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 0})

		h.Execute((&SegmentArrives{}).WithSYN().WithSeqnoU32(isn).WithResult(SegmentResultOK))
		h.Execute(&ExpectState{Expected: tcp.TCPReceiverStateSummarySynRecv})
		ackno := wrapping.NewWrappingInt32(isn + 1)
		h.Execute(&ExpectAckno{Expected: &ackno})
	})

	// Test 2: segment with SYN + data
	t.Run("syn-with-data", func(t *testing.T) {
		cap := 4000
		h := NewHarness(t, "syn-with-data", cap)

		isn := uint32(0)
		h.Execute(&ExpectState{Expected: tcp.TCPReceiverStateSummaryListen})
		h.Execute((&SegmentArrives{}).WithSYN().WithSeqnoU32(isn).WithData("Hello, CS144!").WithResult(SegmentResultOK))
		h.Execute(&ExpectState{Expected: tcp.TCPReceiverStateSummarySynRecv})
		ackno := wrapping.NewWrappingInt32(isn + 14)
		h.Execute(&ExpectAckno{Expected: &ackno})
		h.Execute(&ExpectUnassembledBytes{Expected: 0})
		h.Execute(&ExpectBytes{Expected: "Hello, CS144!"})
	})

	// Test 3: empty segment
	t.Run("empty-segment", func(t *testing.T) {
		cap := 4000
		h := NewHarness(t, "empty-segment", cap)

		isn := uint32(0)
		h.Execute(&ExpectState{Expected: tcp.TCPReceiverStateSummaryListen})
		h.Execute((&SegmentArrives{}).WithSYN().WithSeqnoU32(isn).WithResult(SegmentResultOK))
		h.Execute(&ExpectState{Expected: tcp.TCPReceiverStateSummarySynRecv})
		ackno := wrapping.NewWrappingInt32(isn + 1)
		h.Execute(&ExpectAckno{Expected: &ackno})
		h.Execute(&ExpectUnassembledBytes{Expected: 0})

		h.Execute((&SegmentArrives{}).WithSYN().WithSeqnoU32(isn + 1).WithResult(SegmentResultOK))
		h.Execute(&ExpectUnassembledBytes{Expected: 0})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 0})
		h.Execute(&ExpectInputNotEnded{})

		h.Execute((&SegmentArrives{}).WithSYN().WithSeqnoU32(isn + 5).WithResult(SegmentResultOK))
		h.Execute(&ExpectUnassembledBytes{Expected: 0})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 0})
		h.Execute(&ExpectInputNotEnded{})
	})

	// Test 4: segment with null byte
	t.Run("segment-with-null", func(t *testing.T) {
		cap := 4000
		h := NewHarness(t, "segment-with-null", cap)

		isn := uint32(0)
		text := "Here's a null byte:\x00and it's gone."

		h.Execute(&ExpectState{Expected: tcp.TCPReceiverStateSummaryListen})
		h.Execute((&SegmentArrives{}).WithSYN().WithSeqnoU32(isn).WithResult(SegmentResultOK))
		h.Execute(&ExpectState{Expected: tcp.TCPReceiverStateSummarySynRecv})
		h.Execute(&ExpectUnassembledBytes{Expected: 0})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 0})

		h.Execute((&SegmentArrives{}).WithSeqnoU32(isn + 1).WithData(text).WithResult(SegmentResultOK))
		h.Execute(&ExpectBytes{Expected: text})
		ackno := wrapping.NewWrappingInt32(isn + 35)
		h.Execute(&ExpectAckno{Expected: &ackno})
		h.Execute(&ExpectInputNotEnded{})
	})

	// Test 5: segment with data + FIN
	t.Run("data-with-fin", func(t *testing.T) {
		cap := 4000
		h := NewHarness(t, "data-with-fin", cap)

		isn := uint32(0)
		h.Execute(&ExpectState{Expected: tcp.TCPReceiverStateSummaryListen})
		h.Execute((&SegmentArrives{}).WithSYN().WithSeqnoU32(isn).WithResult(SegmentResultOK))
		h.Execute(&ExpectState{Expected: tcp.TCPReceiverStateSummarySynRecv})

		h.Execute((&SegmentArrives{}).WithFIN().WithData("Goodbye, CS144!").WithSeqnoU32(isn + 1).WithResult(SegmentResultOK))
		h.Execute(&ExpectState{Expected: tcp.TCPReceiverStateSummaryFinRecv})
		h.Execute(&ExpectBytes{Expected: "Goodbye, CS144!"})
		ackno := wrapping.NewWrappingInt32(isn + 17)
		h.Execute(&ExpectAckno{Expected: &ackno})
		h.Execute(&ExpectEof{})
	})

	// Test 6: segment with FIN (but can't be assembled yet)
	t.Run("fin-not-assembled", func(t *testing.T) {
		cap := 4000
		h := NewHarness(t, "fin-not-assembled", cap)

		isn := uint32(0)
		h.Execute(&ExpectState{Expected: tcp.TCPReceiverStateSummaryListen})
		h.Execute((&SegmentArrives{}).WithSYN().WithSeqnoU32(isn).WithResult(SegmentResultOK))
		h.Execute(&ExpectState{Expected: tcp.TCPReceiverStateSummarySynRecv})

		h.Execute((&SegmentArrives{}).WithFIN().WithData("oodbye, CS144!").WithSeqnoU32(isn + 2).WithResult(SegmentResultOK))
		h.Execute(&ExpectState{Expected: tcp.TCPReceiverStateSummarySynRecv})
		h.Execute(&ExpectBytes{Expected: ""})
		ackno1 := wrapping.NewWrappingInt32(isn + 1)
		h.Execute(&ExpectAckno{Expected: &ackno1})
		h.Execute(&ExpectInputNotEnded{})

		h.Execute((&SegmentArrives{}).WithData("G").WithSeqnoU32(isn + 1).WithResult(SegmentResultOK))
		h.Execute(&ExpectState{Expected: tcp.TCPReceiverStateSummaryFinRecv})
		h.Execute(&ExpectBytes{Expected: "Goodbye, CS144!"})
		ackno2 := wrapping.NewWrappingInt32(isn + 17)
		h.Execute(&ExpectAckno{Expected: &ackno2})
		h.Execute(&ExpectEof{})
	})

	// Test 7: segment with SYN + data + FIN
	t.Run("syn-data-fin", func(t *testing.T) {
		cap := 4000
		h := NewHarness(t, "syn-data-fin", cap)

		isn := uint32(0)
		h.Execute(&ExpectState{Expected: tcp.TCPReceiverStateSummaryListen})
		h.Execute((&SegmentArrives{}).WithSYN().WithSeqnoU32(isn).WithData("Hello and goodbye, CS144!").WithFIN().WithResult(SegmentResultOK))
		h.Execute(&ExpectState{Expected: tcp.TCPReceiverStateSummaryFinRecv})
		ackno := wrapping.NewWrappingInt32(isn + 27)
		h.Execute(&ExpectAckno{Expected: &ackno})
		h.Execute(&ExpectUnassembledBytes{Expected: 0})
		h.Execute(&ExpectBytes{Expected: "Hello and goodbye, CS144!"})
		h.Execute(&ExpectEof{})
	})
}
