package socket

import (
	"math/rand"
	"time"

	"sponge-go/netif"
	"sponge-go/tcp"
)

// FdAdapterConfig holds configuration for the adapter
type FdAdapterConfig struct {
	Source      netif.Address // Source address (local)
	Destination netif.Address // Destination address (remote)
	Listening   bool          // Whether we're in listening mode

	// Loss configuration (mirrors libsponge/tcp_helpers/tcp_config.hh):
	// loss rates are in the range [0, 65535] and interpreted as a threshold
	// compared against a uniform random uint16 value.
	LossRateDown uint16 // Downlink loss rate (for lossy adapters)
	LossRateUp   uint16 // Uplink loss rate (for lossy adapters)
}

// TCPOverIPv4Adapter is the base interface for TCP-over-IP adapters
type TCPOverIPv4Adapter interface {
	// Read attempts to read and parse a TCP segment
	Read() *tcp.TCPSegment
	// Write sends a TCP segment
	Write(seg *tcp.TCPSegment)
	// Tick is called periodically when time elapses
	Tick(msSinceLastTick uint64)
	// Config returns the adapter configuration
	Config() *FdAdapterConfig
	// SetConfig sets the adapter configuration
	SetConfig(config FdAdapterConfig)
}

// TCPOverIPv4AdapterBase provides common functionality for TCP-over-IP adapters
type TCPOverIPv4AdapterBase struct {
	config FdAdapterConfig
}

// Config returns the adapter configuration
func (a *TCPOverIPv4AdapterBase) Config() *FdAdapterConfig {
	return &a.config
}

// SetConfig sets the adapter configuration
func (a *TCPOverIPv4AdapterBase) SetConfig(config FdAdapterConfig) {
	a.config = config
}

// WrapTCPInIP wraps a TCP segment in an IPv4 datagram
func (a *TCPOverIPv4AdapterBase) WrapTCPInIP(seg *tcp.TCPSegment) *netif.InternetDatagram {
	dgram := netif.NewInternetDatagram()
	dgram.Header().Src = a.config.Source.IPv4Numeric()
	dgram.Header().Dst = a.config.Destination.IPv4Numeric()
	dgram.Header().Proto = netif.IPv4ProtoTCP
	dgram.Header().TTL = netif.IPv4DefaultTTL

	// Serialize TCP segment with pseudo-header checksum
	payload := seg.Serialize(dgram.Header().Src, dgram.Header().Dst)
	dgram.SetPayload(payload)
	dgram.Header().Len = uint16(dgram.Header().HLen*4) + uint16(len(payload))

	return dgram
}

// UnwrapTCPInIP extracts a TCP segment from an IPv4 datagram
func (a *TCPOverIPv4AdapterBase) UnwrapTCPInIP(dgram *netif.InternetDatagram) *tcp.TCPSegment {
	// Check if this datagram is for us
	if a.config.Listening {
		// In listening mode, accept any destination that matches our source
		if dgram.Header().Dst != a.config.Source.IPv4Numeric() {
			return nil
		}
	} else {
		// In connected mode, check both source and destination
		if dgram.Header().Src != a.config.Destination.IPv4Numeric() ||
			dgram.Header().Dst != a.config.Source.IPv4Numeric() {
			return nil
		}
	}

	// Parse TCP segment
	seg := tcp.NewTCPSegment()
	if err := seg.Parse(dgram.Payload(), dgram.Header().Src, dgram.Header().Dst); err != nil {
		return nil
	}

	// Check port numbers
	if a.config.Listening {
		if seg.Header().DPort != a.config.Source.Port() {
			return nil
		}
		// Update destination from the incoming segment
		if seg.Header().SYN && !seg.Header().ACK {
			a.config.Destination = netif.NewAddress(
				netif.FromIPv4Numeric(dgram.Header().Src).IP(),
				seg.Header().SPort)
			a.config.Listening = false
		}
	} else {
		if seg.Header().SPort != a.config.Destination.Port() ||
			seg.Header().DPort != a.config.Source.Port() {
			return nil
		}
	}

	return seg
}

// TCPOverIPv4OverEthernetAdapter wraps TCP segments in IP datagrams in Ethernet frames
type TCPOverIPv4OverEthernetAdapter struct {
	TCPOverIPv4AdapterBase
	iface   *netif.NetworkInterface
	nextHop netif.Address

	// Channels for frame I/O (used by the socket)
	FramesIn  chan *netif.EthernetFrame // Frames received from network
	FramesOut chan *netif.EthernetFrame // Frames to send to network
}

// NewTCPOverIPv4OverEthernetAdapter creates a new Ethernet adapter
func NewTCPOverIPv4OverEthernetAdapter(ethAddr netif.EthernetAddress, ipAddr netif.Address, nextHop netif.Address) *TCPOverIPv4OverEthernetAdapter {
	return &TCPOverIPv4OverEthernetAdapter{
		iface:     netif.NewNetworkInterface(ethAddr, ipAddr),
		nextHop:   nextHop,
		FramesIn:  make(chan *netif.EthernetFrame, 100),
		FramesOut: make(chan *netif.EthernetFrame, 100),
	}
}

// Interface returns the underlying NetworkInterface
func (a *TCPOverIPv4OverEthernetAdapter) Interface() *netif.NetworkInterface {
	return a.iface
}

