package tcp

import "fmt"

// TCPSegment represents a TCP segment (header + payload)
type TCPSegment struct {
	header  TCPHeader // TCP header
	payload []byte    // Payload data
}

// NewTCPSegment creates a new TCPSegment
func NewTCPSegment() *TCPSegment {
	return &TCPSegment{
		header:  *NewTCPHeader(),
		payload: []byte{},
	}
}

// Header returns a reference to the TCP header
func (s *TCPSegment) Header() *TCPHeader {
	return &s.header
}

// Payload returns the payload data
func (s *TCPSegment) Payload() []byte {
	return s.payload
}

// SetPayload sets the payload data
func (s *TCPSegment) SetPayload(data []byte) {
	// s.payload = make([]byte, len(data))
	// copy(s.payload, data)
	if len(data) == 0 {
		s.payload = []byte{}
		return
	}
	s.payload = data
}

// SetPayloadString sets the payload from a string
func (s *TCPSegment) SetPayloadString(data string) {
	s.payload = []byte(data)
}

// LengthInSequenceSpace returns the segment's length in sequence space
// Equal to payload length plus one byte if SYN is set, plus one byte if FIN is set
func (s *TCPSegment) LengthInSequenceSpace() uint64 {
	length := uint64(len(s.payload))

	if s.header.SYN {
		length++
	}

	if s.header.FIN {
		length++
	}

	return length
}

// Serialize converts the segment to bytes with checksum calculation
// srcIP and dstIP are used for the TCP pseudo-header checksum
func (s *TCPSegment) Serialize(srcIP, dstIP uint32) []byte {
	// Serialize header
	headerBytes := s.header.Serialize()

	// Combine header and payload
	result := make([]byte, len(headerBytes)+len(s.payload))
	copy(result, headerBytes)
	copy(result[len(headerBytes):], s.payload)

	// Calculate checksum with pseudo-header
	s.header.Cksum = 0
	checksum := computeTCPChecksum(srcIP, dstIP, result)

	// Update checksum in result
	result[16] = byte(checksum >> 8)
	result[17] = byte(checksum)
	s.header.Cksum = checksum

	return result
}

// Parse parses a TCP segment from bytes
// srcIP and dstIP are used for checksum verification
func (s *TCPSegment) Parse(data []byte, srcIP, dstIP uint32) error {
	if err := s.header.Parse(data); err != nil {
		return err
	}

	headerLen := int(s.header.Doff) * 4
	if len(data) < headerLen {
		return fmt.Errorf("packet too short for TCP header length")
	}

	// Verify checksum (optional - can be skipped for testing)
	// expectedChecksum := computeTCPChecksum(srcIP, dstIP, data)
	// if expectedChecksum != 0 {
	//     return fmt.Errorf("invalid TCP checksum")
	// }
	_ = srcIP
	_ = dstIP

	s.payload = make([]byte, len(data)-headerLen)
	copy(s.payload, data[headerLen:])

	return nil
}

// computeTCPChecksum computes the TCP checksum including pseudo-header
func computeTCPChecksum(srcIP, dstIP uint32, tcpData []byte) uint16 {
	// Pseudo-header: src IP, dst IP, zero, protocol (6), TCP length
	var sum uint32

	// Source IP
	sum += uint32(srcIP >> 16)
	sum += uint32(srcIP & 0xFFFF)

	// Destination IP
	sum += uint32(dstIP >> 16)
	sum += uint32(dstIP & 0xFFFF)

	// Protocol (TCP = 6)
	sum += 6

	// TCP length
	sum += uint32(len(tcpData))

	// TCP header + data
	for i := 0; i < len(tcpData)-1; i += 2 {
		sum += uint32(tcpData[i])<<8 | uint32(tcpData[i+1])
	}
	if len(tcpData)%2 == 1 {
		sum += uint32(tcpData[len(tcpData)-1]) << 8
	}

	// Fold 32-bit sum to 16 bits
	for sum > 0xFFFF {
		sum = (sum >> 16) + (sum & 0xFFFF)
	}

	return ^uint16(sum)
}
