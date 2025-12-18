package netif

import (
	"bytes"
	"fmt"
)

// IPv4 constants
const (
	IPv4HeaderLength = 20
	IPv4DefaultTTL   = 128
	IPv4ProtoTCP     = 6
)

// IPv4Header represents an IPv4 header (simplified, no options)
type IPv4Header struct {
	Ver    uint8  // IP version (4)
	HLen   uint8  // Header length in 32-bit words
	TOS    uint8  // Type of service
	Len    uint16 // Total length
	ID     uint16 // Identification
	DF     bool   // Don't fragment flag
	MF     bool   // More fragments flag
	Offset uint16 // Fragment offset
	TTL    uint8  // Time to live
	Proto  uint8  // Protocol
	Cksum  uint16 // Checksum
	Src    uint32 // Source address
	Dst    uint32 // Destination address
}

// NewIPv4Header creates a new IPv4 header with default values
func NewIPv4Header() *IPv4Header {
	return &IPv4Header{
		Ver:   4,
		HLen:  IPv4HeaderLength / 4,
		TTL:   IPv4DefaultTTL,
		Proto: IPv4ProtoTCP,
		DF:    true,
	}
}

// Serialize converts the header to bytes
func (h *IPv4Header) Serialize() []byte {
	buf := make([]byte, IPv4HeaderLength)

	// Version and header length
	buf[0] = (h.Ver << 4) | (h.HLen & 0x0f)

	// TOS
	buf[1] = h.TOS

	// Total length
	buf[2] = byte(h.Len >> 8)
	buf[3] = byte(h.Len)

	// Identification
	buf[4] = byte(h.ID >> 8)
	buf[5] = byte(h.ID)

	// Flags and fragment offset
	flagsOffset := h.Offset & 0x1fff
	if h.DF {
		flagsOffset |= 0x4000
	}
	if h.MF {
		flagsOffset |= 0x2000
	}
	buf[6] = byte(flagsOffset >> 8)
	buf[7] = byte(flagsOffset)

	// TTL
	buf[8] = h.TTL

	// Protocol
	buf[9] = h.Proto

	// Checksum (initially 0, computed later if needed)
	buf[10] = byte(h.Cksum >> 8)
	buf[11] = byte(h.Cksum)

	// Source address
	buf[12] = byte(h.Src >> 24)
	buf[13] = byte(h.Src >> 16)
	buf[14] = byte(h.Src >> 8)
	buf[15] = byte(h.Src)

	// Destination address
	buf[16] = byte(h.Dst >> 24)
	buf[17] = byte(h.Dst >> 16)
	buf[18] = byte(h.Dst >> 8)
	buf[19] = byte(h.Dst)

	return buf
}

// Parse parses an IPv4 header from bytes
func (h *IPv4Header) Parse(data []byte) error {
	if len(data) < IPv4HeaderLength {
		return fmt.Errorf("packet too short for IPv4 header")
	}

	h.Ver = data[0] >> 4
	h.HLen = data[0] & 0x0f
	h.TOS = data[1]
	h.Len = uint16(data[2])<<8 | uint16(data[3])
	h.ID = uint16(data[4])<<8 | uint16(data[5])

	flagsOffset := uint16(data[6])<<8 | uint16(data[7])
	h.DF = (flagsOffset & 0x4000) != 0
	h.MF = (flagsOffset & 0x2000) != 0
	h.Offset = flagsOffset & 0x1fff

	h.TTL = data[8]
	h.Proto = data[9]
	h.Cksum = uint16(data[10])<<8 | uint16(data[11])

	h.Src = uint32(data[12])<<24 | uint32(data[13])<<16 | uint32(data[14])<<8 | uint32(data[15])
	h.Dst = uint32(data[16])<<24 | uint32(data[17])<<16 | uint32(data[18])<<8 | uint32(data[19])

	return nil
}

// Summary returns a brief summary of the header
func (h *IPv4Header) Summary() string {
	return fmt.Sprintf("IPv4 %s -> %s len=%d",
		ipToString(h.Src), ipToString(h.Dst), h.Len)
}

// InternetDatagram represents an IPv4 datagram (header + payload)
// This is an alias used in the C++ code
type InternetDatagram struct {
	header  IPv4Header
	payload []byte
}

// NewInternetDatagram creates a new empty datagram
func NewInternetDatagram() *InternetDatagram {
	return &InternetDatagram{
		header:  *NewIPv4Header(),
		payload: []byte{},
	}
}

// Header returns a pointer to the datagram's header
func (d *InternetDatagram) Header() *IPv4Header {
	return &d.header
}

// Payload returns the datagram's payload
func (d *InternetDatagram) Payload() []byte {
	return d.payload
}

// SetPayload sets the datagram's payload
func (d *InternetDatagram) SetPayload(data []byte) {
	d.payload = make([]byte, len(data))
	copy(d.payload, data)
}

// SetPayloadString sets the payload from a string
func (d *InternetDatagram) SetPayloadString(data string) {
	d.payload = []byte(data)
}

// Serialize converts the datagram to bytes
func (d *InternetDatagram) Serialize() []byte {
	headerBytes := d.header.Serialize()
	result := make([]byte, len(headerBytes)+len(d.payload))
	copy(result, headerBytes)
	copy(result[len(headerBytes):], d.payload)
	return result
}

// Parse parses a datagram from bytes
func (d *InternetDatagram) Parse(data []byte) error {
	if err := d.header.Parse(data); err != nil {
		return err
	}
	headerLen := int(d.header.HLen) * 4
	if len(data) < headerLen {
		return fmt.Errorf("packet too short for IPv4 header length")
	}
	d.payload = make([]byte, len(data)-headerLen)
	copy(d.payload, data[headerLen:])
	return nil
}

// Equal checks if two datagrams are equal (for testing)
func (d *InternetDatagram) Equal(other *InternetDatagram) bool {
	return bytes.Equal(d.Serialize(), other.Serialize())
}