// Read attempts to read and parse a TCP segment from incoming frames
func (a *TCPOverIPv4OverEthernetAdapter) Read() *tcp.TCPSegment {
	select {
	case frame := <-a.FramesIn:
		// Give the frame to the NetworkInterface
		dgram := a.iface.RecvFrame(frame)

		// Send any pending frames (e.g., ARP replies)
		a.sendPending()

		// Try to interpret IPv4 datagram as TCP
		if dgram != nil {
			return a.UnwrapTCPInIP(dgram)
		}
	default:
		// No frame available
	}
	return nil
}

// Write sends a TCP segment
func (a *TCPOverIPv4OverEthernetAdapter) Write(seg *tcp.TCPSegment) {
	dgram := a.WrapTCPInIP(seg)
	a.iface.SendDatagram(dgram, a.nextHop)
	a.sendPending()
}

// Tick is called periodically when time elapses
func (a *TCPOverIPv4OverEthernetAdapter) Tick(msSinceLastTick uint64) {
	a.iface.Tick(msSinceLastTick)
	a.sendPending()
}

// sendPending sends any pending Ethernet frames
func (a *TCPOverIPv4OverEthernetAdapter) sendPending() {
	for {
		frame := a.iface.PopFrame()
		if frame == nil {
			break
		}
		select {
		case a.FramesOut <- frame:
		default:
			// Channel full, drop frame
		}
	}
}

// NetworkInterfaceAdapter is an adapter that uses NetworkInterface for frame I/O
// This is used in lab7 where frames are exchanged through a router
type NetworkInterfaceAdapter struct {
	TCPOverIPv4AdapterBase
	iface   *netif.NetworkInterface
	nextHop netif.Address

	// Channels for datagram I/O (frames go through router)
	DatagramsIn  chan *netif.InternetDatagram
	DatagramsOut chan *netif.InternetDatagram
}

// NewNetworkInterfaceAdapter creates a new NetworkInterfaceAdapter
func NewNetworkInterfaceAdapter(ipAddr netif.Address, nextHop netif.Address) *NetworkInterfaceAdapter {
	return &NetworkInterfaceAdapter{
		iface:        netif.NewNetworkInterface(netif.RandomPrivateEthernetAddress(0), ipAddr),
		nextHop:      nextHop,
		DatagramsIn:  make(chan *netif.InternetDatagram, 100),
		DatagramsOut: make(chan *netif.InternetDatagram, 100),
	}
}

// Interface returns the underlying NetworkInterface
func (a *NetworkInterfaceAdapter) Interface() *netif.NetworkInterface {
	return a.iface
}

// Read attempts to read and parse a TCP segment
func (a *NetworkInterfaceAdapter) Read() *tcp.TCPSegment {
	select {
	case dgram := <-a.DatagramsIn:
		return a.UnwrapTCPInIP(dgram)
	default:
	}
	return nil
}

// Write sends a TCP segment
func (a *NetworkInterfaceAdapter) Write(seg *tcp.TCPSegment) {
	dgram := a.WrapTCPInIP(seg)
	select {
	case a.DatagramsOut <- dgram:
	default:
		// Channel full, drop datagram
	}
}

// Tick is called periodically when time elapses
func (a *NetworkInterfaceAdapter) Tick(msSinceLastTick uint64) {
	a.iface.Tick(msSinceLastTick)
}

// ======================================================================
// Lossy adapter: wraps any TCPOverIPv4Adapter and randomly drops reads/writes
// using the loss rates configured in FdAdapterConfig.
// This mirrors libsponge/tcp_helpers/lossy_fd_adapter.hh.
// ======================================================================

// LossyTCPOverIPv4Adapter decorates another adapter with random loss.
type LossyTCPOverIPv4Adapter struct {
	inner TCPOverIPv4Adapter
	rng   *rand.Rand
}

// NewLossyTCPOverIPv4Adapter creates a lossy wrapper around an adapter.
func NewLossyTCPOverIPv4Adapter(inner TCPOverIPv4Adapter) *LossyTCPOverIPv4Adapter {
	return &LossyTCPOverIPv4Adapter{
		inner: inner,
		// Seed with time-based source; determinism is not required here.
		rng: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// shouldDrop implements the same logic as LossyFdAdapter::_should_drop in C++:
// it interprets loss in [0, 65535] as a threshold on a random uint16.
func (a *LossyTCPOverIPv4Adapter) shouldDrop(loss uint16) bool {
	if loss == 0 {
		return false
	}
	v := uint16(a.rng.Uint32() & 0xffff)
	return v < loss
}

// Read reads from the underlying adapter and may drop the segment using
// the configured downlink loss rate.
func (a *LossyTCPOverIPv4Adapter) Read() *tcp.TCPSegment {
	seg := a.inner.Read()
	if seg == nil {
		return nil
	}
	cfg := a.inner.Config()
	if a.shouldDrop(cfg.LossRateDown) {
		return nil
	}
	return seg
}

// Write writes via the underlying adapter and may drop the segment using
// the configured uplink loss rate.
func (a *LossyTCPOverIPv4Adapter) Write(seg *tcp.TCPSegment) {
	cfg := a.inner.Config()
	if a.shouldDrop(cfg.LossRateUp) {
		return
	}
	a.inner.Write(seg)
}

// Tick passes through to the underlying adapter.
func (a *LossyTCPOverIPv4Adapter) Tick(msSinceLastTick uint64) {
	a.inner.Tick(msSinceLastTick)
}

// Config returns the underlying adapter configuration.
func (a *LossyTCPOverIPv4Adapter) Config() *FdAdapterConfig {
	return a.inner.Config()
}

// SetConfig sets the configuration on the underlying adapter.
func (a *LossyTCPOverIPv4Adapter) SetConfig(config FdAdapterConfig) {
	a.inner.SetConfig(config)
}
