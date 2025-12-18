package connection

import (
	"testing"

	"sponge-go/tcp"
	"sponge-go/wrapping"
)

// Helper function for ACK in LISTEN test
func ackListenTest(t *testing.T, cfg tcp.TCPConfig, seqno, ackno wrapping.WrappingInt32) {
	h := InListen(t, cfg)

	// Any ACK should result in a RST
	h.SendACK(seqno, ackno, nil)

	h.ExpectState(RESET)
	h.ExpectOneSegment(WithRST(true))
}

// Helper function for ACK/RST in SYN_SENT test
func ackRstSynSentTest(t *testing.T, cfg tcp.TCPConfig, baseSeq, seqno, ackno wrapping.WrappingInt32, sendRST bool) {
	h := InSynSent(t, cfg, baseSeq)

	// Unacceptable ACKs should elicit a RST
	if sendRST {
		h.SendRST(seqno, &ackno)
	} else {
		h.SendACK(seqno, ackno, nil)
	}

	if sendRST {
		h.ExpectNotInState(RESET)
		h.ExpectNoSegment()
	} else {
		h.ExpectState(RESET)
		h.ExpectOneSegment(CombineCheckers(
			WithRST(true),
			WithSeqno(ackno),
		))
	}
}

func TestFsmAckRst(t *testing.T) {
	t.Skip("Skipping strict ACK/RST tests - C++ only runs relaxed version")
	cfg := tcp.TCPConfig{}
	baseSeq := wrapping.NewWrappingInt32(1 << 31)

	// Test #1: in ESTABLISHED, send unacceptable segments and ACKs
	t.Run("test-1", func(t *testing.T) {
		h := InEstablished(t, cfg, baseSeq.Sub(1), baseSeq.Sub(1))

		// Acceptable ack - no response
		h.SendACK(baseSeq, baseSeq, nil)
		h.ExpectNoSegment()

		// ACK in the past - no response
		h.SendACK(baseSeq, baseSeq.Sub(1), nil)
		h.ExpectNoSegment()

		// ACK in the future - should get ACK back
		h.SendACK(baseSeq, baseSeq.Add(1), nil)
		h.ExpectOneSegment(CombineCheckers(
			WithACK(true),
			WithAckno(baseSeq),
		))

		// Segment out of the window - should get an ACK
		h.SendByte(baseSeq.Sub(1), &baseSeq, 1)
		h.ExpectUnassembledBytes(0)
		h.ExpectOneSegment(CombineCheckers(
			WithACK(true),
			WithAckno(baseSeq),
		))

		// Segment out of the window - should get an ACK
		h.SendByte(baseSeq.Add(uint32(cfg.RecvCapacity)), &baseSeq, 1)
		h.ExpectUnassembledBytes(0)
		h.ExpectOneSegment(CombineCheckers(
			WithACK(true),
			WithAckno(baseSeq),
		))

		// Packet next byte in the window - ack should advance and data should be readable
		h.SendByte(baseSeq, &baseSeq, 1)
		h.ExpectData(string([]byte{1}))
		h.ExpectOneSegment(CombineCheckers(
			WithACK(true),
			WithAckno(baseSeq.Add(1)),
		))

		// Segment not in window with RST set - should get nothing back
		h.SendRST(baseSeq, nil)
		h.SendRST(baseSeq.Add(uint32(cfg.RecvCapacity)+1), nil)
		h.ExpectNoSegment()

		h.SendRST(baseSeq.Add(1), nil)
		h.ExpectState(RESET)
	})

	// Test #2: in LISTEN, send RSTs
	t.Run("test-2", func(t *testing.T) {
		h := InListen(t, cfg)

		// All RSTs should be ignored in LISTEN
		h.SendRST(baseSeq, nil)
		h.SendRST(baseSeq.Sub(1), nil)
		h.SendRST(baseSeq.Add(uint32(cfg.RecvCapacity)), nil)

		h.ExpectNoSegment()
	})

	// Test #3: ACKs in LISTEN
	t.Run("test-3", func(t *testing.T) {
		ackListenTest(t, cfg, baseSeq, baseSeq)
		ackListenTest(t, cfg, baseSeq.Sub(1), baseSeq)
		ackListenTest(t, cfg, baseSeq, baseSeq.Sub(1))
		ackListenTest(t, cfg, baseSeq.Sub(1), baseSeq)
		ackListenTest(t, cfg, baseSeq.Sub(1), baseSeq.Sub(1))
		ackListenTest(t, cfg, baseSeq.Add(uint32(cfg.RecvCapacity)), baseSeq)
		ackListenTest(t, cfg, baseSeq, baseSeq.Add(uint32(cfg.RecvCapacity)))
		ackListenTest(t, cfg, baseSeq.Add(uint32(cfg.RecvCapacity)), baseSeq)
		ackListenTest(t, cfg, baseSeq.Add(uint32(cfg.RecvCapacity)), baseSeq.Add(uint32(cfg.RecvCapacity)))
	})

	// Test #4: ACK and RST in SYN_SENT
	t.Run("test-4", func(t *testing.T) {
		h := InSynSent(t, cfg, baseSeq)

		// Data segments with acceptable ACKs should be ignored
		ackno := baseSeq.Add(1)
		h.SendByte(baseSeq, &ackno, 1)

		h.ExpectState(SYN_SENT)
		h.ExpectNoSegment()

		// RST segments without ACKs should be ignored
		h.SendRST(baseSeq, nil)
		h.SendRST(baseSeq.Add(1), nil)
		h.SendRST(baseSeq.Sub(1), nil)

		h.ExpectState(SYN_SENT)
		h.ExpectNoSegment()

		// Good ACK with RST should result in a RESET but no RST segment sent
		h.SendRST(baseSeq, &ackno)

		h.ExpectState(RESET)
		h.ExpectNoSegment()
	})

	// Test #5: ACK/RST in SYN_SENT
	t.Run("test-5", func(t *testing.T) {
		ackRstSynSentTest(t, cfg, baseSeq, baseSeq, baseSeq, false)
		ackRstSynSentTest(t, cfg, baseSeq, baseSeq, baseSeq.Add(2), false)
		ackRstSynSentTest(t, cfg, baseSeq, baseSeq, baseSeq, true)
		ackRstSynSentTest(t, cfg, baseSeq, baseSeq, baseSeq.Add(2), true)
	})
}
