package socket

// Adapters that connect the TCPConnection to real Linux TUN/TAP devices.
//
// These mirror the behavior of:
//   - TCPOverIPv4OverTunFdAdapter   (libsponge/tcp_helpers/tuntap_adapter.hh/.cc)
//   - TCPOverIPv4OverEthernetAdapter (same header/cc)
//
// The TUN adapter works at the IPv4 layer; the TAP adapter uses the existing
// NetworkInterface implementation to translate between IPv4 datagrams and
// Ethernet frames.

import (
	"fmt"

	"sponge-go/netif"
	"sponge-go/tcp"
	"sponge-go/tuntap"
)

// TCPOverIPv4OverTunAdapter reads/writes IPv4 packets on a TUN device.
type TCPOverIPv4OverTunAdapter struct {
	TCPOverIPv4AdapterBase
	dev  *tuntap.Device
	pkts chan []byte
}

// NewTCPOverIPv4OverTunAdapter creates a new TUN-based adapter.
func NewTCPOverIPv4OverTunAdapter(dev *tuntap.Device) (*TCPOverIPv4OverTunAdapter, error) {
	if dev == nil || !dev.IsTUN() {
		return nil, fmt.Errorf("tun_adapter: device must be a TUN device")
	}
	adapter := &TCPOverIPv4OverTunAdapter{
		dev:  dev,
		// small buffered channel is enough; backpressure will block the reader goroutine,
		// but never the TCP event loop goroutine
		pkts: make(chan []byte, 128),
	}

	// Reader goroutine: blocks in ReadPacket and feeds raw IPv4 packets into pkts.
	go func() {
		buf := make([]byte, 65535)
		for {
			n, err := adapter.dev.ReadPacket(buf)
			if err != nil {
				// Device closed or I/O error: stop feeding new packets.
				close(adapter.pkts)
				return
			}
			if n == 0 {
				continue
			}
			pkt := make([]byte, n)
			copy(pkt, buf[:n])
			adapter.pkts <- pkt
		}
	}()

	return adapter, nil
}

// Read reads an IPv4 packet from the TUN device and unwraps it into a TCP segment.
func (a *TCPOverIPv4OverTunAdapter) Read() *tcp.TCPSegment {
	select {
	case data, ok := <-a.pkts:
		if !ok || len(data) == 0 {
			return nil
		}
		dgram := netif.NewInternetDatagram()
		if err := dgram.Parse(data); err != nil {
			return nil
		}
		return a.UnwrapTCPInIP(dgram)
	default:
		// No packet available right now.
		return nil
	}
}

// Write wraps a TCP segment in an IPv4 datagram and writes it to the TUN device.
func (a *TCPOverIPv4OverTunAdapter) Write(seg *tcp.TCPSegment) {
	dgram := a.WrapTCPInIP(seg)
	_, _ = a.dev.WritePacket(dgram.Serialize())
}

// Tick is a no-op for TUN adapters (no internal timers).
func (a *TCPOverIPv4OverTunAdapter) Tick(msSinceLastTick uint64) {
	_ = msSinceLastTick
}

// TCPOverIPv4OverEthernetTapAdapter reads/writes Ethernet frames on a TAP
// device and uses NetworkInterface to translate frames to/from IPv4 datagrams.
type TCPOverIPv4OverEthernetTapAdapter struct {
	TCPOverIPv4AdapterBase

	dev     *tuntap.Device
	iface   *netif.NetworkInterface
	nextHop netif.Address
	frames  chan []byte
}

// NewTCPOverIPv4OverEthernetTapAdapter creates a new TAP-based adapter.
//
// ethAddr: local Ethernet address
// ipAddr:  local IP address
// nextHop: IP address of next hop (router/default gateway)
func NewTCPOverIPv4OverEthernetTapAdapter(dev *tuntap.Device, ethAddr netif.EthernetAddress, ipAddr netif.Address, nextHop netif.Address) (*TCPOverIPv4OverEthernetTapAdapter, error) {
	if dev == nil || dev.IsTUN() {
		return nil, fmt.Errorf("tun_adapter: device must be a TAP device")
	}

	adapter := &TCPOverIPv4OverEthernetTapAdapter{
		dev:     dev,
		iface:   netif.NewNetworkInterface(ethAddr, ipAddr),
		nextHop: nextHop,
		frames:  make(chan []byte, 128),
	}

	// Linux TAP devices often ignore the very first frame; send a dummy frame
	// to "prime the pump", matching the C++ implementation.
	dummy := netif.NewEthernetFrame()
	_, _ = adapter.dev.WritePacket(dummy.Serialize())

	// Reader goroutine: blocks in ReadPacket and feeds raw Ethernet frames into frames.
	go func() {
		buf := make([]byte, 65535)
		for {
			n, err := adapter.dev.ReadPacket(buf)
			if err != nil {
				close(adapter.frames)
				return
			}
			if n == 0 {
				continue
			}
			pkt := make([]byte, n)
			copy(pkt, buf[:n])
			adapter.frames <- pkt
		}
	}()

	return adapter, nil
}

// Read reads an Ethernet frame from TAP, feeds it into NetworkInterface,
// and returns a TCP segment if one is produced.
func (a *TCPOverIPv4OverEthernetTapAdapter) Read() *tcp.TCPSegment {
	select {
	case data, ok := <-a.frames:
		if !ok || len(data) == 0 {
			return nil
		}

		frame := netif.NewEthernetFrame()
		if err := frame.Parse(data); err != nil {
			return nil
		}

		dgram := a.iface.RecvFrame(frame)
		a.sendPending()

		if dgram != nil {
			return a.UnwrapTCPInIP(dgram)
		}
		return nil
	default:
		// No frame available right now.
		return nil
	}
}

// Write wraps a TCP segment in IPv4 and sends it via the NetworkInterface/TAP.
func (a *TCPOverIPv4OverEthernetTapAdapter) Write(seg *tcp.TCPSegment) {
	dgram := a.WrapTCPInIP(seg)
	a.iface.SendDatagram(dgram, a.nextHop)
	a.sendPending()
}

// Tick advances the NetworkInterface state and flushes pending frames.
func (a *TCPOverIPv4OverEthernetTapAdapter) Tick(msSinceLastTick uint64) {
	a.iface.Tick(msSinceLastTick)
	a.sendPending()
}

// sendPending writes any pending frames from NetworkInterface to TAP.
func (a *TCPOverIPv4OverEthernetTapAdapter) sendPending() {
	for {
		frame := a.iface.PopFrame()
		if frame == nil {
			break
		}
		_, _ = a.dev.WritePacket(frame.Serialize())
	}
}
