package socket

// UDP-based adapter: runs the TCPConnection over UDP datagrams.
//
// This mirrors libsponge/tcp_helpers/fd_adapter.hh/.cc:
//   - class TCPOverUDPSocketAdapter : public FdAdapterBase
//   - using LossyTCPOverUDPSocketAdapter = LossyFdAdapter<TCPOverUDPSocketAdapter>;

import (
	"net"
	"time"

	"sponge-go/netif"
	"sponge-go/tcp"
)

// TCPOverUDPSocketAdapter wraps a net.UDPConn and treats UDP payloads as
// serialized TCP segments.
type TCPOverUDPSocketAdapter struct {
	TCPOverIPv4AdapterBase // reuse config/listening fields; Wrap/Unwrap not used here

	conn *net.UDPConn
}

// NewTCPOverUDPSocketAdapter constructs a new UDP-based adapter from a UDPConn.
func NewTCPOverUDPSocketAdapter(conn *net.UDPConn) *TCPOverUDPSocketAdapter {
	return &TCPOverUDPSocketAdapter{
		conn: conn,
	}
}

// Read receives a UDP datagram and attempts to parse a TCP segment related
// to the current connection from its payload.
func (a *TCPOverUDPSocketAdapter) Read() *tcp.TCPSegment {
	if a.conn == nil {
		return nil
	}

	buf := make([]byte, 65535)
	// Non-blocking behavior: set a deadline in the past to cause immediate
	// timeout if there is no data available.
	_ = a.conn.SetReadDeadline(time.Now())

	n, addr, err := a.conn.ReadFromUDP(buf)
	if err != nil || n == 0 {
		// Timeout or error: treat as no data for this tick.
		return nil
	}

	src := netif.NewAddress(addr.IP.String(), uint16(addr.Port))

	cfg := a.Config()

	// If not listening, drop packets not from our peer.
	if !cfg.Listening {
		if src.IP() != cfg.Destination.IP() || src.Port() != cfg.Destination.Port() {
			return nil
		}
	}

	// Parse TCP segment with no pseudo-header checksum (same as C++ UDP adapter).
	seg := tcp.NewTCPSegment()
	if err := seg.Parse(buf[:n], 0, 0); err != nil {
		return nil
	}

	// If listening, accept SYNs and fix destination accordingly.
	if cfg.Listening {
		hdr := seg.Header()
		if hdr.SYN && !hdr.RST {
			// Update destination address and stop listening.
			cfg.Destination = src
			cfg.Listening = false
		} else {
			return nil
		}
	}

	return seg
}

// Write serializes a TCP segment and sends it as the payload of a UDP datagram.
func (a *TCPOverUDPSocketAdapter) Write(seg *tcp.TCPSegment) {
	if a.conn == nil {
		return
	}

	cfg := a.Config()
	dst := cfg.Destination
	if dst.IP() == "" || dst.Port() == 0 {
		return
	}

	// Set ports in TCP header before serialization.
	seg.Header().SPort = cfg.Source.Port()
	seg.Header().DPort = dst.Port()

	payload := seg.Serialize(0, 0)

	addr := &net.UDPAddr{
		IP:   net.ParseIP(dst.IP()),
		Port: int(dst.Port()),
	}
	_, _ = a.conn.WriteToUDP(payload, addr)
}

// Tick has no effect for UDP adapters.
func (a *TCPOverUDPSocketAdapter) Tick(msSinceLastTick uint64) {
	_ = msSinceLastTick
}

