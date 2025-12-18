package netif

import (
	"fmt"
	"net"
)

// ARP constants
const (
	ARPMessageLength   = 28
	ARP_TYPE_ETHERNET  = 1
	ARP_OPCODE_REQUEST = 1
	ARP_OPCODE_REPLY   = 2
)

// ARPMessage represents an ARP message
type ARPMessage struct {
	HardwareType        uint16          // Hardware type (1 for Ethernet)
	ProtocolType        uint16          // Protocol type (0x0800 for IPv4)
	HardwareAddressSize uint8           // Hardware address size (6 for Ethernet)
	ProtocolAddressSize uint8           // Protocol address size (4 for IPv4)
	Opcode              uint16          // Operation code (1=request, 2=reply)
	SenderEthernetAddr  EthernetAddress // Sender hardware address
	SenderIPAddr        uint32          // Sender protocol address
	TargetEthernetAddr  EthernetAddress // Target hardware address
	TargetIPAddr        uint32          // Target protocol address
}

// NewARPMessage creates a new ARP message with default values
func NewARPMessage() *ARPMessage {
	return &ARPMessage{
		HardwareType:        ARP_TYPE_ETHERNET,
		ProtocolType:        TYPE_IPv4,
		HardwareAddressSize: 6,
		ProtocolAddressSize: 4,
	}
}

// Supported checks if this ARP message type is supported
func (m *ARPMessage) Supported() bool {
	return m.HardwareType == ARP_TYPE_ETHERNET &&
		m.ProtocolType == TYPE_IPv4 &&
		m.HardwareAddressSize == 6 &&
		m.ProtocolAddressSize == 4 &&
		(m.Opcode == ARP_OPCODE_REQUEST || m.Opcode == ARP_OPCODE_REPLY)
}

// Serialize converts the ARP message to bytes
func (m *ARPMessage) Serialize() []byte {
	buf := make([]byte, ARPMessageLength)

	// Hardware type (2 bytes)
	buf[0] = byte(m.HardwareType >> 8)
	buf[1] = byte(m.HardwareType)

	// Protocol type (2 bytes)
	buf[2] = byte(m.ProtocolType >> 8)
	buf[3] = byte(m.ProtocolType)

	// Hardware address size (1 byte)
	buf[4] = m.HardwareAddressSize

	// Protocol address size (1 byte)
	buf[5] = m.ProtocolAddressSize

	// Opcode (2 bytes)
	buf[6] = byte(m.Opcode >> 8)
	buf[7] = byte(m.Opcode)

	// Sender hardware address (6 bytes)
	copy(buf[8:14], m.SenderEthernetAddr[:])

	// Sender protocol address (4 bytes, big-endian)
	buf[14] = byte(m.SenderIPAddr >> 24)
	buf[15] = byte(m.SenderIPAddr >> 16)
	buf[16] = byte(m.SenderIPAddr >> 8)
	buf[17] = byte(m.SenderIPAddr)

	// Target hardware address (6 bytes)
	copy(buf[18:24], m.TargetEthernetAddr[:])

	// Target protocol address (4 bytes, big-endian)
	buf[24] = byte(m.TargetIPAddr >> 24)
	buf[25] = byte(m.TargetIPAddr >> 16)
	buf[26] = byte(m.TargetIPAddr >> 8)
	buf[27] = byte(m.TargetIPAddr)

	return buf
}

// Parse parses an ARP message from bytes
func (m *ARPMessage) Parse(data []byte) error {
	if len(data) < ARPMessageLength {
		return fmt.Errorf("packet too short for ARP message")
	}

	m.HardwareType = uint16(data[0])<<8 | uint16(data[1])
	m.ProtocolType = uint16(data[2])<<8 | uint16(data[3])
	m.HardwareAddressSize = data[4]
	m.ProtocolAddressSize = data[5]
	m.Opcode = uint16(data[6])<<8 | uint16(data[7])

	if !m.Supported() {
		return fmt.Errorf("unsupported ARP message type")
	}

	copy(m.SenderEthernetAddr[:], data[8:14])
	m.SenderIPAddr = uint32(data[14])<<24 | uint32(data[15])<<16 | uint32(data[16])<<8 | uint32(data[17])

	copy(m.TargetEthernetAddr[:], data[18:24])
	m.TargetIPAddr = uint32(data[24])<<24 | uint32(data[25])<<16 | uint32(data[26])<<8 | uint32(data[27])

	return nil
}

// String returns a human-readable representation
func (m *ARPMessage) String() string {
	opcodeStr := "(unknown)"
	if m.Opcode == ARP_OPCODE_REQUEST {
		opcodeStr = "REQUEST"
	} else if m.Opcode == ARP_OPCODE_REPLY {
		opcodeStr = "REPLY"
	}

	return fmt.Sprintf("opcode=%s, sender=%s/%s, target=%s/%s",
		opcodeStr,
		m.SenderEthernetAddr, ipToString(m.SenderIPAddr),
		m.TargetEthernetAddr, ipToString(m.TargetIPAddr))
}

// ipToString converts a uint32 IP address to dotted-quad string
func ipToString(ip uint32) string {
	return net.IPv4(byte(ip>>24), byte(ip>>16), byte(ip>>8), byte(ip)).String()
}
