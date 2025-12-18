package connection

import (
	"fmt"
	"math/rand"
	"testing"
	"time"

	"sponge-go/tcp"
	"sponge-go/wrapping"
)

func TestFsmRetxWin(t *testing.T) {
	cfg := *tcp.NewTCPConfig() // Use NewTCPConfig() to get proper defaults
	cfg.RecvCapacity = 65000   // Override with test-specific value
	rd := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Multiple segments with intervening ack
	t.Run("test-2", func(t *testing.T) {
		txAckno := wrapping.NewWrappingInt32(uint32(rd.Uint64()))
		h := InEstablished(t, cfg, txAckno.Sub(1), txAckno.Sub(1))

		d1 := "asdf"
		d2 := "qwer"
		written1 := len(d1)
		h.Write([]byte(d1), &written1)
		h.Tick(1)
		h.Tick(20)
		written2 := len(d2)
		h.Write([]byte(d2), &written2)
		h.Tick(1)

		h.ExpectSegmentAvailable()

		checkSegment(t, h, d1, true)
		checkSegment(t, h, d2, false)

		h.Tick(uint64(cfg.RTTimeout - 23))
		h.ExpectNoSegment()

		h.Tick(4)
		checkSegment(t, h, d1, false)

		h.Tick(uint64(2*cfg.RTTimeout - 2))
		h.ExpectNoSegment()

		h.SendACK(txAckno, txAckno.Add(4), nil) // make sure RTO timer restarts on successful ACK
		h.Tick(uint64(cfg.RTTimeout - 2))
		h.ExpectNoSegment()
		h.Tick(3)
		checkSegment(t, h, d2, false)
	})

	// Multiple segments without intervening ack
	t.Run("test-3", func(t *testing.T) {
		txAckno := wrapping.NewWrappingInt32(uint32(rd.Uint64()))
		h := InEstablished(t, cfg, txAckno.Sub(1), txAckno.Sub(1))

		d1 := "asdf"
		d2 := "qwer"
		written1 := len(d1)
		h.Write([]byte(d1), &written1)
		h.Tick(1)
		h.Tick(20)
		written2 := len(d2)
		h.Write([]byte(d2), &written2)
		h.Tick(1)

		h.ExpectSegmentAvailable()
		checkSegment(t, h, d1, true)
		checkSegment(t, h, d2, false)

		h.Tick(uint64(cfg.RTTimeout - 23))
		h.ExpectNoSegment()

		h.Tick(4)
		checkSegment(t, h, d1, false)

		h.Tick(uint64(2*cfg.RTTimeout - 2))
		h.ExpectNoSegment()

		h.Tick(3)
		checkSegment(t, h, d1, false)
	})

	// Check that ACK of new data resets exponential backoff and restarts timer
	backoffTest := func(t *testing.T, numBackoffs uint) {
		txAckno := wrapping.NewWrappingInt32(uint32(rd.Uint64()))
		h := InEstablished(t, cfg, txAckno.Sub(1), txAckno.Sub(1))

		d1 := "asdf"
		d2 := "qwer"
		written1 := len(d1)
		h.Write([]byte(d1), &written1)
		h.Tick(1)
		h.Tick(20)
		written2 := len(d2)
		h.Write([]byte(d2), &written2)
		h.Tick(1)

		h.ExpectSegmentAvailable()
		checkSegment(t, h, d1, true)
		checkSegment(t, h, d2, false)

		h.Tick(uint64(cfg.RTTimeout - 23))
		h.ExpectNoSegment()

		h.Tick(4)
		checkSegment(t, h, d1, false)

		for i := uint(1); i < numBackoffs; i++ {
			h.Tick(uint64((cfg.RTTimeout << i) - uint16(i)))
			h.ExpectNoSegment()
			h.Tick(uint64(i))
			checkSegment(t, h, d1, false)
		}

		h.SendACK(txAckno, txAckno.Add(4), nil) // make sure RTO timer restarts on successful ACK
		h.Tick(uint64(cfg.RTTimeout - 2))
		h.ExpectNoSegment()
		h.Tick(3)
		checkSegment(t, h, d2, false)
	}

	for i := uint(0); i < cfg.MaxRetxAttempts; i++ {
		t.Run(fmt.Sprintf("test-4-backoff-%d", i), func(t *testing.T) {
			backoffTest(t, i)
		})
	}
}
