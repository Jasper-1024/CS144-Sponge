package sender

import (
	"sponge-go/bytestream"
	"sponge-go/tcp"
	"sponge-go/wrapping"
	"sync"
)

// payloadPool is a sync.Pool for reusing payload buffers
var payloadPool = sync.Pool{
	New: func() any {
		buf := make([]byte, 1452) // Max TCP payload size
		return &buf
	},
}

// TCPSender represents the "sender" part of a TCP implementation.
//
// Accepts a ByteStream, divides it up into segments and sends the
// segments, keeps track of which segments are still in-flight,
// maintains the Retransmission Timer, and retransmits in-flight
// segments if the retransmission timer expires.
type TCPSender struct {
	isn                          wrapping.WrappingInt32 // Our initial sequence number, the number for our SYN
	segmentsOut                  chan *tcp.TCPSegment   // Outbound queue of segments that the TCPSender wants sent
	initialRetransmissionTimeout uint                   // Initial retransmission timeout (matches C++ unsigned int)
	stream                       *bytestream.ByteStream // Outgoing stream of bytes that have not yet been sent
	nextSeqno                    uint64                 // The (absolute) sequence number for the next byte to be sent

	outstanding        []*tcp.TCPSegment // Outstanding (unacknowledged) segments
	bytesInFlight      int               // Cached bytes in flight (避免每次遍历)
	windowSize         uint16            // Receiver's advertised window size
	consecutiveRetrans uint              // Number of consecutive retransmissions
	maxPayloadSize     int               // Cached max payload size (1452 bytes)

	// Retransmission timer state
	timer struct {
		running bool   // Whether the timer is running
		elapsed uint64 // Time elapsed since timer start (ms)
		rto     uint   // Current retransmission timeout value (matches C++ unsigned int)
	}
}

// NewTCPSender creates a new TCPSender
//
// Parameters:
//   - capacity: the capacity of the outgoing byte stream
//   - retxTimeout: the initial amount of time to wait before retransmitting
//     the oldest outstanding segment
//   - fixedISN: the Initial Sequence Number to use, if set (otherwise uses a random ISN)
func NewTCPSender(capacity int, retxTimeout uint16, fixedISN *wrapping.WrappingInt32) *TCPSender {
	var isn wrapping.WrappingInt32
	if fixedISN != nil {
		isn = *fixedISN
	} else {
		// Generate random ISN (for production use)
		isn = wrapping.NewWrappingInt32(0)
	}

	s := &TCPSender{
		isn:                          isn,
		segmentsOut:                  make(chan *tcp.TCPSegment, 100),
		initialRetransmissionTimeout: uint(retxTimeout),
		stream:                       bytestream.NewByteStream(capacity),
		nextSeqno:                    0,
		outstanding:                  make([]*tcp.TCPSegment, 0),
		windowSize:                   1, // Zero window probing: treat 0 as 1
		consecutiveRetrans:           0,
		maxPayloadSize:               1452, // Cached to avoid repeated config creation
	}

	// Initialize timer state
	s.timer.running = false
	s.timer.elapsed = 0
	s.timer.rto = uint(retxTimeout) // Convert uint16 parameter to uint

	return s
}

// StreamIn returns the outgoing byte stream (for writing)
func (s *TCPSender) StreamIn() *bytestream.ByteStream {
	return s.stream
}

