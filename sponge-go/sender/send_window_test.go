package sender

import (
	"math/rand"
	"sponge-go/tcp"
	"sponge-go/wrapping"
	"strings"
	"testing"
	"time"
)

// TestSendWindow tests window management scenarios
// C++ Original: tests/send_window.cc
func TestSendWindow(t *testing.T) {
	rd := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Test 1: Initial receiver advertised window is respected
	t.Run("initial-window-respected", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw

		h := NewHarness(t, "Initial receiver advertised window is respected", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(4))
		h.Execute(&ExpectNoSegment{})
		h.Execute(&WriteBytes{Data: "abcdefg"})
		h.Execute((&ExpectSegment{}).WithNoFlags().WithData("abcd"))
		h.Execute(&ExpectNoSegment{})
	})

	// Test 2: Immediate window is respected
	t.Run("immediate-window-respected", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw

		h := NewHarness(t, "Immediate window is respected", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(6))
		h.Execute(&ExpectNoSegment{})
		h.Execute(&WriteBytes{Data: "abcdefg"})
		h.Execute((&ExpectSegment{}).WithNoFlags().WithData("abcdef"))
		h.Execute(&ExpectNoSegment{})
	})

	// Test 3: Window tests (randomized)
	t.Run("random-window-tests", func(t *testing.T) {
		const minWin = 5
		const maxWin = 100
		const nReps = 1000
		for i := 0; i < nReps; i++ {
			winLen := minWin + rd.Intn(maxWin-minWin)
			cfg := tcp.NewTCPConfig()
			isn := wrapping.NewWrappingInt32(rd.Uint32())
			isnRaw := isn.RawValue()
			cfg.FixedISN = &isnRaw

			h := NewHarness(t, "Window "+string(rune('0'+i)), cfg)
			h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
			h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(uint16(winLen)))
			h.Execute(&ExpectNoSegment{})
			h.Execute(&WriteBytes{Data: strings.Repeat("a", 2*nReps)})
			h.Execute((&ExpectSegment{}).WithNoFlags().WithPayloadSize(winLen))
			h.Execute(&ExpectNoSegment{})
		}
	})

	// Test 4: Window growth is exploited
	t.Run("window-growth-exploited", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw

		h := NewHarness(t, "Window growth is exploited", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(4))
		h.Execute(&ExpectNoSegment{})
		h.Execute(&WriteBytes{Data: "0123456789"})
		h.Execute((&ExpectSegment{}).WithNoFlags().WithData("0123"))
		h.Execute((&AckReceived{Ackno: isn.Add(5)}).WithWin(5))
		h.Execute((&ExpectSegment{}).WithNoFlags().WithData("45678"))
		h.Execute(&ExpectNoSegment{})
	})

	// Test 5: FIN flag occupies space in window
	t.Run("fin-occupies-window-space", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw

		h := NewHarness(t, "FIN flag occupies space in window", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(7))
		h.Execute(&ExpectNoSegment{})
		h.Execute(&WriteBytes{Data: "1234567"})
		h.Execute(&Close{})
		h.Execute((&ExpectSegment{}).WithNoFlags().WithData("1234567"))
		h.Execute(&ExpectNoSegment{}) // window is full
		h.Execute((&AckReceived{Ackno: isn.Add(8)}).WithWin(1))
		h.Execute((&ExpectSegment{}).WithFIN(true).WithData(""))
		h.Execute(&ExpectNoSegment{})
	})

	// Test 6: FIN flag occupies space in window (part II)
	t.Run("fin-occupies-window-space-part2", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw

		h := NewHarness(t, "FIN flag occupies space in window (part II)", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(7))
		h.Execute(&ExpectNoSegment{})
		h.Execute(&WriteBytes{Data: "1234567"})
		h.Execute(&Close{})
		h.Execute((&ExpectSegment{}).WithNoFlags().WithData("1234567"))
		h.Execute(&ExpectNoSegment{}) // window is full
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(8))
		h.Execute((&ExpectSegment{}).WithFIN(true).WithData(""))
		h.Execute(&ExpectNoSegment{})
	})

	// Test 7: Piggyback FIN in segment when space is available
	t.Run("piggyback-fin", func(t *testing.T) {
		cfg := tcp.NewTCPConfig()
		isn := wrapping.NewWrappingInt32(rd.Uint32())
		isnRaw := isn.RawValue()
		cfg.FixedISN = &isnRaw

		h := NewHarness(t, "Piggyback FIN in segment when space is available", cfg)
		h.Execute((&ExpectSegment{}).WithNoFlags().WithSYN(true).WithPayloadSize(0).WithSeqno(isn))
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(3))
		h.Execute(&ExpectNoSegment{})
		h.Execute(&WriteBytes{Data: "1234567"})
		h.Execute(&Close{})
		h.Execute((&ExpectSegment{}).WithNoFlags().WithData("123"))
		h.Execute(&ExpectNoSegment{}) // window is full
		h.Execute((&AckReceived{Ackno: isn.Add(1)}).WithWin(8))
		h.Execute((&ExpectSegment{}).WithFIN(true).WithData("4567"))
		h.Execute(&ExpectNoSegment{})
	})
}
