package connection

import (
	"math/rand"
	"testing"
	"time"

	"sponge-go/tcp"
	"sponge-go/wrapping"
)

// TestFSMConnect tests connection establishment scenarios
// This is a translation of tests/fsm_connect.cc
func TestFSMConnect(t *testing.T) {
	t.Skip("Skipping strict connect tests - C++ only runs relaxed version")
	cfg := *tcp.NewTCPConfig()
	rd := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Test #1: START -> SYN_SENT -> ACK (ignored) -> SYN -> SYN_RECV
	t.Run("syn-sent-ack-ignored-then-syn-received", func(t *testing.T) {
		test1 := NewTCPTestHarness(t, cfg)

		// Tell the FSM to connect, make sure we get a SYN
		test1.Connect()
		test1.Tick(1)

		seg1 := test1.ExpectOneSegment(CombineCheckers(
			WithSYN(true),
			WithACK(false),
		))

		test1.ExpectState(SYN_SENT)

		// Send ACK only (no SYN yet)
		test1.SendACK(wrapping.NewWrappingInt32(0), seg1.Header().Seqno.Add(1), nil)
		test1.Tick(1)
		test1.ExpectState(SYN_SENT)

		// Now send SYN
		isn := wrapping.NewWrappingInt32(uint32(rd.Uint64()))
		test1.SendSYN(isn, nil)
		test1.Tick(1)
		test1.ExpectState(SYN_RCVD)

		test1.ExpectOneSegment(CombineCheckers(
			WithACK(true),
			WithSYN(false),
			WithAckno(isn.Add(1)),
		))

		bytesInFlight := test1.fsm.BytesInFlight()
		if bytesInFlight != 1 {
			t.Errorf("Expected 1 byte in flight, got %d", bytesInFlight)
		}
	})

	// Test #2: START -> SYN_SENT -> SYN -> ACK -> ESTABLISHED
	t.Run("syn-sent-syn-then-ack-established", func(t *testing.T) {
		test2 := NewTCPTestHarness(t, cfg)

		test2.Connect()
		test2.Tick(1)

		seg := test2.ExpectOneSegment(CombineCheckers(
			WithSYN(true),
			WithACK(false),
		))
		segSeqno := seg.Header().Seqno

		test2.ExpectState(SYN_SENT)

		// Send SYN (no ACK yet)
		isn := wrapping.NewWrappingInt32(uint32(rd.Uint64()))
		test2.SendSYN(isn, nil)
		test2.Tick(1)

		test2.ExpectOneSegment(CombineCheckers(
			WithSYN(false),
			WithACK(true),
			WithAckno(isn.Add(1)),
		))

		test2.ExpectState(SYN_RCVD)

		// Now send ACK
		test2.SendACK(isn.Add(1), segSeqno.Add(1), nil)
		test2.Tick(1)
		test2.ExpectNoSegment()
		test2.ExpectState(ESTABLISHED)
	})

	// Test #3: START -> SYN_SENT -> SYN/ACK -> ESTABLISHED
	t.Run("syn-sent-synack-established", func(t *testing.T) {
		test3 := NewTCPTestHarness(t, cfg)

		test3.Connect()
		test3.Tick(1)

		seg := test3.ExpectOneSegment(CombineCheckers(
			WithSYN(true),
			WithACK(false),
		))
		segSeqno := seg.Header().Seqno

		test3.ExpectState(SYN_SENT)

		// Send SYN/ACK
		isn := wrapping.NewWrappingInt32(uint32(rd.Uint64()))
		ackno := segSeqno.Add(1)
		test3.SendSYN(isn, &ackno)
		test3.Tick(1)

		test3.ExpectOneSegment(CombineCheckers(
			WithACK(true),
			WithAckno(isn.Add(1)),
			WithSYN(false),
		))

		test3.ExpectState(ESTABLISHED)
	})
}
