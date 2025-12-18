package sender

import (
	"math/rand"
	"sponge-go/tcp"
	"sponge-go/wrapping"
	"testing"
	"time"
)

// TestSendRetx tests retransmission scenarios
// C++ Original: tests/send_retx.cc
func TestSendRetx(t *testing.T) {
	rd := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Test 1: Retx SYN twice at the right times, then ack
	t.Run("retx-syn-twice", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw
		retxTimeout := uint16(10 + rd.Intn(9991)) // uniform_int_distribution<uint16_t>{10, 10000}
		cfg.RTTimeout = retxTimeout

		h := NewHarness(t, "Retx SYN twice at the right times, then ack", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute(&ExpectNoSegment{})
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynSent})
		h.Execute(&Tick{MS: uint64(retxTimeout - 1)})
		h.Execute(&ExpectNoSegment{})
		h.Execute(&Tick{MS: 1})
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynSent})
		h.Execute(&ExpectBytesInFlight{Expected: 1})
		// Wait twice as long b/c exponential back-off
		h.Execute(&Tick{MS: uint64(2*retxTimeout - 1)})
		h.Execute(&ExpectNoSegment{})
		h.Execute(&Tick{MS: 1})
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynSent})
		h.Execute(&ExpectBytesInFlight{Expected: 1})
		h.Execute(&AckReceived{Ackno: isn.Add(1)})
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynAcked})
		h.Execute(&ExpectBytesInFlight{Expected: 0})
	})

	// Test 2: Retx SYN until too many retransmissions
	t.Run("retx-syn-until-max", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw
		retxTimeout := uint16(10 + rd.Intn(9991)) // uniform_int_distribution<uint16_t>{10, 10000}
		cfg.RTTimeout = retxTimeout

		h := NewHarness(t, "Retx SYN until too many retransmissions", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute(&ExpectNoSegment{})
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynSent})
		maxRetxAttempts := uint64(tcp.NewTCPConfig().MaxRetxAttempts)
		for attemptNo := uint64(0); attemptNo < maxRetxAttempts; attemptNo++ {
			exceeded := false
			h.Execute((&Tick{MS: (uint64(retxTimeout) << attemptNo) - 1}).WithMaxRetxExceeded(exceeded))
			h.Execute(&ExpectNoSegment{})
			h.Execute((&Tick{MS: 1}).WithMaxRetxExceeded(exceeded))
			h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
			h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynSent})
			h.Execute(&ExpectBytesInFlight{Expected: 1})
		}
		exceeded := false
		h.Execute((&Tick{MS: (uint64(retxTimeout) << maxRetxAttempts) - 1}).WithMaxRetxExceeded(exceeded))
		exceeded = true
		h.Execute((&Tick{MS: 1}).WithMaxRetxExceeded(exceeded))
	})

	// Test 3: Send some data, the retx and succeed, then retx till limit
	t.Run("send-data-retx-succeed-then-limit", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw
		retxTimeout := uint16(10 + rd.Intn(9991)) // uniform_int_distribution<uint16_t>{10, 10000}
		cfg.RTTimeout = retxTimeout

		h := NewHarness(t, "Send some data, the retx and succeed, then retx till limit", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute(&ExpectNoSegment{})
		h.Execute(&AckReceived{Ackno: isn.Add(1)})
		h.Execute(&WriteBytes{Data: "abcd"})
		h.Execute((&ExpectSegment{}).WithPayloadSize(4))
		h.Execute(&ExpectNoSegment{})
		h.Execute(&AckReceived{Ackno: isn.Add(5)})
		h.Execute(&ExpectBytesInFlight{Expected: 0})
		h.Execute(&WriteBytes{Data: "efgh"})
		h.Execute((&ExpectSegment{}).WithPayloadSize(4))
		h.Execute(&ExpectNoSegment{})
		exceeded := false
		h.Execute((&Tick{MS: uint64(retxTimeout)}).WithMaxRetxExceeded(exceeded))
		h.Execute((&ExpectSegment{}).WithPayloadSize(4))
		h.Execute(&ExpectNoSegment{})
		h.Execute(&AckReceived{Ackno: isn.Add(9)})
		h.Execute(&ExpectBytesInFlight{Expected: 0})
		h.Execute(&WriteBytes{Data: "ijkl"})
		h.Execute((&ExpectSegment{}).WithPayloadSize(4).WithSeqno(isn.Add(9)))
		maxRetxAttempts := uint64(tcp.NewTCPConfig().MaxRetxAttempts)
		for attemptNo := uint64(0); attemptNo < maxRetxAttempts; attemptNo++ {
			exceeded := false
			h.Execute((&Tick{MS: (uint64(retxTimeout) << attemptNo) - 1}).WithMaxRetxExceeded(exceeded))
			h.Execute(&ExpectNoSegment{})
			h.Execute((&Tick{MS: 1}).WithMaxRetxExceeded(exceeded))
			h.Execute((&ExpectSegment{}).WithPayloadSize(4).WithSeqno(isn.Add(9)))
			h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynAcked})
			h.Execute(&ExpectBytesInFlight{Expected: 4})
		}
		exceeded = false
		h.Execute((&Tick{MS: (uint64(retxTimeout) << maxRetxAttempts) - 1}).WithMaxRetxExceeded(exceeded))
		exceeded = true
		h.Execute((&Tick{MS: 1}).WithMaxRetxExceeded(exceeded))
	})
}
