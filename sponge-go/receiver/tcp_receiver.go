package receiver

import (
	"sponge-go/reassembler"
	"sponge-go/tcp"
	"sponge-go/wrapping"
)

// TCPReceiver represents the "receiver" part of a TCP implementation.
//
// Receives and reassembles segments into a ByteStream, and computes
// the acknowledgment number and window size to advertise back to the
// remote TCPSender.
type TCPReceiver struct {
	reassembler *reassembler.StreamReassembler // Data structure for re-assembling bytes
	capacity    int                            // The maximum number of bytes we'll store

	synReceived    bool
	isn            wrapping.WrappingInt32
	finWithoutData bool // Track if FIN was received without data
}

// NewTCPReceiver creates a new TCPReceiver
//
// Parameters:
//   - capacity: the maximum number of bytes that the receiver will
//     store in its buffers at any given time.
func NewTCPReceiver(capacity int) *TCPReceiver {
	return &TCPReceiver{
		reassembler: reassembler.NewStreamReassembler(capacity),
		capacity:    capacity,
	}
}

// SegmentReceived handles an inbound segment
//
// TODO: Your code here
//
// Key requirements:
// 1. If the SYN flag is set, remember the initial sequence number (ISN)
//   - Set synReceived = true
//   - Store the ISN from header.Seqno
//
// 2. If SYN hasn't been received yet and this segment doesn't have SYN, ignore it
//
// 3. Convert the seqno to absolute seqno using wrapping.Unwrap
//   - Use checkpoint = reassembler.StreamOut().BytesWritten() + 1
//
// 4. Calculate the stream index:
//   - For SYN segment: streamIndex = absSeqno (SYN occupies seqno but not stream index)
//   - For data segment: streamIndex = absSeqno - 1 (subtract 1 for SYN)
//
// 5. Push data to the StreamReassembler
//   - Call reassembler.PushSubstring(payload, streamIndex, header.FIN)
//
// 6. Track if FIN arrives without data (for edge case handling)
func (r *TCPReceiver) SegmentReceived(seg *tcp.TCPSegment) {
	panic("not implemented")
}

// Ackno returns the ackno that should be sent to the peer.
// Returns (zero value, false) if no SYN has been received.
//
// This is the beginning of the receiver's window, or in other words, the sequence number
// of the first byte in the stream that the receiver hasn't received.
//
// TODO: Your code here
//
// The ackno should be:
// - (zero, false) if the SYN hasn't been received yet
// - ISN + 1 if SYN was received but no data yet
// - ISN + 1 + (number of bytes written to stream) if data has been received
// - ISN + 1 + (number of bytes written to stream) + 1 if FIN has been received and stream ended
//
// Use wrapping.Wrap to convert absolute ackno to relative ackno
func (r *TCPReceiver) Ackno() (wrapping.WrappingInt32, bool) {
	panic("not implemented")
}

// WindowSize returns the window size that should be sent to the peer.
//
// Operationally: the capacity minus the number of bytes that the
// TCPReceiver is holding in its byte stream (those that have been
// reassembled, but not consumed).
//
// Formally: the difference between (a) the sequence number of
// the first byte that falls after the window (and will not be
// accepted by the receiver) and (b) the sequence number of the
// beginning of the window (the ackno).
func (r *TCPReceiver) WindowSize() int {
	return r.capacity - r.reassembler.StreamOut().BufferSize()
}

// UnassembledBytes returns the number of bytes in the substrings stored
// but not yet reassembled.
func (r *TCPReceiver) UnassembledBytes() int {
	return r.reassembler.UnassembledBytes()
}

// StreamOut returns the reassembled byte stream (for reading)
func (r *TCPReceiver) StreamOut() *reassembler.StreamReassembler {
	return r.reassembler
}
