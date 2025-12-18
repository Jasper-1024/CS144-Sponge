package tcp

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
