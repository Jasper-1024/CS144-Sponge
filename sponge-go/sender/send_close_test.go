package sender

import (
	"math/rand"
	"sponge-go/tcp"
	"sponge-go/wrapping"
	"testing"
	"time"
)

// TestSendClose tests FIN sending and acknowledgment scenarios
// C++ Original: tests/send_close.cc
func TestSendClose(t *testing.T) {
	rd := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Test 1: FIN sent test
	t.Run("fin-sent", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw

		h := NewHarness(t, "FIN sent test", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute(&AckReceived{Ackno: isn.Add(1)})
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynAcked})
		h.Execute(&Close{})
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummaryFinSent})
		h.Execute(&ExpectBytesInFlight{Expected: 1})
		h.Execute((&ExpectSegment{}).WithFIN(true).WithSeqno(isn.Add(1)))
		h.Execute(&ExpectNoSegment{})
	})

	// Test 2: FIN acked test
	t.Run("fin-acked", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw

		h := NewHarness(t, "FIN acked test", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute(&AckReceived{Ackno: isn.Add(1)})
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynAcked})
		h.Execute(&Close{})
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummaryFinSent})
		h.Execute((&ExpectSegment{}).WithFIN(true).WithSeqno(isn.Add(1)))
		h.Execute(&AckReceived{Ackno: isn.Add(2)})
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummaryFinAcked})
		h.Execute(&ExpectBytesInFlight{Expected: 0})
		h.Execute(&ExpectNoSegment{})
	})

	// Test 3: FIN not acked test
	t.Run("fin-not-acked", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw

		h := NewHarness(t, "FIN not acked test", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute(&AckReceived{Ackno: isn.Add(1)})
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynAcked})
		h.Execute(&Close{})
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummaryFinSent})
		h.Execute((&ExpectSegment{}).WithFIN(true).WithSeqno(isn.Add(1)))
		h.Execute(&AckReceived{Ackno: isn.Add(1)})
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummaryFinSent})
		h.Execute(&ExpectBytesInFlight{Expected: 1})
		h.Execute(&ExpectNoSegment{})
	})

	// Test 4: FIN retx test
	t.Run("fin-retx", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw

		h := NewHarness(t, "FIN retx test", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute(&AckReceived{Ackno: isn.Add(1)})
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynAcked})
		h.Execute(&Close{})
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummaryFinSent})
		h.Execute((&ExpectSegment{}).WithFIN(true).WithSeqno(isn.Add(1)))
		h.Execute(&AckReceived{Ackno: isn.Add(1)})
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummaryFinSent})
		h.Execute(&ExpectBytesInFlight{Expected: 1})
		h.Execute(&ExpectNoSegment{})
		h.Execute(&Tick{MS: uint64(tcp.NewTCPConfig().TimeoutDefault) - 1})
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummaryFinSent})
		h.Execute(&ExpectBytesInFlight{Expected: 1})
		h.Execute(&ExpectNoSegment{})
		h.Execute(&Tick{MS: 1})
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummaryFinSent})
		h.Execute(&ExpectBytesInFlight{Expected: 1})
		h.Execute((&ExpectSegment{}).WithFIN(true).WithSeqno(isn.Add(1)))
		h.Execute(&ExpectNoSegment{})
		h.Execute(&Tick{MS: 1})
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummaryFinSent})
		h.Execute(&ExpectBytesInFlight{Expected: 1})
		h.Execute(&ExpectNoSegment{})
		h.Execute(&AckReceived{Ackno: isn.Add(2)})
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummaryFinAcked})
		h.Execute(&ExpectBytesInFlight{Expected: 0})
		h.Execute(&ExpectNoSegment{})
	})
}
