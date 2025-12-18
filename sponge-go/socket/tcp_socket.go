package socket

import (
	"errors"
	"io"
	"sync"
	"time"

	"sponge-go/connection"
	"sponge-go/netif"
	"sponge-go/tcp"
)

const (
	tickIntervalMS = 10 // Tick interval in milliseconds
)

// DefaultTCPConfig returns default TCP configuration
func DefaultTCPConfig() tcp.TCPConfig {
	return tcp.TCPConfig{
		RTTimeout:    1000,
		RecvCapacity: 64000,
		SendCapacity: 64000,
	}
}

// TCPSpongeSocket is a multithreaded wrapper around TCPConnection
// that approximates the Unix sockets API
type TCPSpongeSocket struct {
	adapter TCPOverIPv4Adapter
	tcp     *connection.TCPConnection

	// Synchronization
	mu       sync.Mutex
	wg       sync.WaitGroup
	abort    bool
	closed   bool
	running  bool

	// Data channels for read/write
	inboundData  chan []byte
	outboundData chan []byte

	// Error channel
	errChan chan error
}

// NewTCPSpongeSocket creates a new TCPSpongeSocket with the given adapter
func NewTCPSpongeSocket(adapter TCPOverIPv4Adapter) *TCPSpongeSocket {
	return &TCPSpongeSocket{
		adapter:      adapter,
		inboundData:  make(chan []byte, 100),
		outboundData: make(chan []byte, 100),
		errChan:      make(chan error, 1),
	}
}

// Connect establishes a TCP connection to the specified address
func (s *TCPSpongeSocket) Connect(tcpConfig tcp.TCPConfig, adapterConfig FdAdapterConfig) error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return errors.New("socket already in use")
	}
	s.running = true
	s.mu.Unlock()

	// Configure adapter
	s.adapter.SetConfig(adapterConfig)

	// Create TCP connection
	s.tcp = connection.NewTCPConnection(tcpConfig)

	// Initiate connection
	s.tcp.Connect()

	// Start TCP thread
	s.wg.Add(1)
	go s.tcpMain()

	// Wait for connection to be established
	return s.waitForConnection()
}

// ListenAndAccept listens for and accepts a single TCP connection
func (s *TCPSpongeSocket) ListenAndAccept(tcpConfig tcp.TCPConfig, adapterConfig FdAdapterConfig) error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return errors.New("socket already in use")
	}
	s.running = true
	s.mu.Unlock()

	// Configure adapter for listening
	adapterConfig.Listening = true
	s.adapter.SetConfig(adapterConfig)

	// Create TCP connection
	s.tcp = connection.NewTCPConnection(tcpConfig)

	// Start TCP thread
	s.wg.Add(1)
	go s.tcpMain()

	// Wait for connection to be established
	return s.waitForConnection()
}

// waitForConnection waits for the TCP connection to be established
func (s *TCPSpongeSocket) waitForConnection() error {
	timeout := time.After(30 * time.Second)
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case err := <-s.errChan:
			return err
		case <-timeout:
			s.Abort()
			return errors.New("connection timeout")
		case <-ticker.C:
			s.mu.Lock()
			// Check if connection is established by checking if we can write
			// (sender has received SYN-ACK and receiver has received SYN)
			if s.tcp != nil && s.tcp.Active() && s.tcp.RemainingOutboundCapacity() > 0 {
				state := s.tcp.State()
				// Check if both sender and receiver are in established state
				if state != nil && state.Equal(connection.NewTCPStateFromState(connection.ESTABLISHED)) {
					s.mu.Unlock()
					return nil
				}
			}
			if s.abort || s.closed {
				s.mu.Unlock()
				return errors.New("connection aborted")
			}
			s.mu.Unlock()
		}
	}
}

// Read reads data from the socket
func (s *TCPSpongeSocket) Read(p []byte) (n int, err error) {
	select {
	case data, ok := <-s.inboundData:
		if !ok {
			return 0, io.EOF
		}
		n = copy(p, data)
		return n, nil
	}
}

// Write writes data to the socket
func (s *TCPSpongeSocket) Write(p []byte) (n int, err error) {
	s.mu.Lock()
	if s.closed || s.abort {
		s.mu.Unlock()
		return 0, errors.New("socket closed")
	}
	s.mu.Unlock()

	data := make([]byte, len(p))
	copy(data, p)

	select {
	case s.outboundData <- data:
		return len(p), nil
	default:
		return 0, errors.New("write buffer full")
	}
}

