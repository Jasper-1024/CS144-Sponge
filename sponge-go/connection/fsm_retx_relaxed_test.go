package connection

import (
	"math/rand"
	"testing"
	"time"

	"sponge-go/tcp"
	"sponge-go/wrapping"
)

func TestFsmRetxRelaxed(t *testing.T) {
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
			// Fix: cast to uint64 to avoid overflow when i >= 7
			h.Tick((uint64(cfg.RTTimeout) << i) - uint64(i))
			h.ExpectNoSegment()
			h.Tick(uint64(i))
			checkSegment(t, h, data, false)
		}

		h.ExpectState(ESTABLISHED)

		// Fix: cast to uint64 to avoid overflow
		h.Tick(1 + (uint64(cfg.RTTimeout) << cfg.MaxRetxAttempts))
		h.ExpectState(RESET)
		h.ExpectOneSegment(WithRST(true))
	})
}
