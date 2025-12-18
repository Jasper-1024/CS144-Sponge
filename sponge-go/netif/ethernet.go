package netif

import (
	"bytes"
	"fmt"
)

// EthernetAddress is a 6-byte MAC address
type EthernetAddress [6]byte

// ETHERNET_BROADCAST is the broadcast MAC address (ff:ff:ff:ff:ff:ff)
var ETHERNET_BROADCAST = EthernetAddress{0xff, 0xff, 0xff, 0xff, 0xff, 0xff}

// String returns a human-readable representation of the Ethernet address
func (e EthernetAddress) String() string {
	return fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x",
		e[0], e[1], e[2], e[3], e[4], e[5])
}

// Equal checks if two Ethernet addresses are equal
func (e EthernetAddress) Equal(other EthernetAddress) bool {
	return e == other
}

// EthernetHeader constants
const (
	EthernetHeaderLength = 14
	TYPE_IPv4            = 0x0800
	TYPE_ARP             = 0x0806
)

// EthernetHeader represents an Ethernet frame header
type EthernetHeader struct {
	Dst  EthernetAddress // Destination MAC address
	Src  EthernetAddress // Source MAC address
	Type uint16          // Frame type (IPv4, ARP, etc.)
}

// Serialize converts the header to bytes
func (h *EthernetHeader) Serialize() []byte {
	buf := make([]byte, EthernetHeaderLength)
	copy(buf[0:6], h.Dst[:])
	copy(buf[6:12], h.Src[:])
	buf[12] = byte(h.Type >> 8)
	buf[13] = byte(h.Type)
	return buf
}

// Parse parses an Ethernet header from bytes
func (h *EthernetHeader) Parse(data []byte) error {
	if len(data) < EthernetHeaderLength {
		return fmt.Errorf("packet too short for Ethernet header")
	}
	copy(h.Dst[:], data[0:6])
	copy(h.Src[:], data[6:12])
	h.Type = uint16(data[12])<<8 | uint16(data[13])
	return nil
}

// String returns a human-readable representation
func (h *EthernetHeader) String() string {
	typeStr := "unknown"
	switch h.Type {
	case TYPE_IPv4:
		typeStr = "IPv4"
	case TYPE_ARP:
		typeStr = "ARP"
	}
	return fmt.Sprintf("dst=%s, src=%s, type=%s", h.Dst, h.Src, typeStr)
}

// EthernetFrame represents an Ethernet frame (header + payload)
type EthernetFrame struct {
	header  EthernetHeader
	payload []byte
}

// NewEthernetFrame creates a new empty Ethernet frame
func NewEthernetFrame() *EthernetFrame {
	return &EthernetFrame{
		payload: []byte{},
	}
}

// Header returns a pointer to the frame's header
func (f *EthernetFrame) Header() *EthernetHeader {
	return &f.header
}

// Payload returns the frame's payload
func (f *EthernetFrame) Payload() []byte {
	return f.payload
}

// SetPayload sets the frame's payload
func (f *EthernetFrame) SetPayload(data []byte) {
	f.payload = make([]byte, len(data))
	copy(f.payload, data)
}

// Serialize converts the frame to bytes
func (f *EthernetFrame) Serialize() []byte {
	headerBytes := f.header.Serialize()
	result := make([]byte, len(headerBytes)+len(f.payload))
	copy(result, headerBytes)
	copy(result[len(headerBytes):], f.payload)
	return result
}

// Parse parses an Ethernet frame from bytes
func (f *EthernetFrame) Parse(data []byte) error {
	if err := f.header.Parse(data); err != nil {
		return err
	}
	f.payload = make([]byte, len(data)-EthernetHeaderLength)
	copy(f.payload, data[EthernetHeaderLength:])
	return nil
}

// Equal checks if two frames are equal (for testing)
func (f *EthernetFrame) Equal(other *EthernetFrame) bool {
	if f.header.Dst != other.header.Dst {
		return false
	}
	if f.header.Src != other.header.Src {
		return false
	}
	if f.header.Type != other.header.Type {
		return false
	}
	return bytes.Equal(f.payload, other.payload)
}

// String returns a human-readable representation
func (f *EthernetFrame) String() string {
	return fmt.Sprintf("EthernetFrame{%s, payload=%d bytes}", f.header.String(), len(f.payload))
}
