package connection

import (
	"testing"

	"sponge-go/tcp"
	"sponge-go/wrapping"
)

func TestFsmPassiveClose(t *testing.T) {
	cfg := *tcp.NewTCPConfig() // Use NewTCPConfig() to get proper defaults

	// Test #1: start in LAST_ACK, ack
	t.Run("test-1", func(t *testing.T) {
		h := InLastAck(t, cfg, wrapping.NewWrappingInt32(0), wrapping.NewWrappingInt32(0))

		h.Tick(uint64(4 * cfg.RTTimeout))
		h.ExpectState(LAST_ACK)

		h.SendACK(wrapping.NewWrappingInt32(2), wrapping.NewWrappingInt32(2), nil)
		h.Tick(1)

		h.ExpectState(CLOSED)
	})

	// Test #2: start in CLOSE_WAIT, close(), throw away first FIN, ack re-tx FIN
	t.Run("test-2", func(t *testing.T) {
		h := InCloseWait(t, cfg, wrapping.NewWrappingInt32(0), wrapping.NewWrappingInt32(0))

		h.Tick(uint64(4 * cfg.RTTimeout))
		h.ExpectState(CLOSE_WAIT)

		h.Close()
		h.Tick(1)

		h.ExpectState(LAST_ACK)

		seg1 := h.ExpectOneSegment(WithFIN(true))

		h.Tick(uint64(cfg.RTTimeout - 2))
		h.ExpectNoSegment()

		h.Tick(2)

		seg2 := h.ExpectOneSegment(CombineCheckers(
			WithFIN(true),
			WithSeqno(seg1.Header().Seqno),
		))

		rxSeqno := wrapping.NewWrappingInt32(2)
		ackExpect := rxSeqno
		h.SendACK(ackExpect, seg2.Header().Seqno.Sub(1), nil) // wrong ackno!
		h.Tick(1)

		h.ExpectState(LAST_ACK)

		h.SendACK(ackExpect, seg2.Header().Seqno.Add(1), nil)
		h.Tick(1)

		h.ExpectState(CLOSED)
	})

	// Test #3: start in ESTABLISHED, send FIN, recv ACK, check for CLOSE_WAIT
	t.Run("test-3", func(t *testing.T) {
		h := InEstablished(t, cfg, wrapping.NewWrappingInt32(0), wrapping.NewWrappingInt32(0))

		h.Tick(uint64(4 * cfg.RTTimeout))
		h.ExpectState(ESTABLISHED)

		rxSeqno := wrapping.NewWrappingInt32(1)
		ackExpect := rxSeqno.Add(1)
		zeroAckno := wrapping.NewWrappingInt32(0)
		h.SendFIN(rxSeqno, &zeroAckno)
		h.Tick(1)

		h.ExpectOneSegment(CombineCheckers(
			WithACK(true),
			WithAckno(ackExpect),
		))

		h.ExpectState(CLOSE_WAIT)

		h.SendFIN(rxSeqno, &zeroAckno)
		h.Tick(1)

		h.ExpectOneSegment(CombineCheckers(
			WithACK(true),
			WithAckno(ackExpect),
		))

		h.ExpectState(CLOSE_WAIT)

		h.Tick(1)
		h.Close()
		h.Tick(1)

		h.ExpectState(LAST_ACK)

		seg3 := h.ExpectOneSegment(WithFIN(true))

		h.SendACK(ackExpect, seg3.Header().Seqno.Add(1), nil)
		h.Tick(1)

		h.ExpectState(CLOSED)
	})
}
