package sender

import (
	"math/rand"
	"sponge-go/tcp"
	"sponge-go/wrapping"
	"testing"
	"time"
)

// TestSendExtra tests additional complex scenarios
// C++ Original: tests/send_extra.cc
func TestSendExtra(t *testing.T) {
	rd := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Test 1: If already running, timer stays running when new segment sent
	t.Run("timer-stays-running", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw
		rto := uint16(30 + rd.Intn(9971)) // uniform_int_distribution<uint16_t>{30, 10000}
		cfg.RTTimeout = rto

		h := NewHarness(t, "If already running, timer stays running when new segment sent", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(1000))
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynAcked})
		h.Execute(&WriteBytes{Data: "abc"})
		h.Execute((&ExpectSegment{}).WithPayloadSize(3).WithData("abc").WithSeqno(isn.Add(1)))
		h.Execute(&Tick{MS: uint64(rto - 5)})
		h.Execute(&ExpectNoSegment{})
		h.Execute(&WriteBytes{Data: "def"})
		h.Execute((&ExpectSegment{}).WithPayloadSize(3).WithData("def"))
		h.Execute(&Tick{MS: 6})
		h.Execute((&ExpectSegment{}).WithPayloadSize(3).WithData("abc").WithSeqno(isn.Add(1)))
		h.Execute(&ExpectNoSegment{})
	})

	// Test 2: Retransmission still happens when expiration time not hit exactly
	t.Run("retx-not-exact-time", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw
		rto := uint16(30 + rd.Intn(9971)) // uniform_int_distribution<uint16_t>{30, 10000}
		cfg.RTTimeout = rto

		h := NewHarness(t, "Retransmission still happens when expiration time not hit exactly", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(1000))
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynAcked})
		h.Execute(&WriteBytes{Data: "abc"})
		h.Execute((&ExpectSegment{}).WithPayloadSize(3).WithData("abc").WithSeqno(isn.Add(1)))
		h.Execute(&Tick{MS: uint64(rto - 5)})
		h.Execute(&ExpectNoSegment{})
		h.Execute(&WriteBytes{Data: "def"})
		h.Execute((&ExpectSegment{}).WithPayloadSize(3).WithData("def"))
		h.Execute(&Tick{MS: 200})
		h.Execute((&ExpectSegment{}).WithPayloadSize(3).WithData("abc").WithSeqno(isn.Add(1)))
		h.Execute(&ExpectNoSegment{})
	})

	// Test 3: Timer restarts on ACK of new data
	t.Run("timer-restarts-on-ack", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw
		rto := uint16(30 + rd.Intn(9971)) // uniform_int_distribution<uint16_t>{30, 10000}
		cfg.RTTimeout = rto

		h := NewHarness(t, "Timer restarts on ACK of new data", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(1000))
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynAcked})
		h.Execute(&WriteBytes{Data: "abc"})
		h.Execute((&ExpectSegment{}).WithPayloadSize(3).WithData("abc").WithSeqno(isn.Add(1)))
		h.Execute(&Tick{MS: uint64(rto - 5)})
		h.Execute(&WriteBytes{Data: "def"})
		h.Execute((&ExpectSegment{}).WithPayloadSize(3).WithData("def").WithSeqno(isn.Add(4)))
		h.Execute((&AckReceived{Ackno: isn.Add(4)}).WithWin(1000))
		h.Execute(&Tick{MS: uint64(rto - 1)})
		h.Execute(&ExpectNoSegment{})
		h.Execute(&Tick{MS: 2})
		h.Execute((&ExpectSegment{}).WithPayloadSize(3).WithData("def").WithSeqno(isn.Add(4)))
	})

	// Test 4: Timer doesn't restart without ACK of new data
	t.Run("timer-no-restart-without-new-ack", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw
		rto := uint16(30 + rd.Intn(9971)) // uniform_int_distribution<uint16_t>{30, 10000}
		cfg.RTTimeout = rto

		h := NewHarness(t, "Timer doesn't restart without ACK of new data", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(1000))
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynAcked})
		h.Execute(&WriteBytes{Data: "abc"})
		h.Execute((&ExpectSegment{}).WithPayloadSize(3).WithData("abc").WithSeqno(isn.Add(1)))
		h.Execute(&Tick{MS: uint64(rto - 5)})
		h.Execute(&WriteBytes{Data: "def"})
		h.Execute((&ExpectSegment{}).WithPayloadSize(3).WithData("def").WithSeqno(isn.Add(4)))
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(1000))
		h.Execute(&Tick{MS: 6})
		h.Execute((&ExpectSegment{}).WithPayloadSize(3).WithData("abc").WithSeqno(isn.Add(1)))
		h.Execute(&ExpectNoSegment{})
		h.Execute(&Tick{MS: uint64(rto*2 - 5)})
		h.Execute(&ExpectNoSegment{})
		h.Execute(&Tick{MS: 8})
		h.Execute((&ExpectSegment{}).WithPayloadSize(3).WithData("abc").WithSeqno(isn.Add(1)))
		h.Execute(&ExpectNoSegment{})
	})

	// Test 5: RTO resets on ACK of new data
	t.Run("rto-resets-on-new-ack", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw
		rto := uint16(30 + rd.Intn(9971)) // uniform_int_distribution<uint16_t>{30, 10000}
		cfg.RTTimeout = rto

		h := NewHarness(t, "RTO resets on ACK of new data", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(1000))
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynAcked})
		h.Execute(&WriteBytes{Data: "abc"})
		h.Execute((&ExpectSegment{}).WithPayloadSize(3).WithData("abc").WithSeqno(isn.Add(1)))
		h.Execute(&Tick{MS: uint64(rto - 5)})
		h.Execute(&WriteBytes{Data: "def"})
		h.Execute((&ExpectSegment{}).WithPayloadSize(3).WithData("def").WithSeqno(isn.Add(4)))
		h.Execute(&WriteBytes{Data: "ghi"})
		h.Execute((&ExpectSegment{}).WithPayloadSize(3).WithData("ghi").WithSeqno(isn.Add(7)))
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(1000))
		h.Execute(&Tick{MS: 6})
		h.Execute((&ExpectSegment{}).WithPayloadSize(3).WithData("abc").WithSeqno(isn.Add(1)))
		h.Execute(&ExpectNoSegment{})
		h.Execute(&Tick{MS: uint64(rto*2 - 5)})
		h.Execute(&ExpectNoSegment{})
		h.Execute(&Tick{MS: 5})
		h.Execute((&ExpectSegment{}).WithPayloadSize(3).WithData("abc").WithSeqno(isn.Add(1)))
		h.Execute(&ExpectNoSegment{})
		h.Execute(&Tick{MS: uint64(rto*4 - 5)})
		h.Execute(&ExpectNoSegment{})
		h.Execute((&AckReceived{Ackno: isn.Add(4)}).WithWin(1000))
		h.Execute(&Tick{MS: uint64(rto - 1)})
		h.Execute(&ExpectNoSegment{})
		h.Execute(&Tick{MS: 2})
		h.Execute((&ExpectSegment{}).WithPayloadSize(3).WithData("def").WithSeqno(isn.Add(4)))
		h.Execute(&ExpectNoSegment{})
	})

	// Test 6: fill_window() correctly fills a big window
	t.Run("fill-window-big", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw

		niceChars := "abcdefghijklmnopqrstuvwxyz"
		bigString := ""
		defaultCapacity := uint(tcp.NewTCPConfig().SendCapacity)
		for i := uint(0); i < defaultCapacity; i++ {
			bigString += string(niceChars[rd.Intn(len(niceChars))])
		}

		windowSize := uint16(50000 + rd.Intn(13001)) // uniform_int_distribution<uint16_t>{50000, 63000}

		h := NewHarness(t, "fill_window() correctly fills a big window", cfg)
		h.Execute(&WriteBytes{Data: bigString})
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(windowSize))
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynAcked})

		maxPayloadSize := uint(tcp.NewTCPConfig().MaxPayloadSize)
		minWindowSize := uint(windowSize)
		if uint(len(bigString)) < minWindowSize {
			minWindowSize = uint(len(bigString))
		}
		for i := uint(0); i+maxPayloadSize < minWindowSize; i += maxPayloadSize {
			expectedSize := maxPayloadSize
			if minWindowSize-i < expectedSize {
				expectedSize = minWindowSize - i
			}
			h.Execute((&ExpectSegment{}).
				WithNoFlags().
				WithPayloadSize(int(expectedSize)).
				WithData(bigString[i:i+expectedSize]).
				WithSeqno(isn.Add(1 + uint32(i))))
		}
	})

	// Test 7: Retransmit a FIN-containing segment same as any other
	t.Run("retx-fin-containing-segment", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw
		rto := uint16(30 + rd.Intn(9971)) // uniform_int_distribution<uint16_t>{30, 10000}
		cfg.RTTimeout = rto

		h := NewHarness(t, "Retransmit a FIN-containing segment same as any other", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(1000))
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynAcked})
		h.Execute((&WriteBytes{Data: "abc"}).WithEndInput(true))
		h.Execute((&ExpectSegment{}).WithPayloadSize(3).WithData("abc").WithSeqno(isn.Add(1)).WithFIN(true))
		h.Execute(&Tick{MS: uint64(rto - 1)})
		h.Execute(&ExpectNoSegment{})
		h.Execute(&Tick{MS: 2})
		h.Execute((&ExpectSegment{}).WithPayloadSize(3).WithData("abc").WithSeqno(isn.Add(1)).WithFIN(true))
	})

	// Test 8: Retransmit a FIN-only segment same as any other
	t.Run("retx-fin-only-segment", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw
		rto := uint16(30 + rd.Intn(9971)) // uniform_int_distribution<uint16_t>{30, 10000}
		cfg.RTTimeout = rto

		h := NewHarness(t, "Retransmit a FIN-only segment same as any other", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(1000))
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynAcked})
		h.Execute(&WriteBytes{Data: "abc"})
		h.Execute((&ExpectSegment{}).WithPayloadSize(3).WithData("abc").WithSeqno(isn.Add(1)).WithNoFlags())
		h.Execute(&Close{})
		h.Execute((&ExpectSegment{}).WithPayloadSize(0).WithSeqno(isn.Add(4)).WithFIN(true))
		h.Execute(&Tick{MS: uint64(rto - 1)})
		h.Execute(&ExpectNoSegment{})
		h.Execute(&AckReceived{Ackno: isn.Add(4)})
		h.Execute(&Tick{MS: uint64(rto - 1)})
		h.Execute(&ExpectNoSegment{})
		h.Execute(&Tick{MS: 2})
		h.Execute((&ExpectSegment{}).WithPayloadSize(0).WithSeqno(isn.Add(4)).WithFIN(true))
		h.Execute(&Tick{MS: uint64(2*rto - 5)})
		h.Execute(&ExpectNoSegment{})
		h.Execute(&Tick{MS: 10})
		h.Execute((&ExpectSegment{}).WithPayloadSize(0).WithSeqno(isn.Add(4)).WithFIN(true))
	})

	// Test 9: Don't add FIN if this would make the segment exceed the receiver's window
	t.Run("no-fin-if-exceeds-window", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw
		rto := uint16(30 + rd.Intn(9971)) // uniform_int_distribution<uint16_t>{30, 10000}
		cfg.RTTimeout = rto

		h := NewHarness(t, "Don't add FIN if this would make the segment exceed the receiver's window", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute((&WriteBytes{Data: "abc"}).WithEndInput(true))
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(3))
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynAcked})
		h.Execute((&ExpectSegment{}).WithPayloadSize(3).WithData("abc").WithSeqno(isn.Add(1)).WithNoFlags())
		h.Execute((&AckReceived{Ackno: isn.Add(2)}).WithWin(2))
		h.Execute(&ExpectNoSegment{})
		h.Execute((&AckReceived{Ackno: isn.Add(3)}).WithWin(1))
		h.Execute(&ExpectNoSegment{})
		h.Execute((&AckReceived{Ackno: isn.Add(4)}).WithWin(1))
		h.Execute((&ExpectSegment{}).WithPayloadSize(0).WithSeqno(isn.Add(4)).WithFIN(true))
	})

	// Test 10: Don't send FIN by itself if the window is full
	t.Run("no-fin-if-window-full", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw
		rto := uint16(30 + rd.Intn(9971)) // uniform_int_distribution<uint16_t>{30, 10000}
		cfg.RTTimeout = rto

		h := NewHarness(t, "Don't send FIN by itself if the window is full", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute(&WriteBytes{Data: "abc"})
		h.Execute(&ExpectNoSegment{})
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(3))
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynAcked})
		h.Execute((&ExpectSegment{}).WithPayloadSize(3).WithData("abc").WithSeqno(isn.Add(1)).WithNoFlags())
		h.Execute(&Close{})
		h.Execute(&ExpectNoSegment{})
		h.Execute((&AckReceived{Ackno: isn.Add(2)}).WithWin(2))
		h.Execute(&ExpectNoSegment{})
		h.Execute((&AckReceived{Ackno: isn.Add(3)}).WithWin(1))
		h.Execute(&ExpectNoSegment{})
		h.Execute((&AckReceived{Ackno: isn.Add(4)}).WithWin(1))
		h.Execute((&ExpectSegment{}).WithPayloadSize(0).WithSeqno(isn.Add(4)).WithFIN(true))
	})

	// Test 11: MAX_PAYLOAD_SIZE limits payload only
	t.Run("max-payload-size-limits-payload-only", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw
		rto := uint16(30 + rd.Intn(9971)) // uniform_int_distribution<uint16_t>{30, 10000}
		cfg.RTTimeout = rto

		niceChars := "abcdefghijklmnopqrstuvwxyz"
		bigString := ""
		maxPayloadSize := uint(tcp.NewTCPConfig().MaxPayloadSize)
		for i := uint(0); i < maxPayloadSize; i++ {
			bigString += string(niceChars[rd.Intn(len(niceChars))])
		}

		h := NewHarness(t, "MAX_PAYLOAD_SIZE limits payload only", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute((&WriteBytes{Data: bigString}).WithEndInput(true))
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(40000))
		h.Execute((&ExpectSegment{}).
			WithPayloadSize(int(maxPayloadSize)).
			WithData(bigString).
			WithSeqno(isn.Add(1)).
			WithFIN(true))
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummaryFinSent})
		h.Execute(&AckReceived{Ackno: isn.Add(2 + uint32(maxPayloadSize))})
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummaryFinAcked})
	})

	// Test 12: When filling window, treat a '0' window size as equal to '1' but don't back off RTO
	t.Run("zero-window-treated-as-one", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw
		rto := uint16(30 + rd.Intn(9971)) // uniform_int_distribution<uint16_t>{30, 10000}
		cfg.RTTimeout = rto

		h := NewHarness(t, "When filling window, treat a '0' window size as equal to '1' but don't back off RTO", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute(&WriteBytes{Data: "abc"})
		h.Execute(&ExpectNoSegment{})
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(0))
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynAcked})
		h.Execute((&ExpectSegment{}).WithPayloadSize(1).WithData("a").WithSeqno(isn.Add(1)).WithNoFlags())
		h.Execute(&Close{})
		h.Execute(&ExpectNoSegment{})

		for i := 0; i < 5; i++ {
			h.Execute(&Tick{MS: uint64(rto - 1)})
			h.Execute(&ExpectNoSegment{})
			h.Execute(&Tick{MS: 1})
			h.Execute((&ExpectSegment{}).WithPayloadSize(1).WithData("a").WithSeqno(isn.Add(1)).WithNoFlags())
		}

		h.Execute((&AckReceived{Ackno: isn.Add(2)}).WithWin(0))
		h.Execute((&ExpectSegment{}).WithPayloadSize(1).WithData("b").WithSeqno(isn.Add(2)).WithNoFlags())

		for i := 0; i < 5; i++ {
			h.Execute(&Tick{MS: uint64(rto - 1)})
			h.Execute(&ExpectNoSegment{})
			h.Execute(&Tick{MS: 1})
			h.Execute((&ExpectSegment{}).WithPayloadSize(1).WithData("b").WithSeqno(isn.Add(2)).WithNoFlags())
		}

		h.Execute((&AckReceived{Ackno: isn.Add(3)}).WithWin(0))
		h.Execute((&ExpectSegment{}).WithPayloadSize(1).WithData("c").WithSeqno(isn.Add(3)).WithNoFlags())

		for i := 0; i < 5; i++ {
			h.Execute(&Tick{MS: uint64(rto - 1)})
			h.Execute(&ExpectNoSegment{})
			h.Execute(&Tick{MS: 1})
			h.Execute((&ExpectSegment{}).WithPayloadSize(1).WithData("c").WithSeqno(isn.Add(3)).WithNoFlags())
		}

		h.Execute((&AckReceived{Ackno: isn.Add(4)}).WithWin(0))
		h.Execute((&ExpectSegment{}).WithPayloadSize(0).WithData("").WithSeqno(isn.Add(4)).WithFIN(true))

		for i := 0; i < 5; i++ {
			h.Execute(&Tick{MS: uint64(rto - 1)})
			h.Execute(&ExpectNoSegment{})
			h.Execute(&Tick{MS: 1})
			h.Execute((&ExpectSegment{}).WithPayloadSize(0).WithData("").WithSeqno(isn.Add(4)).WithFIN(true))
		}
	})

	// Test 13: Unlike a zero-size window, a full window of nonzero size should be respected
	t.Run("full-nonzero-window-respected", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw
		rto := uint16(30 + rd.Intn(9971)) // uniform_int_distribution<uint16_t>{30, 10000}
		cfg.RTTimeout = rto

		h := NewHarness(t, "Unlike a zero-size window, a full window of nonzero size should be respected", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute(&WriteBytes{Data: "abc"})
		h.Execute(&ExpectNoSegment{})
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(1))
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynAcked})
		h.Execute((&ExpectSegment{}).WithPayloadSize(1).WithData("a").WithSeqno(isn.Add(1)).WithNoFlags())
		h.Execute(&Tick{MS: uint64(rto - 1)})
		h.Execute(&ExpectNoSegment{})
		h.Execute(&Tick{MS: 1})
		h.Execute((&ExpectSegment{}).WithPayloadSize(1).WithData("a").WithSeqno(isn.Add(1)).WithNoFlags())

		h.Execute(&Close{})

		h.Execute(&Tick{MS: uint64(2*rto - 1)})
		h.Execute(&ExpectNoSegment{})
		h.Execute(&Tick{MS: 1})
		h.Execute((&ExpectSegment{}).WithPayloadSize(1).WithData("a").WithSeqno(isn.Add(1)).WithNoFlags())

		h.Execute(&Tick{MS: uint64(4*rto - 1)})
		h.Execute(&ExpectNoSegment{})
		h.Execute(&Tick{MS: 1})
		h.Execute((&ExpectSegment{}).WithPayloadSize(1).WithData("a").WithSeqno(isn.Add(1)).WithNoFlags())

		h.Execute((&AckReceived{Ackno: isn.Add(2)}).WithWin(3))
		h.Execute((&ExpectSegment{}).WithPayloadSize(2).WithData("bc").WithSeqno(isn.Add(2)).WithFIN(true))
	})

	// Test 14: Repeated ACKs and outdated ACKs are harmless
	t.Run("repeated-and-outdated-acks-harmless", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw
		rto := uint16(30 + rd.Intn(9971)) // uniform_int_distribution<uint16_t>{30, 10000}
		cfg.RTTimeout = rto

		h := NewHarness(t, "Repeated ACKs and outdated ACKs are harmless", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(1000))
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynAcked})
		h.Execute(&WriteBytes{Data: "abcdefg"})
		h.Execute((&ExpectSegment{}).WithPayloadSize(7).WithData("abcdefg").WithSeqno(isn.Add(1)))
		h.Execute((&AckReceived{Ackno: isn.Add(8)}).WithWin(1000))
		h.Execute(&ExpectNoSegment{})
		h.Execute((&AckReceived{Ackno: isn.Add(8)}).WithWin(1000))
		h.Execute((&AckReceived{Ackno: isn.Add(8)}).WithWin(1000))
		h.Execute((&AckReceived{Ackno: isn.Add(8)}).WithWin(1000))
		h.Execute(&ExpectNoSegment{})
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(1000))
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(1000))
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(1000))
		h.Execute(&ExpectNoSegment{})
		h.Execute((&WriteBytes{Data: "ijkl"}).WithEndInput(true))
		h.Execute((&ExpectSegment{}).WithPayloadSize(4).WithData("ijkl").WithSeqno(isn.Add(8)).WithFIN(true))
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(1000))
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(1000))
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(1000))
		h.Execute((&AckReceived{Ackno: isn.Add(8)}).WithWin(1000))
		h.Execute((&AckReceived{Ackno: isn.Add(8)}).WithWin(1000))
		h.Execute((&AckReceived{Ackno: isn.Add(8)}).WithWin(1000))
		h.Execute((&AckReceived{Ackno: isn.Add(12)}).WithWin(1000))
		h.Execute((&AckReceived{Ackno: isn.Add(12)}).WithWin(1000))
		h.Execute((&AckReceived{Ackno: isn.Add(12)}).WithWin(1000))
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(1000))
		h.Execute(&Tick{MS: uint64(5 * rto)})
		h.Execute((&ExpectSegment{}).WithPayloadSize(4).WithData("ijkl").WithSeqno(isn.Add(8)).WithFIN(true))
		h.Execute(&ExpectNoSegment{})
		h.Execute((&AckReceived{Ackno: isn.Add(13)}).WithWin(1000))
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(1000))
		h.Execute(&Tick{MS: uint64(5 * rto)})
		h.Execute(&ExpectNoSegment{})
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummaryFinAcked})
	})
}
