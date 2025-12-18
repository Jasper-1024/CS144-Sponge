package connection

import (
	"math"
	"math/rand"
	"testing"
	"time"

	"sponge-go/tcp"
	"sponge-go/wrapping"
)

const FsmLoopbackNREPS = 64

func TestFsmLoopback(t *testing.T) {
	cfg := tcp.TCPConfig{
		RecvCapacity: 65000,
	}

	rd := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Loop segments back into the same FSM
	for repNo := uint(0); repNo < FsmLoopbackNREPS; repNo++ {
		t.Run("loopback", func(t *testing.T) {
			rxOffset := wrapping.NewWrappingInt32(uint32(rd.Uint64()))
			h := InEstablished(t, cfg, rxOffset.Sub(1), rxOffset.Sub(1))
			h.SendACK(rxOffset, rxOffset, ptrUint16(65000))

			// Generate random data
			data := make([]byte, cfg.RecvCapacity)
			for i := range data {
				data[i] = byte(rd.Intn(256))
			}
			d := string(data)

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
				h.ExpectBytesInFlight(length)

				h.ExpectSegmentAvailable()

				maxPayloadSize := 1452 // tcp.TCPConfig default MaxPayloadSize
				nSegments := int(math.Ceil(float64(length) / float64(maxPayloadSize)))
				bytesRemaining := length

				// Transfer the data segments
				for i := 0; i < nSegments; i++ {
					expectedSize := bytesRemaining
					if expectedSize > maxPayloadSize {
						expectedSize = maxPayloadSize
					}

					seg := h.ExpectSegment(WithPayloadSize(expectedSize))
					bytesRemaining -= expectedSize
					h.SendSegment(seg)
					h.Tick(1)
				}

				// Transfer the (bare) ack segments
				for i := 0; i < nSegments; i++ {
					seg := h.ExpectSegment(CombineCheckers(
						WithACK(true),
						WithPayloadSize(0),
					))
					h.SendSegment(seg)
					h.Tick(1)
				}
				h.ExpectNoSegment()

				h.ExpectBytesInFlight(0)

				sendoff += length
			}

			h.ExpectData(d)
		})
	}
}

func ptrUint16(v uint16) *uint16 {
	return &v
}
