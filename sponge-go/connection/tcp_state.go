package connection

import (
	"fmt"

	"sponge-go/receiver"
	"sponge-go/sender"
)

// State represents the TCP state
type State int

const (
	LISTEN State = iota
	SYN_RCVD
	SYN_SENT
	ESTABLISHED
	CLOSE_WAIT
	LAST_ACK
	FIN_WAIT_1
	FIN_WAIT_2
	CLOSING
	TIME_WAIT
	CLOSED
	RESET
)

// String returns the string representation of the state
func (s State) String() string {
	switch s {
	case LISTEN:
		return "LISTEN"
	case SYN_RCVD:
		return "SYN_RCVD"
	case SYN_SENT:
		return "SYN_SENT"
	case ESTABLISHED:
		return "ESTABLISHED"
	case CLOSE_WAIT:
		return "CLOSE_WAIT"
	case LAST_ACK:
		return "LAST_ACK"
	case FIN_WAIT_1:
		return "FIN_WAIT_1"
	case FIN_WAIT_2:
		return "FIN_WAIT_2"
	case CLOSING:
		return "CLOSING"
	case TIME_WAIT:
		return "TIME_WAIT"
	case CLOSED:
		return "CLOSED"
	case RESET:
		return "RESET"
	default:
		return "UNKNOWN"
	}
}

// TCP receiver state summaries
const (
	ReceiverError  = "error (connection was reset)"
	ReceiverListen = "waiting for SYN: ackno is empty"
	ReceiverSynRecv = "SYN received (ackno exists), and input to stream hasn't ended"
	ReceiverFinRecv = "input to stream has ended"
)

// TCP sender state summaries
const (
	SenderError    = "error (connection was reset)"
	SenderClosed   = "waiting for stream to begin (no SYN sent)"
	SenderSynSent  = "stream started but nothing acknowledged"
	SenderSynAcked = "stream ongoing"
	SenderFinSent  = "stream finished (FIN sent) but not fully acknowledged"
	SenderFinAcked = "stream finished and fully acknowledged"
)

// TCPState summarizes a TCPConnection's internal state
type TCPState struct {
	senderState                string
	receiverState              string
	active                     bool
	lingerAfterStreamsFinish   bool
}

// NewTCPState creates a TCPState from a sender, receiver, active and linger bits
func NewTCPState(s *sender.TCPSender, r *receiver.TCPReceiver, active, linger bool) *TCPState {
	state := &TCPState{
		senderState:              senderStateSummary(s),
		receiverState:            receiverStateSummary(r),
		active:                   active,
		lingerAfterStreamsFinish: false,
	}
	if active {
		state.lingerAfterStreamsFinish = linger
	}
	return state
}

// NewTCPStateFromState creates a TCPState that corresponds to one of the "official" TCP state names
func NewTCPStateFromState(state State) *TCPState {
	ts := &TCPState{
		active:                   true,
		lingerAfterStreamsFinish: true,
	}

	switch state {
	case LISTEN:
		ts.receiverState = ReceiverListen
		ts.senderState = SenderClosed
	case SYN_RCVD:
		ts.receiverState = ReceiverSynRecv
		ts.senderState = SenderSynSent
	case SYN_SENT:
		ts.receiverState = ReceiverListen
		ts.senderState = SenderSynSent
	case ESTABLISHED:
		ts.receiverState = ReceiverSynRecv
		ts.senderState = SenderSynAcked
	case CLOSE_WAIT:
		ts.receiverState = ReceiverFinRecv
		ts.senderState = SenderSynAcked
		ts.lingerAfterStreamsFinish = false
	case LAST_ACK:
		ts.receiverState = ReceiverFinRecv
		ts.senderState = SenderFinSent
		ts.lingerAfterStreamsFinish = false
	case CLOSING:
		ts.receiverState = ReceiverFinRecv
		ts.senderState = SenderFinSent
	case FIN_WAIT_1:
		ts.receiverState = ReceiverSynRecv
		ts.senderState = SenderFinSent
	case FIN_WAIT_2:
		ts.receiverState = ReceiverSynRecv
		ts.senderState = SenderFinAcked
	case TIME_WAIT:
		ts.receiverState = ReceiverFinRecv
		ts.senderState = SenderFinAcked
	case RESET:
		ts.receiverState = ReceiverError
		ts.senderState = SenderError
		ts.lingerAfterStreamsFinish = false
		ts.active = false
	case CLOSED:
		ts.receiverState = ReceiverFinRecv
		ts.senderState = SenderFinAcked
		ts.lingerAfterStreamsFinish = false
		ts.active = false
	}

	return ts
}

// Name returns a string representation of the state
func (ts *TCPState) Name() string {
	return fmt.Sprintf("sender=`%s`, receiver=`%s`, active=%t, linger_after_streams_finish=%t",
		ts.senderState, ts.receiverState, ts.active, ts.lingerAfterStreamsFinish)
}

// Equal checks if two TCPStates are equal
func (ts *TCPState) Equal(other *TCPState) bool {
	return ts.active == other.active &&
		ts.lingerAfterStreamsFinish == other.lingerAfterStreamsFinish &&
		ts.senderState == other.senderState &&
		ts.receiverState == other.receiverState
}

// receiverStateSummary summarizes the state of a TCPReceiver
func receiverStateSummary(r *receiver.TCPReceiver) string {
	stream := r.StreamOut().StreamOut()
	if stream.Error() != nil {
		return ReceiverError
	} else if _, ok := r.Ackno(); !ok {
		return ReceiverListen
	} else if stream.InputEnded() {
		return ReceiverFinRecv
	} else {
		return ReceiverSynRecv
	}
}

// senderStateSummary summarizes the state of a TCPSender
func senderStateSummary(s *sender.TCPSender) string {
	stream := s.StreamIn()
	if stream.Error() != nil {
		return SenderError
	} else if s.NextSeqnoAbsolute() == 0 {
		return SenderClosed
	} else if s.NextSeqnoAbsolute() == uint64(s.BytesInFlight()) {
		return SenderSynSent
	} else if !stream.Eof() {
		return SenderSynAcked
	} else if s.NextSeqnoAbsolute() < stream.BytesWritten()+2 {
		return SenderSynAcked
	} else if s.BytesInFlight() > 0 {
		return SenderFinSent
	} else {
		return SenderFinAcked
	}
}
