package connection

import (
	"math/rand"
	"testing"
	"time"

	"sponge-go/tcp"
	"sponge-go/wrapping"
)

// Helper function to check segment (replaces check_segment from fsm_retx.hh)
func checkSegment(t *testing.T, h *TCPTestHarness, data string, multiple bool) {
	h.ExpectSegment(CombineCheckers(
		WithACK(true),
		WithPayloadSize(len(data)),
		WithData(data),
	))
	if !multiple {
		h.ExpectNoSegment()
	}
}

func TestFsmRetx(t *testing.T) {
	t.Skip("Skipping strict retx test - C++ only runs relaxed version")

	cfg := *tcp.NewTCPConfig() // Use NewTCPConfig() to get proper defaults
	cfg.RecvCapacity = 65000   // Override with test-specific value
	rd := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Single segment re-transmit
	t.Run("test-1", func(t *testing.T) {
		txAckno := wrapping.NewWrappingInt32(uint32(rd.Uint64()))
		h := InEstablished(t, cfg, txAckno.Sub(1), txAckno.Sub(1))

		data := "asdf"
		written := len(data)
		h.Write([]byte(data), &written)
		h.Tick(1)

		checkSegment(t, h, data, false)

		h.Tick(uint64(cfg.RTTimeout - 2))
		h.ExpectNoSegment()

		h.Tick(2)
		checkSegment(t, h, data, false)

		h.Tick(uint64(10*cfg.RTTimeout + 100))
		checkSegment(t, h, data, false)

		for i := uint(2); i < cfg.MaxRetxAttempts; i++ {
			h.Tick(uint64((cfg.RTTimeout << i) - uint16(i)))
			h.ExpectNoSegment()
			h.Tick(uint64(i))
			checkSegment(t, h, data, false)
		}

		h.ExpectState(ESTABLISHED)

		h.Tick(1 + uint64(cfg.RTTimeout<<cfg.MaxRetxAttempts))
		h.ExpectState(RESET)
		h.ExpectOneSegment(CombineCheckers(
			WithRST(true),
			WithACK(false),
			WithSeqno(txAckno),
		))
	})
}
