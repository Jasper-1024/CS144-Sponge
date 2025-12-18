package connection

import (
	"math/rand"
	"sponge-go/tcp"
	"sponge-go/wrapping"
	"testing"
	"time"
)

func TestFSMConnectRelaxed(t *testing.T) {
	cfg := *tcp.NewTCPConfig()
	rd := rand.New(rand.NewSource(time.Now().UnixNano()))

	// test #1: START -> SYN_SENT -> SYN/ACK -> ACK
	t.Run("test-1", func(t *testing.T) {
		h := NewTCPTestHarness(t, cfg)

		// tell the FSM to connect, make sure we get a SYN
		h.Connect()
		h.Tick(1)
		seg1 := h.ExpectOneSegment(CombineCheckers(WithSYN(true), WithACK(false)))

		h.ExpectState(SYN_SENT)

		// now send SYN/ACK
		isn := wrapping.NewWrappingInt32(uint32(rd.Uint64()))
		h.SendSYN(isn, &[]wrapping.WrappingInt32{seg1.Header().Seqno.Add(1)}[0])
		h.Tick(1)
		h.ExpectState(ESTABLISHED)

		h.ExpectOneSegment(CombineCheckers(
			WithACK(true),
			WithSYN(false),
			WithAckno(isn.Add(1)),
		))

		h.ExpectBytesInFlight(0)
	})

	// test #2: START -> SYN_SENT -> SYN -> ACK -> ESTABLISHED
	t.Run("test-2", func(t *testing.T) {
		h := NewTCPTestHarness(t, cfg)

		h.Connect()
		h.Tick(1)

		seg := h.ExpectOneSegment(CombineCheckers(WithSYN(true), WithACK(false)))
		segHdr := seg.Header()

		h.ExpectState(SYN_SENT)

		// send SYN (no ACK yet)
		isn := wrapping.NewWrappingInt32(uint32(rd.Uint64()))
		h.SendSYN(isn, nil)
		h.Tick(1)

		h.ExpectOneSegment(CombineCheckers(
			WithSYN(false),
			WithACK(true),
			WithAckno(isn.Add(1)),
		))

		h.ExpectState(SYN_RCVD)

		// now send ACK
		h.SendACK(isn.Add(1), segHdr.Seqno.Add(1), nil)
		h.Tick(1)
		h.ExpectNoSegment()
		h.ExpectState(ESTABLISHED)
	})

	// test #3: START -> SYN_SENT -> SYN/ACK -> ESTABLISHED
	t.Run("test-3", func(t *testing.T) {
		h := NewTCPTestHarness(t, cfg)

		h.Connect()
		h.Tick(1)

		seg := h.ExpectOneSegment(CombineCheckers(WithSYN(true), WithACK(false)))
		segHdr := seg.Header()

		h.ExpectState(SYN_SENT)

		// send SYN with ACK
		isn := wrapping.NewWrappingInt32(uint32(rd.Uint64()))
		h.SendSYN(isn, &[]wrapping.WrappingInt32{segHdr.Seqno.Add(1)}[0])
		h.Tick(1)

		h.ExpectOneSegment(CombineCheckers(
			WithACK(true),
			WithAckno(isn.Add(1)),
			WithSYN(false),
		))

		h.ExpectState(ESTABLISHED)
	})
}
