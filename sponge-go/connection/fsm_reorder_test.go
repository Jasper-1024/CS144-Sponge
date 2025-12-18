package connection

import (
	"math/rand"
	"testing"
	"time"

	"sponge-go/tcp"
	"sponge-go/wrapping"
)

const FsmReorderNREPS = 32

// wrappingLt returns true if a < b in wrapping arithmetic
func wrappingLt(a, b wrapping.WrappingInt32) bool {
	return int32(b.RawValue()-a.RawValue()) > 0
}

// wrappingGt returns true if a > b in wrapping arithmetic
func wrappingGt(a, b wrapping.WrappingInt32) bool {
	return wrappingLt(b, a)
}

func TestFsmReorder(t *testing.T) {
	cfg := tcp.TCPConfig{
		RecvCapacity: 65000,
	}
	rd := rand.New(rand.NewSource(time.Now().UnixNano()))
	maxPayloadSize := 1452 // TCPConfig::MAX_PAYLOAD_SIZE

	// Non-overlapping out-of-order segments
	t.Run("test-1-non-overlapping", func(t *testing.T) {
		for repNo := uint(0); repNo < FsmReorderNREPS; repNo++ {
			rxISN := wrapping.NewWrappingInt32(uint32(rd.Uint64()))
			txISN := wrapping.NewWrappingInt32(uint32(rd.Uint64()))
			h := InEstablished(t, cfg, txISN, rxISN)

			type seqSize struct {
				offset int
				size   int
			}
			var seqSizes []seqSize
			datalen := 0
			for datalen < cfg.RecvCapacity {
				size := 1 + rd.Intn(maxPayloadSize-1)
				if datalen+size > cfg.RecvCapacity {
					size = cfg.RecvCapacity - datalen
				}
				seqSizes = append(seqSizes, seqSize{offset: datalen, size: size})
				datalen += size
			}
			rand.Shuffle(len(seqSizes), func(i, j int) {
				seqSizes[i], seqSizes[j] = seqSizes[j], seqSizes[i]
			})

			data := make([]byte, datalen)
			for i := range data {
				data[i] = byte(rd.Intn(256))
			}
			d := string(data)

			minExpectAckno := rxISN.Add(1)
			maxExpectAckno := rxISN.Add(1)
			for _, ss := range seqSizes {
				h.SendData(rxISN.Add(1).Add(uint32(ss.offset)), txISN.Add(1), []byte(d[ss.offset:ss.offset+ss.size]))
				if uint32(ss.offset) == minExpectAckno.RawValue() {
					minExpectAckno = minExpectAckno.Add(uint32(ss.size))
				}
				maxExpectAckno = maxExpectAckno.Add(uint32(ss.size))

				seg := h.ExpectSegment(WithACK(true))
				segHdr := seg.Header()

				if wrappingLt(segHdr.Ackno, minExpectAckno) || wrappingGt(segHdr.Ackno, maxExpectAckno) {
					t.Fatalf("test 1 failed (rep %d): ack out of expected range", repNo)
				}
			}

			h.Tick(1)
			h.ExpectData(d)
		}
	})

	// Overlapping out-of-order segments
	t.Run("test-2-overlapping", func(t *testing.T) {
		for repNo := uint(0); repNo < FsmReorderNREPS; repNo++ {
			rxISN := wrapping.NewWrappingInt32(uint32(rd.Uint64()))
			txISN := wrapping.NewWrappingInt32(uint32(rd.Uint64()))
			h := InEstablished(t, cfg, txISN, rxISN)

			type seqSize struct {
				offset int
				size   int
			}
			var seqSizes []seqSize
			datalen := 0
			for datalen < cfg.RecvCapacity {
				size := 1 + rd.Intn(maxPayloadSize-1)
				if datalen+size > cfg.RecvCapacity {
					size = cfg.RecvCapacity - datalen
				}
				rem := maxPayloadSize - size
				var offs int
				if rem == 0 {
					offs = 0
				} else if rem == 1 {
					if datalen < 1 {
						offs = datalen
					} else {
						offs = 1
					}
				} else {
					maxOffs := rem - 1
					if datalen < maxOffs {
						maxOffs = datalen
					}
					if maxOffs > 0 {
						offs = 1 + rd.Intn(maxOffs)
					}
					if rem < offs {
						offs = rem
					}
					if datalen < offs {
						offs = datalen
					}
				}
				if size+offs > maxPayloadSize {
					t.Fatalf("test 2 internal error (rep %d): bad payload size", repNo)
				}
				seqSizes = append(seqSizes, seqSize{offset: datalen - offs, size: size + offs})
				datalen += size
			}
			if datalen > cfg.RecvCapacity {
				t.Fatalf("test 2 internal error (rep %d): bad offset sequence", repNo)
			}
			rand.Shuffle(len(seqSizes), func(i, j int) {
				seqSizes[i], seqSizes[j] = seqSizes[j], seqSizes[i]
			})

			data := make([]byte, datalen)
			for i := range data {
				data[i] = byte(rd.Intn(256))
			}
			d := string(data)

			minExpectAckno := rxISN.Add(1)
			maxExpectAckno := rxISN.Add(1)
			for _, ss := range seqSizes {
				h.SendData(rxISN.Add(1).Add(uint32(ss.offset)), txISN.Add(1), []byte(d[ss.offset:ss.offset+ss.size]))
				if ss.offset <= int(minExpectAckno.RawValue()) && ss.offset+ss.size > int(minExpectAckno.RawValue()) {
					minExpectAckno = wrapping.NewWrappingInt32(uint32(ss.size + ss.offset))
				}
				maxExpectAckno = maxExpectAckno.Add(uint32(ss.size)) // really loose because of overlap

				seg := h.ExpectSegment(WithACK(true))
				segHdr := seg.Header()

				if wrappingLt(segHdr.Ackno, minExpectAckno) || wrappingGt(segHdr.Ackno, maxExpectAckno) {
					t.Fatalf("test 2 failed (rep %d): ack out of expected range", repNo)
				}
			}

			h.Tick(1)
			h.ExpectData(d)
		}
	})
}
