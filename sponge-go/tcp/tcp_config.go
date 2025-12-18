package tcp

// TCPConfig holds configuration for TCP sender and receiver
type TCPConfig struct {
	DefaultCapacity  int    // Default capacity (64000 bytes)
	MaxPayloadSize   int    // Max TCP payload that fits in either IPv4 or UDP datagram (1452 bytes)
	TimeoutDefault   uint16 // Default re-transmit timeout (1000 ms)
	MaxRetxAttempts  uint   // Maximum re-transmit attempts before giving up (8)
	RTTimeout        uint16 // Initial value of the retransmission timeout, in milliseconds
	RecvCapacity     int    // Receive capacity, in bytes
	SendCapacity     int    // Sender capacity, in bytes
	FixedISN         *uint32 // Optional fixed ISN for testing (nil means random)
}

// NewTCPConfig creates a TCPConfig with default values
func NewTCPConfig() *TCPConfig {
	return &TCPConfig{
		DefaultCapacity: 64000,
		MaxPayloadSize:  1452,
		TimeoutDefault:  1000,
		MaxRetxAttempts: 8,
		RTTimeout:       1000,
		RecvCapacity:    64000,
		SendCapacity:    64000,
		FixedISN:        nil,
	}
}
