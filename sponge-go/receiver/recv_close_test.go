package receiver

import (
	"sponge-go/tcp"
	"sponge-go/wrapping"
	"testing"
)

// TestRecvClose tests connection closing with FIN
// C++ Original: tests/recv_close.cc
func TestRecvClose(t *testing.T) {
	// Test 1: FIN received
	t.Run("fin-received", func(t *testing.T) {
		cap := 4000
		h := NewHarness(t, "fin-received", cap)

		isn := uint32(0) // Random in C++
		h.Execute(&ExpectState{Expected: tcp.TCPReceiverStateSummaryListen})
		h.Execute((&SegmentArrives{}).WithSYN().WithSeqnoU32(isn).WithResult(SegmentResultOK))
		h.Execute(&ExpectState{Expected: tcp.TCPReceiverStateSummarySynRecv})
		h.Execute((&SegmentArrives{}).WithFIN().WithSeqnoU32(isn + 1).WithResult(SegmentResultOK))

		ackno := wrapping.NewWrappingInt32(isn + 2)
		h.Execute(&ExpectAckno{Expected: &ackno})
		h.Execute(&ExpectUnassembledBytes{Expected: 0})
		h.Execute(&ExpectBytes{Expected: ""})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 0})
		h.Execute(&ExpectState{Expected: tcp.TCPReceiverStateSummaryFinRecv})
	})

	// Test 2: FIN with data
	t.Run("fin-with-data", func(t *testing.T) {
		cap := 4000
		h := NewHarness(t, "fin-with-data", cap)

		isn := uint32(0)
		h.Execute(&ExpectState{Expected: tcp.TCPReceiverStateSummaryListen})
		h.Execute((&SegmentArrives{}).WithSYN().WithSeqnoU32(isn).WithResult(SegmentResultOK))
		h.Execute(&ExpectState{Expected: tcp.TCPReceiverStateSummarySynRecv})
		h.Execute((&SegmentArrives{}).WithFIN().WithSeqnoU32(isn + 1).WithData("a").WithResult(SegmentResultOK))

		h.Execute(&ExpectState{Expected: tcp.TCPReceiverStateSummaryFinRecv})
		ackno := wrapping.NewWrappingInt32(isn + 3)
		h.Execute(&ExpectAckno{Expected: &ackno})
		h.Execute(&ExpectUnassembledBytes{Expected: 0})
		h.Execute(&ExpectBytes{Expected: "a"})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 1})
		h.Execute(&ExpectState{Expected: tcp.TCPReceiverStateSummaryFinRecv})
	})
}
