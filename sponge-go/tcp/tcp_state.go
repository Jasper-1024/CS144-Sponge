package tcp

// TCPState represents the state of a TCP connection
type TCPState string

const (
	StateClosed      TCPState = "CLOSED"
	StateListen      TCPState = "LISTEN"
	StateSynRcvd     TCPState = "SYN_RCVD"
	StateSynSent     TCPState = "SYN_SENT"
	StateEstablished TCPState = "ESTABLISHED"
	StateCloseWait   TCPState = "CLOSE_WAIT"
	StateLastAck     TCPState = "LAST_ACK"
	StateFinWait1    TCPState = "FIN_WAIT_1"
	StateFinWait2    TCPState = "FIN_WAIT_2"
	StateClosing     TCPState = "CLOSING"
	StateTimeWait    TCPState = "TIME_WAIT"
)

// TCPReceiverStateSummary provides state names for TCPReceiver
const (
	TCPReceiverStateSummaryListen  = "LISTEN"
	TCPReceiverStateSummarySynRecv = "SYN_RECV"
	TCPReceiverStateSummaryEstb    = "ESTAB"
	TCPReceiverStateSummaryFinRecv = "FIN_RECV"
)

// TCPSenderStateSummary provides state names for TCPSender
const (
	TCPSenderStateSummaryError    = "error (connection was reset)"
	TCPSenderStateSummaryClosed   = "waiting for stream to begin (no SYN sent)"
	TCPSenderStateSummarySynSent  = "stream started but nothing acknowledged"
	TCPSenderStateSummarySynAcked = "stream ongoing"
	TCPSenderStateSummaryFinSent  = "stream finished (FIN sent) but not fully acknowledged"
	TCPSenderStateSummaryFinAcked = "stream finished and fully acknowledged"
)
