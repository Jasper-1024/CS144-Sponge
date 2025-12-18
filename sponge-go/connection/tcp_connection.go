package connection

import (
	"fmt"

	"sponge-go/reassembler"
	"sponge-go/receiver"
	"sponge-go/sender"
	"sponge-go/tcp"
	"sponge-go/wrapping"
)

// TCPConnection represents a complete endpoint of a TCP connection
//
// The TCPConnection combines a TCPSender and TCPReceiver to implement a
// full-duplex TCP connection. It manages the connection state machine,
// handles incoming segments, generates outgoing segments, and implements
// the TCP state transitions.
type TCPConnection struct {
	cfg                        tcp.TCPConfig
	receiver                   *receiver.TCPReceiver
	sender                     *sender.TCPSender
	segmentsOut                chan *tcp.TCPSegment
	lingerAfterStreamsFinish   bool
	timeSinceLastSegmentRecv   uint64
	isActive                   bool
}

// NewTCPConnection creates a new TCP connection with the given configuration
func NewTCPConnection(cfg tcp.TCPConfig) *TCPConnection {
	// Apply defaults for unset fields (matching C++ behavior)
	if cfg.SendCapacity == 0 {
		if cfg.DefaultCapacity > 0 {
			cfg.SendCapacity = cfg.DefaultCapacity
		} else {
			cfg.SendCapacity = 64000 // DEFAULT_CAPACITY
		}
	}
	if cfg.RecvCapacity == 0 {
		if cfg.DefaultCapacity > 0 {
			cfg.RecvCapacity = cfg.DefaultCapacity
		} else {
			cfg.RecvCapacity = 64000
		}
	}
	if cfg.RTTimeout == 0 {
		if cfg.TimeoutDefault > 0 {
			cfg.RTTimeout = cfg.TimeoutDefault
		} else {
			cfg.RTTimeout = 1000 // TIMEOUT_DFLT
		}
	}
	if cfg.MaxRetxAttempts == 0 {
		cfg.MaxRetxAttempts = 8 // MAX_RETX_ATTEMPTS
	}

	// Convert FixedISN from *uint32 to *wrapping.WrappingInt32
	var fixedISN *wrapping.WrappingInt32
	if cfg.FixedISN != nil {
		isn := wrapping.NewWrappingInt32(*cfg.FixedISN)
		fixedISN = &isn
	}

	return &TCPConnection{
		cfg:                      cfg,
		receiver:                 receiver.NewTCPReceiver(cfg.RecvCapacity),
		sender:                   sender.NewTCPSender(cfg.SendCapacity, cfg.RTTimeout, fixedISN),
		segmentsOut:              make(chan *tcp.TCPSegment, 100),
		lingerAfterStreamsFinish: true,
		timeSinceLastSegmentRecv: 0,
		isActive:                 true,
	}
}

// Connect initiates a connection by sending a SYN segment
//
// TODO: Your code here
// Call sender.FillWindow() to send SYN, then add ACK info to outgoing segments
func (conn *TCPConnection) Connect() {
	panic("not implemented")
}

// Write writes data to the outbound byte stream, and sends it over TCP if possible
// Returns the number of bytes from data that were actually written
//
// TODO: Your code here
// 1. Write data to sender's stream
// 2. Call sender.FillWindow() to generate segments
// 3. Add ACK info to outgoing segments
func (conn *TCPConnection) Write(data []byte) int {
	panic("not implemented")
}

// RemainingOutboundCapacity returns the number of bytes that can be written right now
func (conn *TCPConnection) RemainingOutboundCapacity() int {
	return conn.sender.StreamIn().RemainingCapacity()
}

// EndInputStream shuts down the outbound byte stream (still allows reading incoming data)
//
// TODO: Your code here
// 1. End the sender's input stream
// 2. Call sender.FillWindow() to send FIN
// 3. Add ACK info to outgoing segments
func (conn *TCPConnection) EndInputStream() {
	panic("not implemented")
}

// InboundStream returns the inbound byte stream received from the peer
func (conn *TCPConnection) InboundStream() *reassembler.StreamReassembler {
	return conn.receiver.StreamOut()
}

// BytesInFlight returns number of bytes sent and not yet acknowledged, counting SYN/FIN each as one byte
func (conn *TCPConnection) BytesInFlight() int {
	return conn.sender.BytesInFlight()
}

// UnassembledBytes returns number of bytes not yet reassembled
func (conn *TCPConnection) UnassembledBytes() int {
	return conn.receiver.UnassembledBytes()
}

// TimeSinceLastSegmentReceived returns number of milliseconds since the last segment was received
func (conn *TCPConnection) TimeSinceLastSegmentReceived() uint64 {
	return conn.timeSinceLastSegmentRecv
}

