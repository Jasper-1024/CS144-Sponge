package connection

import (
	"testing"

	"sponge-go/tcp"
	"sponge-go/wrapping"
)

// Helper function for ACK in LISTEN test (relaxed version - ACKs ignored)
func ackListenTestRelaxed(t *testing.T, cfg tcp.TCPConfig, seqno, ackno wrapping.WrappingInt32) {
	h := InListen(t, cfg)

	// ACKs should be ignored in LISTEN (relaxed mode)
	h.SendACK(seqno, ackno, nil)

	h.ExpectState(LISTEN)
	h.ExpectNoSegment()
}

// Helper function for ACK in SYN_SENT test (relaxed version - bad ACKs ignored)
func ackRstSynSentTestRelaxed(t *testing.T, cfg tcp.TCPConfig, baseSeq, seqno, ackno wrapping.WrappingInt32) {
	h := InSynSent(t, cfg, baseSeq)

	// Unacceptable ACKs should be ignored (relaxed mode)
	h.SendACK(seqno, ackno, nil)
	h.ExpectState(SYN_SENT)
	h.ExpectNoSegment()
}

func TestFsmAckRstRelaxed(t *testing.T) {
	cfg := *tcp.NewTCPConfig() // Use NewTCPConfig() to get proper defaults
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
		ackListenTestRelaxed(t, cfg, baseSeq, baseSeq)
		ackListenTestRelaxed(t, cfg, baseSeq.Sub(1), baseSeq)
		ackListenTestRelaxed(t, cfg, baseSeq, baseSeq.Sub(1))
		ackListenTestRelaxed(t, cfg, baseSeq.Sub(1), baseSeq)
		ackListenTestRelaxed(t, cfg, baseSeq.Sub(1), baseSeq.Sub(1))
		ackListenTestRelaxed(t, cfg, baseSeq.Add(uint32(cfg.RecvCapacity)), baseSeq)
		ackListenTestRelaxed(t, cfg, baseSeq, baseSeq.Add(uint32(cfg.RecvCapacity)))
		ackListenTestRelaxed(t, cfg, baseSeq.Add(uint32(cfg.RecvCapacity)), baseSeq)
		ackListenTestRelaxed(t, cfg, baseSeq.Add(uint32(cfg.RecvCapacity)), baseSeq.Add(uint32(cfg.RecvCapacity)))
	})

	// Test #4: ACK and RST in SYN_SENT
	t.Run("test-4", func(t *testing.T) {
		h := InSynSent(t, cfg, baseSeq)

		// Good ACK with RST should result in a RESET but no RST segment sent
		ackno := baseSeq.Add(1)
		h.SendRST(baseSeq, &ackno)

		h.ExpectState(RESET)
		h.ExpectNoSegment()
	})

	// Test #5: ACK in SYN_SENT
	t.Run("test-5", func(t *testing.T) {
		ackRstSynSentTestRelaxed(t, cfg, baseSeq, baseSeq, baseSeq)
		ackRstSynSentTestRelaxed(t, cfg, baseSeq, baseSeq, baseSeq.Add(2))
	})
}
