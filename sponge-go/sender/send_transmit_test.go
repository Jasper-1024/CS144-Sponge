package sender

import (
	"math/rand"
	"sponge-go/tcp"
	"sponge-go/wrapping"
	"testing"
	"time"
)

// TestSendTransmit tests data transmission scenarios
// C++ Original: tests/send_transmit.cc
func TestSendTransmit(t *testing.T) {
	rd := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Test 1: Three short writes
	t.Run("three-short-writes", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw

		h := NewHarness(t, "Three short writes", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute(&AckReceived{Ackno: isn.Add(1)})
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynAcked})
		h.Execute(&WriteBytes{Data: "ab"})
		h.Execute((&ExpectSegment{}).WithData("ab").WithSeqno(isn.Add(1)))
		h.Execute(&WriteBytes{Data: "cd"})
		h.Execute((&ExpectSegment{}).WithData("cd").WithSeqno(isn.Add(3)))
		h.Execute(&WriteBytes{Data: "abcd"})
		h.Execute((&ExpectSegment{}).WithData("abcd").WithSeqno(isn.Add(5)))
		h.Execute(&ExpectSeqno{Expected: isn.Add(9)})
		h.Execute(&ExpectBytesInFlight{Expected: 8})
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynAcked})
	})

	// Test 2: Many short writes, continuous acks
	t.Run("many-short-writes-continuous-acks", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw

		h := NewHarness(t, "Many short writes, continuous acks", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute(&AckReceived{Ackno: isn.Add(1)})
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynAcked})
		maxBlockSize := uint32(10)
		nRounds := uint32(10000)
		bytesSent := uint32(0)
		for i := uint32(0); i < nRounds; i++ {
			blockSize := uint32(1 + rd.Intn(int(maxBlockSize)))
			var data string
			for j := uint32(0); j < blockSize; j++ {
				c := byte('a' + ((i + j) % 26))
				data += string(c)
			}
			h.Execute(&ExpectSeqno{Expected: isn.Add(bytesSent + 1)})
			h.Execute(&WriteBytes{Data: data})
			bytesSent += blockSize
			h.Execute(&ExpectBytesInFlight{Expected: int(blockSize)})
			h.Execute((&ExpectSegment{}).WithSeqno(isn.Add(1 + bytesSent - blockSize)).WithData(data))
			h.Execute(&ExpectNoSegment{})
			h.Execute(&AckReceived{Ackno: isn.Add(1 + bytesSent)})
		}
	})

	// Test 3: Many short writes, ack at end
	t.Run("many-short-writes-ack-at-end", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw

		h := NewHarness(t, "Many short writes, ack at end", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(65000))
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynAcked})
		maxBlockSize := uint32(10)
		nRounds := uint32(1000)
		bytesSent := uint32(0)
		for i := uint32(0); i < nRounds; i++ {
			blockSize := uint32(1 + rd.Intn(int(maxBlockSize)))
			var data string
			for j := uint32(0); j < blockSize; j++ {
				c := byte('a' + ((i + j) % 26))
				data += string(c)
			}
			h.Execute(&ExpectSeqno{Expected: isn.Add(bytesSent + 1)})
			h.Execute(&WriteBytes{Data: data})
			bytesSent += blockSize
			h.Execute(&ExpectBytesInFlight{Expected: int(bytesSent)})
			h.Execute((&ExpectSegment{}).WithSeqno(isn.Add(1 + bytesSent - blockSize)).WithData(data))
			h.Execute(&ExpectNoSegment{})
		}
		h.Execute(&ExpectBytesInFlight{Expected: int(bytesSent)})
		h.Execute(&AckReceived{Ackno: isn.Add(1 + bytesSent)})
		h.Execute(&ExpectBytesInFlight{Expected: 0})
	})

	// Test 4: Window filling
	t.Run("window-filling", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw

		h := NewHarness(t, "Window filling", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(3))
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynAcked})
		h.Execute(&WriteBytes{Data: "01234567"})
		h.Execute(&ExpectBytesInFlight{Expected: 3})
		h.Execute((&ExpectSegment{}).WithData("012"))
		h.Execute(&ExpectNoSegment{})
		h.Execute(&ExpectSeqno{Expected: isn.Add(1 + 3)})
		h.Execute((&AckReceived{Ackno: isn.Add(1 + 3)}).WithWin(3))
		h.Execute(&ExpectBytesInFlight{Expected: 3})
		h.Execute((&ExpectSegment{}).WithData("345"))
		h.Execute(&ExpectNoSegment{})
		h.Execute(&ExpectSeqno{Expected: isn.Add(1 + 6)})
		h.Execute((&AckReceived{Ackno: isn.Add(1 + 6)}).WithWin(3))
		h.Execute(&ExpectBytesInFlight{Expected: 2})
		h.Execute((&ExpectSegment{}).WithData("67"))
		h.Execute(&ExpectNoSegment{})
		h.Execute(&ExpectSeqno{Expected: isn.Add(1 + 8)})
		h.Execute((&AckReceived{Ackno: isn.Add(1 + 8)}).WithWin(3))
		h.Execute(&ExpectBytesInFlight{Expected: 0})
		h.Execute(&ExpectNoSegment{})
	})

	// Test 5: Immediate writes respect the window
	t.Run("immediate-writes-respect-window", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw

		h := NewHarness(t, "Immediate writes respect the window", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(3))
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynAcked})
		h.Execute(&WriteBytes{Data: "01"})
		h.Execute(&ExpectBytesInFlight{Expected: 2})
		h.Execute((&ExpectSegment{}).WithData("01"))
		h.Execute(&ExpectNoSegment{})
		h.Execute(&ExpectSeqno{Expected: isn.Add(1 + 2)})
		h.Execute(&WriteBytes{Data: "23"})
		h.Execute(&ExpectBytesInFlight{Expected: 3})
		h.Execute((&ExpectSegment{}).WithData("2"))
		h.Execute(&ExpectNoSegment{})
		h.Execute(&ExpectSeqno{Expected: isn.Add(1 + 3)})
	})
}
