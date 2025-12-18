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

	synReceived     bool
	isn             wrapping.WrappingInt32
	finWithoutData  bool // Track if FIN was received without data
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
func (r *TCPReceiver) SegmentReceived(seg *tcp.TCPSegment) {
	//
	// Key requirements:
	// 1. If the SYN flag is set, remember the initial sequence number (ISN)
	// 2. Push any data to the StreamReassembler
	//    - Convert the seqno to absolute seqno (stream index)
	//    - Handle the SYN flag (it occupies one sequence number)
	// 3. If the FIN flag is set, tell the reassembler about the EOF
	//    - The FIN flag also occupies one sequence number
	header := seg.Header()
	if !r.synReceived {
		if !header.SYN {
			return
		}
		r.synReceived = true
		r.isn = header.Seqno
	}

	// Use current stream position as checkpoint for unwrap
	checkpoint := r.reassembler.StreamOut().BytesWritten() + 1
	currAbsSeqno := wrapping.Unwrap(header.Seqno, r.isn, checkpoint)

	// Reject duplicate SYN or segments before SYN
	if currAbsSeqno == 0 && !header.SYN {
		return
	}

	// Calculate stream index: SYN does not occupy stream index
	streamIndex := currAbsSeqno - 1
	if header.SYN {
		streamIndex = currAbsSeqno // SYN segment's data starts at next byte
	}

	// Track if FIN arrives without data
	if header.FIN && len(seg.Payload()) == 0 {
		r.finWithoutData = true
	}

	r.reassembler.PushSubstring(seg.Payload(), streamIndex, header.FIN)
}

// Ackno returns the ackno that should be sent to the peer.
// Returns (zero value, false) if no SYN has been received.
//
// This is the beginning of the receiver's window, or in other words, the sequence number
// of the first byte in the stream that the receiver hasn't received.
func (r *TCPReceiver) Ackno() (wrapping.WrappingInt32, bool) {
	//
	// The ackno should be:
	// - (zero, false) if the SYN hasn't been received yet
	// - ISN + 1 if SYN was received but no data yet
	// - ISN + 1 + (number of bytes written to stream) if data has been received
	// - ISN + 1 + (number of bytes written to stream) + 1 if FIN has been received

	if !r.synReceived {
		return wrapping.WrappingInt32{}, false
	}

	// Base ackno: ISN + 1 (SYN) + bytes written
	absAckno := r.reassembler.StreamOut().BytesWritten() + 1
	if r.reassembler.StreamOut().InputEnded() {
		// FIN occupies one sequence number
		// Exception: FIN without data that arrives after actual data
		// shares sequence number with the last data byte
		if !r.finWithoutData || r.reassembler.StreamOut().BytesWritten() == 0 {
			absAckno += 1
		}
	}
	return wrapping.Wrap(absAckno, r.isn), true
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
