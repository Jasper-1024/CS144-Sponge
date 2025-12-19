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
	bytesInFlight      int               // Cached bytes in flight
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
// TODO: Your code here
//
// This method should:
// 1. Send a SYN segment if one hasn't been sent yet (nextSeqno == 0)
// 2. Read from the stream and create data segments that fit in the window
// 3. Send a FIN segment if the stream has ended and space is available
// 4. Respect the receiver's window size (zero window probing: treat 0 as 1)
// 5. Track all sent segments for potential retransmission
//
// Key considerations:
// - Available window = windowSize - bytesInFlight
// - Payload size = min(available, maxPayloadSize, stream.BufferSize())
// - FIN can be piggybacked on a data segment if there's room
// - Use sendSegment() helper to send and track segments
func (s *TCPSender) FillWindow() {
	panic("not implemented")
}

// AckReceived processes a new acknowledgment from the receiver
//
// Parameters:
//   - ackno: The remote receiver's ackno (acknowledgment number)
//   - windowSize: The remote receiver's advertised window size
//
// TODO: Your code here
//
// This method should:
// 1. Convert ackno to absolute sequence number using wrapping.Unwrap
// 2. Reject ACKs that acknowledge unsent data (absAckno > nextSeqno)
// 3. Update the window size
// 4. Remove acknowledged segments from outstanding queue
// 5. If new data was acknowledged:
//   - Reset RTO to initial value
//   - Reset consecutive retransmissions counter
//   - Restart timer if there are still outstanding segments
//   - Stop timer if all segments acknowledged
//
// 6. Call FillWindow() to send more data
func (s *TCPSender) AckReceived(ackno wrapping.WrappingInt32, windowSize uint16) {
	panic("not implemented")
}

// SendEmptySegment generates an empty-payload segment (useful for creating empty ACK segments)
//
// This is different from FillWindow - it creates a segment with the current seqno
// but doesn't advance nextSeqno or add to outstanding segments (since it has no data).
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
// TODO: Your code here
//
// This method should:
//  1. If timer not running, return immediately
//  2. Increment timer.elapsed by msSinceLastTick
//  3. If timer hasn't expired (elapsed < rto), return
//  4. If no outstanding segments, stop timer and return
//  5. Retransmit the earliest outstanding segment (outstanding[0])
//  6. Increment consecutive retransmissions counter
//  7. Double the RTO (exponential backoff), but only if windowSize > 0
//  8. Restart the timer (elapsed = 0)
func (s *TCPSender) Tick(msSinceLastTick uint64) {
	panic("not implemented")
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
