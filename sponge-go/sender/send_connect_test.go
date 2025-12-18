package sender

import (
	"math/rand"
	"sponge-go/tcp"
	"sponge-go/wrapping"
	"testing"
	"time"
)

// TestSendConnect tests basic connection establishment scenarios
// C++ Original: tests/send_connect.cc
func TestSendConnect(t *testing.T) {
	rd := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Test 1: SYN sent test
	t.Run("syn-sent", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw

		h := NewHarness(t, "SYN sent test", cfg)
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynSent})
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute(&ExpectBytesInFlight{Expected: 1})
	})

	// Test 2: SYN acked test
	t.Run("syn-acked", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw

		h := NewHarness(t, "SYN acked test", cfg)
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynSent})
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute(&ExpectBytesInFlight{Expected: 1})
		h.Execute(&AckReceived{Ackno: isn.Add(1)})
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynAcked})
		h.Execute(&ExpectNoSegment{})
		h.Execute(&ExpectBytesInFlight{Expected: 0})
	})

	// Test 3: SYN -> wrong ack test
	t.Run("syn-wrong-ack", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw

		h := NewHarness(t, "SYN -> wrong ack test", cfg)
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynSent})
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute(&ExpectBytesInFlight{Expected: 1})
		h.Execute(&AckReceived{Ackno: isn})
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynSent})
		h.Execute(&ExpectNoSegment{})
		h.Execute(&ExpectBytesInFlight{Expected: 1})
	})

	// Test 4: SYN acked, data
	t.Run("syn-acked-data", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw

		h := NewHarness(t, "SYN acked, data", cfg)
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynSent})
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute(&ExpectBytesInFlight{Expected: 1})
		h.Execute(&AckReceived{Ackno: isn.Add(1)})
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynAcked})
		h.Execute(&ExpectNoSegment{})
		h.Execute(&ExpectBytesInFlight{Expected: 0})
		h.Execute(&WriteBytes{Data: "abcdefgh"})
		h.Execute(&Tick{MS: 1})
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynAcked})
		h.Execute((&ExpectSegment{}).WithSeqno(isn.Add(1)).WithData("abcdefgh"))
		h.Execute(&ExpectBytesInFlight{Expected: 8})
		h.Execute(&AckReceived{Ackno: isn.Add(9)})
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynAcked})
		h.Execute(&ExpectNoSegment{})
		h.Execute(&ExpectBytesInFlight{Expected: 0})
		h.Execute(&ExpectSeqno{Expected: isn.Add(9)})
	})
}