// FillWindow creates and sends segments to fill as much of the window as possible
//
// This method should:
// 1. Send a SYN segment if one hasn't been sent yet
// 2. Read from the stream and create data segments that fit in the window
// 3. Send a FIN segment if the stream has ended and space is available
// 4. Respect the receiver's window size
// 5. Track all sent segments for potential retransmission
func (s *TCPSender) FillWindow() {
	// Calculate effective window (zero window probing: treat 0 as 1)
	effectiveWin := s.windowSize
	if effectiveWin == 0 {
		effectiveWin = 1
	}

	// Available window = window size - bytes in flight
	available := int(effectiveWin) - s.BytesInFlight()

	// === Phase 1: Send SYN ===
	if s.nextSeqno == 0 {
		seg := tcp.NewTCPSegment()
		seg.Header().Seqno = s.NextSeqno()
		seg.Header().SYN = true

		s.sendSegment(seg)
		s.nextSeqno = 1
		return
	}

	// === Phase 2: Send data ===
	for available > 0 && !s.stream.BufferEmpty() {
		// Calculate payload size: min(available, MAX_PAYLOAD_SIZE, stream buffer)
		payloadSize := min(available, s.maxPayloadSize, s.stream.BufferSize())

		// Read data from stream
		payload, _ := s.stream.Peek(payloadSize)

		// Get buffer from pool and copy data
		bufPtr := payloadPool.Get().(*[]byte)
		buf := (*bufPtr)[:payloadSize]
		copy(buf, payload)

		s.stream.Pop(len(payload))

		// Create segment
		seg := tcp.NewTCPSegment()
		seg.Header().Seqno = s.NextSeqno()
		seg.SetPayload(buf)

		s.nextSeqno += uint64(len(payload))
		available -= len(payload)

		// === Phase 3a: Try to piggyback FIN ===
		if s.stream.Eof() && available > 0 {
			seg.Header().FIN = true
			s.nextSeqno++
			available--
		}

		s.sendSegment(seg)

		// If FIN was sent, we're done
		if seg.Header().FIN {
			return
		}
	}

	// === Phase 3b: Send FIN only (stream ended but no data to send) ===
	if s.stream.Eof() && available > 0 {
		// Check if FIN already sent by examining if nextSeqno includes it
		// nextSeqno should be: 1 (SYN) + stream.BytesWritten() + 1 (FIN)
		expectedSeqnoWithFin := uint64(1 + s.stream.BytesWritten() + 1)

		if s.nextSeqno < expectedSeqnoWithFin {
			seg := tcp.NewTCPSegment()
			seg.Header().Seqno = s.NextSeqno()
			seg.Header().FIN = true

			s.sendSegment(seg)
			s.nextSeqno++
		}
	}
}

// AckReceived processes a new acknowledgment from the receiver
//
// Parameters:
//   - ackno: The remote receiver's ackno (acknowledgment number)
//   - windowSize: The remote receiver's advertised window size
//
// This method should:
// 1. Check if the ackno acknowledges any new data
// 2. Remove acknowledged segments from the outstanding queue
// 3. Update the window size
// 4. Reset the retransmission timer if new data was acknowledged
// 5. Reset consecutive retransmissions counter if progress was made
func (s *TCPSender) AckReceived(ackno wrapping.WrappingInt32, windowSize uint16) {
	// Convert ackno to absolute sequence number
	absAckno := wrapping.Unwrap(ackno, s.isn, s.nextSeqno)

	// Reject ACKs that acknowledge unsent data
	if absAckno > s.nextSeqno {
		return
	}

	// Update window size (even if ACK is invalid)
	s.windowSize = windowSize

	// Remove acknowledged segments from outstanding queue (in-place deletion)
	writeIdx := 0
	hasNewAck := false

	for readIdx := 0; readIdx < len(s.outstanding); readIdx++ {
		seg := s.outstanding[readIdx]
		segSeqno := wrapping.Unwrap(seg.Header().Seqno, s.isn, s.nextSeqno)
		segLen := seg.LengthInSequenceSpace()
		segEnd := segSeqno + segLen

		if segEnd <= absAckno {
			// Segment is fully acknowledged, discard it and return buffer to pool
			hasNewAck = true
			s.bytesInFlight -= int(segLen)

			// Return payload buffer to pool if it came from pool (cap == 1452)
			payload := seg.Payload()
			if cap(payload) == 1452 && len(payload) > 0 {
				// Reset slice to full capacity before returning to pool
				fullBuf := payload[:cap(payload)]
				payloadPool.Put(&fullBuf)
			}
		} else {
			// Segment not yet acknowledged, keep it at writeIdx
			s.outstanding[writeIdx] = seg
			writeIdx++
		}
	}

	// Truncate outstanding to actual length
	s.outstanding = s.outstanding[:writeIdx]

	// If new data was acknowledged (progress made)
	if hasNewAck {
		// Reset RTO to initial value
		s.timer.rto = s.initialRetransmissionTimeout

		// Reset consecutive retransmissions counter
		s.consecutiveRetrans = 0

		// Manage timer
		if len(s.outstanding) > 0 {
			// Still have outstanding segments, restart timer
			s.timer.elapsed = 0
		} else {
			// All segments acknowledged, stop timer
			s.timer.running = false
			s.timer.elapsed = 0
		}
	}

	// Try to send more data
	s.FillWindow()
}

