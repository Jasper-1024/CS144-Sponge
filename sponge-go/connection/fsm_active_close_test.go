package connection

import (
	"testing"

	"sponge-go/tcp"
	"sponge-go/wrapping"
)

func TestFsmActiveClose(t *testing.T) {
	cfg := *tcp.NewTCPConfig() // Use NewTCPConfig() to get proper defaults

	// Test #1: start in TIME_WAIT, timeout
	t.Run("test-1", func(t *testing.T) {
		h := InTimeWait(t, cfg, wrapping.NewWrappingInt32(0), wrapping.NewWrappingInt32(0))

		h.Tick(uint64(10*cfg.RTTimeout - 1))
		h.ExpectState(TIME_WAIT)

		h.Tick(1)
		h.ExpectNotInState(TIME_WAIT)

		h.Tick(uint64(10 * cfg.RTTimeout))
		h.ExpectState(CLOSED)
	})

	// Test #2: start in CLOSING, send ack, time out
	t.Run("test-2", func(t *testing.T) {
		h := InClosing(t, cfg, wrapping.NewWrappingInt32(0), wrapping.NewWrappingInt32(0))

		h.Tick(uint64(4 * cfg.RTTimeout))
		h.ExpectOneSegment(WithFIN(true))

		h.ExpectState(CLOSING)
		h.SendACK(wrapping.NewWrappingInt32(2), wrapping.NewWrappingInt32(2), nil)
		h.ExpectNoSegment()

		h.ExpectState(TIME_WAIT)

		h.Tick(uint64(10*cfg.RTTimeout - 1))
		h.ExpectState(TIME_WAIT)

		h.Tick(2)
		h.ExpectState(CLOSED)
	})

	// Test #3: start in FIN_WAIT_2, send FIN, time out
	t.Run("test-3", func(t *testing.T) {
		h := InFinWait2(t, cfg, wrapping.NewWrappingInt32(0), wrapping.NewWrappingInt32(0))

		h.Tick(uint64(4 * cfg.RTTimeout))
		h.ExpectState(FIN_WAIT_2)

		rxSeqno := wrapping.NewWrappingInt32(1)
		ackno := wrapping.NewWrappingInt32(2)
		h.SendFIN(rxSeqno, &ackno)
		ackExpect := rxSeqno.Add(1)
		h.Tick(1)

		h.ExpectOneSegment(CombineCheckers(
			WithACK(true),
			WithAckno(ackExpect),
		))

		h.ExpectState(TIME_WAIT)

		h.Tick(uint64(10 * cfg.RTTimeout))
		h.ExpectState(CLOSED)
	})

	// Test #4: start in FIN_WAIT_1, ack, FIN, time out
	t.Run("test-4", func(t *testing.T) {
		h := InFinWait1(t, cfg, wrapping.NewWrappingInt32(0), wrapping.NewWrappingInt32(0))

		// Expect retransmission of FIN
		h.Tick(uint64(4 * cfg.RTTimeout))
		h.ExpectOneSegment(WithFIN(true))

		// ACK the FIN
		rxSeqno := wrapping.NewWrappingInt32(1)
		ackno := wrapping.NewWrappingInt32(2)
		h.SendACK(rxSeqno, wrapping.NewWrappingInt32(2), nil)
		h.Tick(5)

		// Send our own FIN
		h.SendFIN(rxSeqno, &ackno)
		ackExpect := rxSeqno.Add(1)
		h.Tick(1)

		h.ExpectOneSegment(CombineCheckers(
			WithNoFlags(),
			WithACK(true),
			WithAckno(ackExpect),
		))

		h.Tick(uint64(10 * cfg.RTTimeout))
		h.ExpectState(CLOSED)
	})

	// Test #5: start in FIN_WAIT_1, ack, FIN, FIN again, time out
	t.Run("test-5", func(t *testing.T) {
		h := InFinWait1(t, cfg, wrapping.NewWrappingInt32(0), wrapping.NewWrappingInt32(0))

		// ACK the FIN
		rxSeqno := wrapping.NewWrappingInt32(1)
		ackno := wrapping.NewWrappingInt32(2)
		h.SendACK(rxSeqno, wrapping.NewWrappingInt32(2), nil)
		h.ExpectState(FIN_WAIT_2)
		h.Tick(5)

		h.SendFIN(rxSeqno, &ackno)
		h.ExpectState(TIME_WAIT)
		h.ExpectLingerTimer(0)
		ackExpect := rxSeqno.Add(1)
		h.Tick(1)
		h.ExpectLingerTimer(1)
		h.ExpectOneSegment(CombineCheckers(
			WithNoFlags(),
			WithACK(true),
			WithAckno(ackExpect),
		))

		h.Tick(uint64(10*cfg.RTTimeout - 10))
		h.ExpectLingerTimer(uint64(10*cfg.RTTimeout - 9))

		h.SendFIN(rxSeqno, &ackno)
		h.ExpectLingerTimer(0)
		h.Tick(1)

		h.ExpectOneSegment(CombineCheckers(
			WithACK(true),
			WithAckno(ackExpect),
		))

		h.ExpectState(TIME_WAIT)

		// Tick the timer and see what happens - a 2nd FIN in TIME_WAIT should reset the wait timer!
		h.Tick(uint64(10*cfg.RTTimeout - 10))

		h.ExpectLingerTimer(uint64(10*cfg.RTTimeout - 9))

		h.ExpectNoSegment()

		h.Tick(10)
		h.ExpectState(CLOSED)
	})

	// Test #6: start in ESTABLISHED, get FIN, get FIN re-tx, send FIN, get ACK, send ACK, time out
	t.Run("test-6", func(t *testing.T) {
		h := InEstablished(t, cfg, wrapping.NewWrappingInt32(0), wrapping.NewWrappingInt32(0))

		h.Close()
		h.Tick(1)

		seg1 := h.ExpectOneSegment(WithFIN(true))
		seg1Hdr := seg1.Header()

		h.Tick(uint64(cfg.RTTimeout - 2))
		h.ExpectNoSegment()

		h.Tick(2)

		seg2 := h.ExpectOneSegment(CombineCheckers(
			WithFIN(true),
			WithSeqno(seg1Hdr.Seqno),
		))
		seg2Hdr := seg2.Header()

		rxSeqno := wrapping.NewWrappingInt32(1)
		zeroAckno := wrapping.NewWrappingInt32(0)
		h.SendFIN(rxSeqno, &zeroAckno)
		ackExpect := rxSeqno.Add(1)
		h.Tick(1)

		h.ExpectState(CLOSING)
		h.ExpectOneSegment(CombineCheckers(
			WithACK(true),
			WithAckno(ackExpect),
		))

		h.SendACK(ackExpect, seg2Hdr.Seqno.Add(1), nil)
		h.Tick(1)

		h.ExpectState(TIME_WAIT)

		h.Tick(uint64(10 * cfg.RTTimeout))

		h.ExpectState(CLOSED)
	})
}
