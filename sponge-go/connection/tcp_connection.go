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
func (conn *TCPConnection) Connect() {
	// First call to FillWindow() will send a SYN segment
	conn.sender.FillWindow()
	conn.addAcknoAndWindowToSend()
}

// Write writes data to the outbound byte stream, and sends it over TCP if possible
// Returns the number of bytes from data that were actually written
func (conn *TCPConnection) Write(data []byte) int {
	n, _ := conn.sender.StreamIn().Write(data)
	conn.sender.FillWindow()
	conn.addAcknoAndWindowToSend()
	return n
}

// RemainingOutboundCapacity returns the number of bytes that can be written right now
func (conn *TCPConnection) RemainingOutboundCapacity() int {
	return conn.sender.StreamIn().RemainingCapacity()
}

// EndInputStream shuts down the outbound byte stream (still allows reading incoming data)
func (conn *TCPConnection) EndInputStream() {
	conn.sender.StreamIn().EndInput()
	// After stream ends, may need to send FIN
	conn.sender.FillWindow()
	conn.addAcknoAndWindowToSend()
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
func (conn *TCPConnection) SegmentReceived(seg *tcp.TCPSegment) {
	// Reset timer
	conn.timeSinceLastSegmentRecv = 0

	header := seg.Header()

	// Handle RST segment
	if header.RST {
		conn.setRstState(false)
		return
	}

	// Give segment to TCPReceiver (receiver is robust enough to handle invalid segments)
	conn.receiver.SegmentReceived(seg)

	// Track if we need to send an empty ACK (any segment occupying sequence space needs ACK)
	needEmptyAck := seg.LengthInSequenceSpace() > 0

	// If ACK is set, inform TCPSender (will call FillWindow internally)
	if header.ACK {
		conn.sender.AckReceived(header.Ackno, header.Win)
		// Note: AckReceived may cause new segments to be sent, which reduces
		// the need for an empty ACK. This is handled by addAcknoAndWindowToSend()
	}

	// LISTEN state receiving SYN -> passive open (send SYN-ACK)
	if receiverStateSummary(conn.receiver) == ReceiverSynRecv &&
		senderStateSummary(conn.sender) == SenderClosed {
		conn.Connect()
		return
	}

	// Passive CLOSE: receiver got FIN, enter CLOSE_WAIT state
	if receiverStateSummary(conn.receiver) == ReceiverFinRecv &&
		senderStateSummary(conn.sender) == SenderSynAcked {
		conn.lingerAfterStreamsFinish = false
	}

	// Passive CLOSE: both streams finished, enter CLOSED state
	if !conn.lingerAfterStreamsFinish &&
		receiverStateSummary(conn.receiver) == ReceiverFinRecv &&
		senderStateSummary(conn.sender) == SenderFinAcked {
		conn.isActive = false
		return
	}

	// Keep-alive response: segment with no sequence space at ackno-1
	if ackno, ok := conn.receiver.Ackno(); ok && seg.LengthInSequenceSpace() == 0 &&
		header.Seqno.Equal(ackno.Sub(1)) {
		needEmptyAck = true
	}

	// Send empty ACK if needed
	if needEmptyAck {
		conn.sender.SendEmptySegment()
	}

	// Add ackno and window to all segments waiting to be sent
	conn.addAcknoAndWindowToSend()
}

// Tick is called periodically when time elapses
func (conn *TCPConnection) Tick(msSinceLastTick uint64) {
	conn.timeSinceLastSegmentRecv += msSinceLastTick

	// Tell the sender about time passage
	conn.sender.Tick(msSinceLastTick)

	// Abort if too many consecutive retransmissions
	if conn.sender.ConsecutiveRetransmissions() > conn.cfg.MaxRetxAttempts {
		// Clear any segments the sender wanted to retransmit
		conn.sender.SegmentsOut() // Drain the queue
		// Send RST and abort
		conn.setRstState(true)
		return
	}

	// Add ackno and window to any segments that Tick may have generated (retransmissions)
	conn.addAcknoAndWindowToSend()

	// Active CLOSE: check if linger period has expired
	if conn.lingerAfterStreamsFinish &&
		receiverStateSummary(conn.receiver) == ReceiverFinRecv &&
		senderStateSummary(conn.sender) == SenderFinAcked &&
		conn.timeSinceLastSegmentRecv >= 10*uint64(conn.cfg.RTTimeout) {
		conn.isActive = false
		conn.lingerAfterStreamsFinish = false
	}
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
func (conn *TCPConnection) addAcknoAndWindowToSend() {
	for _, seg := range conn.sender.SegmentsOut() {
		if ackno, ok := conn.receiver.Ackno(); ok {
			seg.Header().ACK = true
			seg.Header().Ackno = ackno
		}
		windowSize := conn.receiver.WindowSize()
		if windowSize > 65535 {
			windowSize = 65535
		}
		seg.Header().Win = uint16(windowSize)
		select {
		case conn.segmentsOut <- seg:
		default:
			// Channel full - should not happen with buffer=100
		}
	}
}