// SendEmptySegment generates an empty-payload segment (useful for creating empty ACK segments)
//
// This is different from fill_window - it creates a segment with the current seqno
// but doesn't advance next_seqno or add to outstanding segments (since it has no data).
func (s *TCPSender) SendEmptySegment() {
	seg := tcp.NewTCPSegment()
	seg.Header().Seqno = s.NextSeqno()
	// No payload, no SYN/FIN flags, doesn't occupy sequence space
	select {
	case s.segmentsOut <- seg:
	default:
		// Channel full - should not happen with buffer=100
	}
	// Not added to outstanding segments
}

// Tick notifies the TCPSender of the passage of time
//
// Parameters:
//   - msSinceLastTick: the number of milliseconds since the last call to this method
//
// This method should:
//  1. Update the retransmission timer
//  2. If the timer has expired and there are outstanding segments:
//     a. Retransmit the earliest outstanding segment
//     b. Increment consecutive retransmissions counter
//     c. Double the RTO (exponential backoff), unless window size was zero
//     d. Restart the timer
func (s *TCPSender) Tick(msSinceLastTick uint64) {
	// Timer not running, nothing to do
	if !s.timer.running {
		return
	}

	// Increment timer
	s.timer.elapsed += msSinceLastTick

	// Check if timeout occurred
	if s.timer.elapsed < uint64(s.timer.rto) {
		return
	}

	// No outstanding segments, stop timer
	if len(s.outstanding) == 0 {
		s.timer.running = false
		return
	}

	// Timeout: retransmit the earliest outstanding segment
	oldestSeg := s.outstanding[0]
	select {
	case s.segmentsOut <- oldestSeg:
	default:
		// Channel full
	}

	// Increment consecutive retransmissions counter
	s.consecutiveRetrans++

	// Exponential backoff (only if window size > 0)
	if s.windowSize > 0 {
		s.timer.rto *= 2
	}

	// Restart timer
	s.timer.elapsed = 0
}

// BytesInFlight returns the number of bytes that have been sent but not yet acknowledged
//
// Note: count is in "sequence space," i.e. SYN and FIN each count for one byte
// (see TCPSegment::length_in_sequence_space())
func (s *TCPSender) BytesInFlight() int {
	return s.bytesInFlight
}

// ConsecutiveRetransmissions returns the number of consecutive retransmissions that have occurred in a row
func (s *TCPSender) ConsecutiveRetransmissions() uint {
	return s.consecutiveRetrans
}

// SegmentsOut returns the TCPSegments that the TCPSender has enqueued for transmission.
//
// Note: These must be dequeued and sent by the TCPConnection,
// which will need to fill in the fields that are set by the TCPReceiver
// (ackno and window size) before sending.
func (s *TCPSender) SegmentsOut() []*tcp.TCPSegment {
	result := make([]*tcp.TCPSegment, 0)
	for {
		select {
		case seg := <-s.segmentsOut:
			result = append(result, seg)
		default:
			return result
		}
	}
}

// NextSeqnoAbsolute returns the absolute seqno for the next byte to be sent
func (s *TCPSender) NextSeqnoAbsolute() uint64 {
	return s.nextSeqno
}

// NextSeqno returns the relative seqno for the next byte to be sent
func (s *TCPSender) NextSeqno() wrapping.WrappingInt32 {
	return wrapping.Wrap(s.nextSeqno, s.isn)
}

// sendSegment adds a segment to the outbound queue and outstanding segments,
// and starts the retransmission timer if not already running
func (s *TCPSender) sendSegment(seg *tcp.TCPSegment) {
	select {
	case s.segmentsOut <- seg:
	default:
		// Channel full
	}
	s.outstanding = append(s.outstanding, seg)
	s.bytesInFlight += int(seg.LengthInSequenceSpace())

	// Start timer if not already running
	if !s.timer.running {
		s.timer.running = true
		s.timer.elapsed = 0
	}
}