// Close closes the socket gracefully
func (s *TCPSpongeSocket) Close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	s.mu.Unlock()

	// Signal end of outbound data
	close(s.outboundData)

	return nil
}

// Abort forcefully closes the socket
func (s *TCPSpongeSocket) Abort() {
	s.mu.Lock()
	s.abort = true
	s.mu.Unlock()
}

// WaitUntilClosed waits for the TCP connection to fully close
func (s *TCPSpongeSocket) WaitUntilClosed() {
	s.wg.Wait()
}

// tcpMain is the main loop of the TCP thread
func (s *TCPSpongeSocket) tcpMain() {
	defer s.wg.Done()
	defer close(s.inboundData)

	ticker := time.NewTicker(tickIntervalMS * time.Millisecond)
	defer ticker.Stop()

	for {
		s.mu.Lock()
		if s.abort {
			s.mu.Unlock()
			return
		}

		// Check if TCP connection is done
		if s.tcp != nil && !s.tcp.Active() {
			s.mu.Unlock()
			return
		}
		s.mu.Unlock()

		// Process events
		s.processEvents()

		// Wait for next tick
		select {
		case <-ticker.C:
			s.mu.Lock()
			if s.tcp != nil {
				s.tcp.Tick(tickIntervalMS)
			}
			s.adapter.Tick(tickIntervalMS)
			s.mu.Unlock()
		}
	}
}

// processEvents handles all TCP events
func (s *TCPSpongeSocket) processEvents() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.tcp == nil {
		return
	}

	// Rule 1: Read incoming segments from adapter
	for {
		seg := s.adapter.Read()
		if seg == nil {
			break
		}
		s.tcp.SegmentReceived(seg)
	}

	// Rule 2: Read outbound data from application
	select {
	case data, ok := <-s.outboundData:
		if ok && len(data) > 0 {
			s.tcp.Write(data)
		} else if !ok {
			// Channel closed, end output
			s.tcp.EndInputStream()
		}
	default:
	}

	// Rule 3: Send reassembled data to application
	inbound := s.tcp.InboundStream()
	if inbound != nil {
		stream := inbound.StreamOut()
		if stream != nil && stream.BufferSize() > 0 {
			data := make([]byte, stream.BufferSize())
			n, _ := stream.Read(data)
			if n > 0 {
				select {
				case s.inboundData <- data[:n]:
				default:
					// Channel full, data lost
				}
			}
		}
	}

	// Rule 4: Send outbound segments to adapter
	segments := s.tcp.SegmentsOut()
	for _, seg := range segments {
		s.adapter.Write(seg)
	}
}

// State returns the current TCP state
func (s *TCPSpongeSocket) State() *connection.TCPState {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tcp == nil {
		return nil
	}
	return s.tcp.State()
}

// FullStackSocket is a helper that creates a TCPSpongeSocket with Ethernet adapter
type FullStackSocket struct {
	*TCPSpongeSocket
	ethAdapter *TCPOverIPv4OverEthernetAdapter
}

// NewFullStackSocket creates a new FullStackSocket
func NewFullStackSocket(ethAddr netif.EthernetAddress, ipAddr netif.Address, nextHop netif.Address) *FullStackSocket {
	adapter := NewTCPOverIPv4OverEthernetAdapter(ethAddr, ipAddr, nextHop)
	return &FullStackSocket{
		TCPSpongeSocket: NewTCPSpongeSocket(adapter),
		ethAdapter:      adapter,
	}
}

// Connect connects to the specified address
func (s *FullStackSocket) Connect(address netif.Address) error {
	config := FdAdapterConfig{
		Source:      netif.NewAddress(s.ethAdapter.Config().Source.IP(), uint16(time.Now().UnixNano()&0xFFFF)),
		Destination: address,
	}
	return s.TCPSpongeSocket.Connect(DefaultTCPConfig(), config)
}

// FramesIn returns the channel for incoming frames
func (s *FullStackSocket) FramesIn() chan<- *netif.EthernetFrame {
	return s.ethAdapter.FramesIn
}

// FramesOut returns the channel for outgoing frames
func (s *FullStackSocket) FramesOut() <-chan *netif.EthernetFrame {
	return s.ethAdapter.FramesOut
}
