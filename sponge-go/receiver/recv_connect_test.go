package receiver

import (
	"sponge-go/tcp"
	"sponge-go/wrapping"
	"testing"
)

// TestRecvConnect tests basic connection establishment scenarios
// C++ Original: tests/recv_connect.cc
func TestRecvConnect(t *testing.T) {
	// Test 1: Listening receiver should have no ackno
	t.Run("listening", func(t *testing.T) {
		h := NewHarness(t, "listening", 4000)
		h.Execute(&ExpectWindow{Expected: 4000})
		h.Execute(&ExpectAckno{Expected: nil})
		h.Execute(&ExpectUnassembledBytes{Expected: 0})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 0})

		seg1 := (&SegmentArrives{}).WithSYN().WithSeqnoU32(0).WithResult(SegmentResultOK)
		h.Execute(seg1)

		ackno1 := wrapping.NewWrappingInt32(1)
		h.Execute(&ExpectAckno{Expected: &ackno1})
		h.Execute(&ExpectUnassembledBytes{Expected: 0})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 0})
	})

	// Test 2: SYN with non-zero ISN
	t.Run("syn-with-isn", func(t *testing.T) {
		h := NewHarness(t, "syn-with-isn", 5435)
		h.Execute(&ExpectAckno{Expected: nil})
		h.Execute(&ExpectUnassembledBytes{Expected: 0})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 0})

		seg := (&SegmentArrives{}).WithSYN().WithSeqnoU32(89347598).WithResult(SegmentResultOK)
		h.Execute(seg)

		ackno := wrapping.NewWrappingInt32(89347599)
		h.Execute(&ExpectAckno{Expected: &ackno})
		h.Execute(&ExpectUnassembledBytes{Expected: 0})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 0})
	})

	// Test 3: Segment without SYN is rejected
	t.Run("no-syn-rejected", func(t *testing.T) {
		h := NewHarness(t, "no-syn-rejected", 5435)
		h.Execute(&ExpectAckno{Expected: nil})
		h.Execute(&ExpectUnassembledBytes{Expected: 0})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 0})

		seg := (&SegmentArrives{}).WithSeqnoU32(893475).WithResult(SegmentResultNotSYN)
		h.Execute(seg)

		h.Execute(&ExpectAckno{Expected: nil})
		h.Execute(&ExpectUnassembledBytes{Expected: 0})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 0})
	})

	// Test 4: FIN without SYN is rejected
	t.Run("fin-without-syn-rejected", func(t *testing.T) {
		h := NewHarness(t, "fin-without-syn-rejected", 5435)
		h.Execute(&ExpectAckno{Expected: nil})
		h.Execute(&ExpectUnassembledBytes{Expected: 0})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 0})

		seg := (&SegmentArrives{}).WithACK(wrapping.NewWrappingInt32(0)).WithFIN().WithSeqnoU32(893475).WithResult(SegmentResultNotSYN)
		h.Execute(seg)

		h.Execute(&ExpectAckno{Expected: nil})
		h.Execute(&ExpectUnassembledBytes{Expected: 0})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 0})
	})

	// Test 5: SYN eventually accepted after rejections
	t.Run("syn-after-rejections", func(t *testing.T) {
		h := NewHarness(t, "syn-after-rejections", 5435)
		h.Execute(&ExpectAckno{Expected: nil})
		h.Execute(&ExpectUnassembledBytes{Expected: 0})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 0})

		seg1 := (&SegmentArrives{}).WithACK(wrapping.NewWrappingInt32(0)).WithFIN().WithSeqnoU32(893475).WithResult(SegmentResultNotSYN)
		h.Execute(seg1)

		h.Execute(&ExpectAckno{Expected: nil})
		h.Execute(&ExpectUnassembledBytes{Expected: 0})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 0})

		seg2 := (&SegmentArrives{}).WithSYN().WithSeqnoU32(89347598).WithResult(SegmentResultOK)
		h.Execute(seg2)

		ackno := wrapping.NewWrappingInt32(89347599)
		h.Execute(&ExpectAckno{Expected: &ackno})
		h.Execute(&ExpectUnassembledBytes{Expected: 0})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 0})
	})

	// Test 6: SYN + FIN
	t.Run("syn-fin", func(t *testing.T) {
		h := NewHarness(t, "syn-fin", 4000)
		seg := (&SegmentArrives{}).WithSYN().WithSeqnoU32(5).WithFIN().WithResult(SegmentResultOK)
		h.Execute(seg)

		h.Execute(&ExpectState{Expected: tcp.TCPReceiverStateSummaryFinRecv})

		ackno := wrapping.NewWrappingInt32(7)
		h.Execute(&ExpectAckno{Expected: &ackno})
		h.Execute(&ExpectUnassembledBytes{Expected: 0})
		h.Execute(&ExpectTotalAssembledBytes{Expected: 0})
	})

	// Test 7: Window overflow (capacity exceeds uint16 max)
	t.Run("window-overflow", func(t *testing.T) {
		cap := 0xFFFF + 5
		h := NewHarness(t, "window-overflow", cap)
		h.Execute(&ExpectWindow{Expected: cap})
	})
}
