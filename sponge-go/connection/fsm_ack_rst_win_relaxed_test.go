package connection

import (
	"testing"

	"sponge-go/tcp"
	"sponge-go/wrapping"
)

func TestFsmAckRstWinRelaxed(t *testing.T) {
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
		h.ExpectOneSegment(WithAckno(baseSeq))

		// Segment out of the window - should get an ACK
		h.SendByte(baseSeq.Add(uint32(cfg.RecvCapacity)), &baseSeq, 1)
		h.ExpectUnassembledBytes(0)
		h.ExpectOneSegment(WithAckno(baseSeq))

		// Segment in the window but late - should get an ACK and seg should be queued
		h.SendByte(baseSeq.Add(uint32(cfg.RecvCapacity)-1), &baseSeq, 1)
		h.ExpectUnassembledBytes(1)
		h.ExpectOneSegment(WithAckno(baseSeq))
		h.ExpectNoData()

		// Segment next byte in the window - ack should advance and data should be readable
		h.SendByte(baseSeq, &baseSeq, 1)
		h.ExpectUnassembledBytes(1)
		h.ExpectOneSegment(WithAckno(baseSeq.Add(1)))
		h.ExpectData(string([]byte{1}))

		h.SendRST(baseSeq.Add(1), nil)
		h.ExpectState(RESET)
	})
}