// State summarizes the state of the sender, receiver, and the connection
func (conn *TCPConnection) State() *TCPState {
	return NewTCPState(conn.sender, conn.receiver, conn.isActive, conn.lingerAfterStreamsFinish)
}

// SegmentReceived is called when a new segment has been received from the network
//
// TODO: Your code here
//
// Steps:
// 1. Reset the timer (timeSinceLastSegmentRecv = 0)
// 2. Handle RST segment: call setRstState(false) and return
// 3. Give segment to receiver
// 4. If segment occupies sequence space, we need to send an ACK
// 5. If ACK is set, inform sender via AckReceived
// 6. Handle LISTEN state: if receiver got SYN and sender is closed, call Connect()
// 7. Handle passive CLOSE: if receiver got FIN and sender is SYN_ACKED, set lingerAfterStreamsFinish = false
// 8. Handle passive CLOSE completion: if both streams finished and not lingering, set isActive = false
// 9. Handle keep-alive: if segment has no sequence space at ackno-1, send empty ACK
// 10. Send empty ACK if needed
// 11. Add ACK info to all outgoing segments
func (conn *TCPConnection) SegmentReceived(seg *tcp.TCPSegment) {
	panic("not implemented")
}

// Tick is called periodically when time elapses
//
// TODO: Your code here
//
// Steps:
// 1. Update timeSinceLastSegmentRecv
// 2. Tell sender about time passage
// 3. If too many consecutive retransmissions, send RST and abort
// 4. Add ACK info to any retransmitted segments
// 5. Check if linger period has expired (10 * RTTimeout)
func (conn *TCPConnection) Tick(msSinceLastTick uint64) {
	panic("not implemented")
}

// SegmentsOut returns TCPSegments that the TCPConnection has enqueued for transmission
func (conn *TCPConnection) SegmentsOut() []*tcp.TCPSegment {
	result := make([]*tcp.TCPSegment, 0)
	for {
		select {
		case seg := <-conn.segmentsOut:
			result = append(result, seg)
		default:
			return result
		}
	}
}

// Active returns true if either stream is still running or if the TCPConnection is lingering
// after both streams have finished
func (conn *TCPConnection) Active() bool {
	return conn.isActive
}

// Close performs cleanup
func (conn *TCPConnection) Close() {
	if conn.Active() {
		// Send RST segment to the peer
		conn.setRstState(true)
	}
}

// String returns a string representation of the connection state
func (conn *TCPConnection) String() string {
	return fmt.Sprintf("TCPConnection{active=%v, linger=%v, state=%v}",
		conn.isActive, conn.lingerAfterStreamsFinish, conn.State().Name())
}

// setRstState sets the connection to RST state
// If sendRst is true, sends an RST segment to the peer
func (conn *TCPConnection) setRstState(sendRst bool) {
	if sendRst {
		seg := tcp.NewTCPSegment()
		seg.Header().Seqno = conn.sender.NextSeqno()
		seg.Header().RST = true
		// Directly add to segmentsOut without calling addAcknoAndWindowToSend
		select {
		case conn.segmentsOut <- seg:
		default:
			// Channel full - should not happen
		}
	}
	conn.sender.StreamIn().SetError(fmt.Errorf("connection reset"))
	conn.receiver.StreamOut().StreamOut().SetError(fmt.Errorf("connection reset"))
	conn.lingerAfterStreamsFinish = false
	conn.isActive = false
}

// sendRST sends a RST segment with the given seqno and optionally enters RESET state
func (conn *TCPConnection) sendRST(seqno wrapping.WrappingInt32, enterReset bool) {
	seg := tcp.NewTCPSegment()
	seg.Header().RST = true
	seg.Header().Seqno = seqno
	select {
	case conn.segmentsOut <- seg:
	default:
		// Channel full
	}

	if enterReset {
		conn.sender.StreamIn().SetError(fmt.Errorf("connection reset"))
		conn.receiver.StreamOut().StreamOut().SetError(fmt.Errorf("connection reset"))
		conn.lingerAfterStreamsFinish = false
		conn.isActive = false
	}
}

// addAcknoAndWindowToSend takes all segments from sender's output queue,
// adds ackno and window size, then moves them to connection's output queue
//
// TODO: Your code here
//
// For each segment from sender.SegmentsOut():
// 1. If receiver has an ackno, set ACK flag and Ackno field
// 2. Set Win field to receiver's window size (capped at 65535)
// 3. Send segment to conn.segmentsOut channel
func (conn *TCPConnection) addAcknoAndWindowToSend() {
	panic("not implemented")
}
