package connection

import (
	"math/rand"
	"testing"
	"time"

	"sponge-go/tcp"
	"sponge-go/wrapping"
)

const (
	FsmWinsizeNREPS      = 32
	FsmWinsizeMinSwin    = 2048
	FsmWinsizeMaxSwin    = 34816
	FsmWinsizeMinSwinMul = 2
	FsmWinsizeMaxSwinMul = 6
)

func TestFsmWinsize(t *testing.T) {
	rd := rand.New(rand.NewSource(time.Now().UnixNano()))
	cfg := tcp.TCPConfig{
		SendCapacity: FsmWinsizeMaxSwin * FsmWinsizeMaxSwinMul,
	}
	maxPayloadSize := 1452 // TCPConfig::MAX_PAYLOAD_SIZE

	// Test 1: listen -> established -> check advertised winsize -> check sent bytes before ACK
	t.Run("test-1", func(t *testing.T) {
		for repNo := uint(0); repNo < FsmWinsizeNREPS; repNo++ {
			cfg.RecvCapacity = 2048 + rd.Intn(32768)
			seqBase := wrapping.NewWrappingInt32(uint32(rd.Uint64()))
			h := NewTCPTestHarness(t, cfg)

			// Connect
			h.Listen()
			h.SendSYN(seqBase, nil)

			seg := h.ExpectOneSegment(CombineCheckers(
				WithACK(true),
				WithAckno(seqBase.Add(1)),
			))
			segHdr := seg.Header()

			ackBase := segHdr.Seqno

			// ACK
			swin := uint16(FsmWinsizeMinSwin + rd.Intn(FsmWinsizeMaxSwin-FsmWinsizeMinSwin))
			h.SendACK(seqBase.Add(1), ackBase.Add(1), &swin) // adjust send window here

			h.ExpectNoSegment()
			h.ExpectState(ESTABLISHED)

			// Write swin_mul * swin, make sure swin gets sent
			swinMul := FsmWinsizeMinSwinMul + rd.Intn(FsmWinsizeMaxSwinMul-FsmWinsizeMinSwinMul)
			data := make([]byte, swinMul*int(swin))
			for i := range data {
				data[i] = byte(rd.Intn(256))
			}
			d := string(data)
			written := len(d)
			h.Write([]byte(d), &written)
			h.Tick(1)

			dOut := make([]byte, swinMul*int(swin))
			bytesTotal := 0
			for bytesTotal < swinMul*int(swin) {
				h.ExpectSegmentAvailable()
				bytesRead := 0
				for h.CanRead() {
					seg2 := h.ExpectSegment(CombineCheckers(
						WithACK(true),
						WithAckno(seqBase.Add(1)),
					))
					seg2Hdr := seg2.Header()
					bytesRead += len(seg2.Payload())
					seg2First := int(seg2Hdr.Seqno.RawValue() - ackBase.RawValue() - 1)
					copy(dOut[seg2First:], seg2.Payload())
				}
				if bytesRead+maxPayloadSize < int(swin) {
					t.Fatalf("test 1 failed (rep %d): sender did not fill window", repNo)
				}
				h.ExpectBytesInFlight(bytesRead)

				bytesTotal += bytesRead
				h.SendACK(seqBase.Add(1), ackBase.Add(1).Add(uint32(bytesTotal)), &swin)
				h.Tick(1)
			}
			h.ExpectBytesInFlight(0)
			if string(dOut) != d {
				t.Fatalf("test 1 failed (rep %d): data mismatch", repNo)
			}
		}
	})
}
