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

// Serialize converts the header to bytes
func (h *TCPHeader) Serialize() []byte {
	buf := make([]byte, TCPHeaderLength)

	// Source port
	buf[0] = byte(h.SPort >> 8)
	buf[1] = byte(h.SPort)

	// Destination port
	buf[2] = byte(h.DPort >> 8)
	buf[3] = byte(h.DPort)

	// Sequence number
	seqno := h.Seqno.RawValue()
	buf[4] = byte(seqno >> 24)
	buf[5] = byte(seqno >> 16)
	buf[6] = byte(seqno >> 8)
	buf[7] = byte(seqno)

	// Acknowledgment number
	ackno := h.Ackno.RawValue()
	buf[8] = byte(ackno >> 24)
	buf[9] = byte(ackno >> 16)
	buf[10] = byte(ackno >> 8)
	buf[11] = byte(ackno)

	// Data offset and flags
	buf[12] = h.Doff << 4

	var flags byte
	if h.FIN {
		flags |= 0x01
	}
	if h.SYN {
		flags |= 0x02
	}
	if h.RST {
		flags |= 0x04
	}
	if h.PSH {
		flags |= 0x08
	}
	if h.ACK {
		flags |= 0x10
	}
	if h.URG {
		flags |= 0x20
	}
	buf[13] = flags

	// Window size
	buf[14] = byte(h.Win >> 8)
	buf[15] = byte(h.Win)

	// Checksum (initially 0, computed later)
	buf[16] = byte(h.Cksum >> 8)
	buf[17] = byte(h.Cksum)

	// Urgent pointer
	buf[18] = byte(h.UPtr >> 8)
	buf[19] = byte(h.UPtr)

	return buf
}

// Parse parses a TCP header from bytes
func (h *TCPHeader) Parse(data []byte) error {
	if len(data) < TCPHeaderLength {
		return fmt.Errorf("packet too short for TCP header")
	}

	h.SPort = uint16(data[0])<<8 | uint16(data[1])
	h.DPort = uint16(data[2])<<8 | uint16(data[3])
	h.Seqno = wrapping.NewWrappingInt32(uint32(data[4])<<24 | uint32(data[5])<<16 | uint32(data[6])<<8 | uint32(data[7]))
	h.Ackno = wrapping.NewWrappingInt32(uint32(data[8])<<24 | uint32(data[9])<<16 | uint32(data[10])<<8 | uint32(data[11]))
	h.Doff = data[12] >> 4

	flags := data[13]
	h.FIN = (flags & 0x01) != 0
	h.SYN = (flags & 0x02) != 0
	h.RST = (flags & 0x04) != 0
	h.PSH = (flags & 0x08) != 0
	h.ACK = (flags & 0x10) != 0
	h.URG = (flags & 0x20) != 0

	h.Win = uint16(data[14])<<8 | uint16(data[15])
	h.Cksum = uint16(data[16])<<8 | uint16(data[17])
	h.UPtr = uint16(data[18])<<8 | uint16(data[19])

	return nil
}
