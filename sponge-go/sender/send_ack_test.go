package sender

import (
	"math/rand"
	"sponge-go/tcp"
	"sponge-go/wrapping"
	"testing"
	"time"
)

// TestSendAck tests ACK handling scenarios
// C++ Original: tests/send_ack.cc
func TestSendAck(t *testing.T) {
	rd := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Test 1: Repeat ACK is ignored
	t.Run("repeat-ack-ignored", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw

		h := NewHarness(t, "Repeat ACK is ignored", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute(&ExpectNoSegment{})
		h.Execute(&AckReceived{Ackno: isn.Add(1)})
		h.Execute(&WriteBytes{Data: "a"})
		h.Execute((&ExpectSegment{}).WithNoFlags().WithData("a"))
		h.Execute(&ExpectNoSegment{})
		h.Execute(&AckReceived{Ackno: isn.Add(1)})
		h.Execute(&ExpectNoSegment{})
	})

	// Test 2: Old ACK is ignored
	t.Run("old-ack-ignored", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw

		h := NewHarness(t, "Old ACK is ignored", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute(&ExpectNoSegment{})
		h.Execute(&AckReceived{Ackno: isn.Add(1)})
		h.Execute(&WriteBytes{Data: "a"})
		h.Execute((&ExpectSegment{}).WithNoFlags().WithData("a"))
		h.Execute(&ExpectNoSegment{})
		h.Execute(&AckReceived{Ackno: isn.Add(2)})
		h.Execute(&ExpectNoSegment{})
		h.Execute(&WriteBytes{Data: "b"})
		h.Execute((&ExpectSegment{}).WithNoFlags().WithData("b"))
		h.Execute(&ExpectNoSegment{})
		h.Execute(&AckReceived{Ackno: isn.Add(1)})
		h.Execute(&ExpectNoSegment{})
	})

	// Test 3: Impossible ackno (beyond next seqno) is ignored
	// credit for test: Jared Wasserman (2020)
	t.Run("impossible-ackno-ignored", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw

		h := NewHarness(t, "Impossible ackno (beyond next seqno) is ignored", cfg)
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynSent})
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		win := uint16(1000)
		h.Execute((&AckReceived{Ackno: isn.Add(2)}).WithWin(win))
		h.Execute(&ExpectState{Expected: tcp.TCPSenderStateSummarySynSent})
	})

	/* remove requirement to send corrective ACK for bad ACK
	t.Run("early-ack-bare-ack", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw

		h := NewHarness(t, "Early ACK results in bare ACK", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute(&ExpectNoSegment{})
		h.Execute(&AckReceived{Ackno: isn.Add(1)})
		h.Execute(&WriteBytes{Data: "a"})
		h.Execute((&ExpectSegment{}).WithNoFlags().WithData("a"))
		h.Execute(&ExpectNoSegment{})
		h.Execute(&AckReceived{Ackno: isn.Add(17)})
		h.Execute((&ExpectSegment{}).WithSeqno(isn.Add(2)))
		h.Execute(&ExpectNoSegment{})
	})
	*/
}
