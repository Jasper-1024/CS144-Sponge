package connection

import (
	"math/rand"
	"testing"
	"time"

	"sponge-go/tcp"
	"sponge-go/wrapping"
)

const FsmLoopbackWinNREPS = 32

func TestFsmLoopbackWin(t *testing.T) {
	cfg := tcp.TCPConfig{
		RecvCapacity: 65000,
	}

	rd := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Loop segments back in a different order
	for repNo := uint(0); repNo < FsmLoopbackWinNREPS; repNo++ {
		t.Run("loopback-win", func(t *testing.T) {
			rxOffset := wrapping.NewWrappingInt32(uint32(rd.Uint64()))
			h := InEstablished(t, cfg, rxOffset.Sub(1), rxOffset.Sub(1))
			h.SendACK(rxOffset, rxOffset, ptrUint16(65000))

			// Generate random data
			data := make([]byte, cfg.RecvCapacity)
			for i := range data {
				data[i] = byte(rd.Intn(256))
			}
			d := string(data)

			var segs []*tcp.TCPSegment
			sendoff := 0
			for sendoff < len(d) {
				length := len(d) - sendoff
				if maxLen := rd.Intn(8192); maxLen < length {
					length = maxLen
				}
				if length == 0 {
					continue
				}

				written := length
				h.Write([]byte(d[sendoff:sendoff+length]), &written)
				h.Tick(1)

				h.ExpectSegmentAvailable()
				for h.CanRead() {
					seg := h.ExpectSegment(func(seg *tcp.TCPSegment) error { return nil })
					segs = append(segs, seg)
				}
				sendoff += length
			}

			// Resend them in shuffled order
			segIdx := make([]int, len(segs))
			for i := range segIdx {
				segIdx[i] = i
			}
			rand.Shuffle(len(segIdx), func(i, j int) {
				segIdx[i], segIdx[j] = segIdx[j], segIdx[i]
			})

			var acks []*tcp.TCPSegment
			for _, idx := range segIdx {
				h.SendSegment(segs[idx])
				h.Tick(1)
				seg := h.ExpectOneSegment(WithACK(true))
				acks = append(acks, seg)
				h.ExpectNoSegment()
			}

			// Send just the final ack
			h.SendSegment(acks[len(acks)-1])
			h.ExpectNoSegment()

			h.ExpectData(d)
		})
	}
}
