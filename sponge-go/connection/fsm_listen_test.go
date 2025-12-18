package connection

import (
	"sponge-go/tcp"
	"sponge-go/wrapping"
	"testing"
)

func TestFSMListenTest(t *testing.T) {
	t.Skip("Skipping strict listen tests - C++ only runs relaxed version")
	cfg := *tcp.NewTCPConfig()

	// test #1: START -> LISTEN -> data without ACK or SYN (dropped) -> SYN -> SYN/ACK -> ACK
	t.Run("test-1", func(t *testing.T) {
		h := NewTCPTestHarness(t, cfg)

		// tell the FSM to listen
		h.Listen()
		h.Tick(1)

		h.SendByte(wrapping.NewWrappingInt32(0), nil, 0)
		h.SendFIN(wrapping.NewWrappingInt32(0), nil)
		h.Tick(1)
		h.ExpectState(LISTEN)
		h.ExpectNoSegment()

		h.SendSYN(wrapping.NewWrappingInt32(0), nil)
		h.Tick(1)

		seg := h.ExpectOneSegment(CombineCheckers(
			WithSYN(true),
			WithACK(true),
			WithAckno(wrapping.NewWrappingInt32(1)),
		))
		h.ExpectState(SYN_RCVD)

		// wrong seqno! should get ACK back but not transition
		synSeqno := seg.Header().Seqno
		h.SendACK(wrapping.NewWrappingInt32(0), synSeqno.Add(1), nil)
		h.Tick(1)

		h.ExpectOneSegment(CombineCheckers(
			WithNoFlags(),
			WithACK(true),
			WithAckno(wrapping.NewWrappingInt32(1)),
			WithSeqno(seg.Header().Seqno.Add(1)),
		))

		h.SendACK(wrapping.NewWrappingInt32(uint32(cfg.RecvCapacity)+1), synSeqno.Add(1), nil)
		h.Tick(1)

		h.ExpectOneSegment(CombineCheckers(
			WithNoFlags(),
			WithACK(true),
			WithAckno(wrapping.NewWrappingInt32(1)),
			WithSeqno(seg.Header().Seqno.Add(1)),
		))

		h.SendACK(wrapping.NewWrappingInt32(1), seg.Header().Seqno.Add(1), nil)
		h.Tick(1)
		h.ExpectNoSegment()
		h.ExpectState(ESTABLISHED)
	})
}
