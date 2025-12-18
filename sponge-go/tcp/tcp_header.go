package tcp

import (
	"fmt"
	"sponge-go/wrapping"
)

// TCPHeader represents a TCP segment header
// Note: TCP options are not supported in this simplified implementation
type TCPHeader struct {
	// Header fields
	SPort uint16              // Source port
	DPort uint16              // Destination port
	Seqno wrapping.WrappingInt32 // Sequence number
	Ackno wrapping.WrappingInt32 // Acknowledgment number
	Doff  uint8               // Data offset (header length in 32-bit words)

	// Flags
	URG bool // Urgent flag
	ACK bool // ACK flag
	PSH bool // Push flag
	RST bool // RST flag
	SYN bool // SYN flag
	FIN bool // FIN flag

	Win   uint16 // Window size
	Cksum uint16 // Checksum
	UPtr  uint16 // Urgent pointer
}

const TCPHeaderLength = 20 // TCP header length without options

// NewTCPHeader creates a new TCPHeader with default values
func NewTCPHeader() *TCPHeader {
	return &TCPHeader{
		Doff: TCPHeaderLength / 4, // 5 (20 bytes / 4)
	}
}

// Summary returns a human-readable summary of the header
func (h *TCPHeader) Summary() string {
	flags := ""
	if h.SYN {
		flags += "S"
	}
	if h.FIN {
		flags += "F"
	}
	if h.RST {
		flags += "R"
	}
	if h.ACK {
		flags += "."
	}
	if h.PSH {
		flags += "P"
	}
	if h.URG {
		flags += "U"
	}
	if flags == "" {
		flags = "none"
	}

	result := fmt.Sprintf("flags [%s]", flags)

	result += fmt.Sprintf(" seqno %d", h.Seqno.RawValue())

	if h.ACK {
		result += fmt.Sprintf(" ackno %d", h.Ackno.RawValue())
	}

	result += fmt.Sprintf(" win %d", h.Win)

	return result
}

// String returns a detailed string representation of the header
func (h *TCPHeader) String() string {
	return fmt.Sprintf("TCPHeader{sport=%d, dport=%d, seqno=%d, ackno=%d, syn=%v, fin=%v, ack=%v, rst=%v, win=%d}",
		h.SPort, h.DPort, h.Seqno.RawValue(), h.Ackno.RawValue(), h.SYN, h.FIN, h.ACK, h.RST, h.Win)
}
