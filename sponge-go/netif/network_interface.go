package netif

const (
	ARPTableTTL   = 30000 // 30 seconds - how long an ARP mapping is valid
	ARPRequestTTL = 5000  // 5 seconds - how long to wait before retrying ARP request
)

type arpEntry struct {
	ethernetAddr EthernetAddress
	timestamp    uint64
}

type pendingEntry struct {
	timestamp uint64
	datagrams []*InternetDatagram
}

// NetworkInterface translates between IP datagrams and Ethernet frames
//
// This module is the lowest layer of a TCP/IP stack (connecting IP with
// the lower-layer network protocol, e.g. Ethernet). But the same module
// is also used repeatedly as part of a router: a router generally has
// many network interfaces, and the router's job is to route Internet
// datagrams between the different interfaces.
//
// The network interface translates datagrams (coming from the "customer,"
// e.g. a TCP/IP stack or router) into Ethernet frames. To fill in the
// Ethernet destination address, it looks up the Ethernet address of the
// next IP hop of each datagram, making requests with the Address Resolution
// Protocol (ARP). In the opposite direction, the network interface accepts
// Ethernet frames, checks if they are intended for it, and if so, processes
// the payload depending on its type. If it's an IPv4 datagram, the network
// interface passes it up the stack. If it's an ARP request or reply, the
// network interface processes the frame and learns or replies as necessary.
type NetworkInterface struct {
	ethernetAddress EthernetAddress
	ipAddress       Address
	framesOut       []*EthernetFrame
	arpTable        map[uint32]arpEntry
	pendingArp      map[uint32]*pendingEntry
	currentTime     uint64
}

// NewNetworkInterface creates a new NetworkInterface
func NewNetworkInterface(ethAddr EthernetAddress, ipAddr Address) *NetworkInterface {
	return &NetworkInterface{
		ethernetAddress: ethAddr,
		ipAddress:       ipAddr,
		framesOut:       make([]*EthernetFrame, 0),
		arpTable:        make(map[uint32]arpEntry),
		pendingArp:      make(map[uint32]*pendingEntry),
	}
}

// FramesOut returns the queue of outgoing Ethernet frames
func (n *NetworkInterface) FramesOut() []*EthernetFrame {
	return n.framesOut
}

// PopFrame removes and returns the first frame from the output queue
func (n *NetworkInterface) PopFrame() *EthernetFrame {
	if len(n.framesOut) == 0 {
		return nil
	}
	frame := n.framesOut[0]
	n.framesOut = n.framesOut[1:]
	return frame
}

// SendDatagram sends an IPv4 datagram, encapsulated in an Ethernet frame
// (if it knows the Ethernet destination address).
//
// Will need to use ARP to look up the Ethernet destination address for the
// next hop. "Sending" is accomplished by pushing the frame onto the framesOut queue.
//
// Parameters:
//   - dgram: the IPv4 datagram to be sent
//   - nextHop: the IP address of the interface to send it to (typically a router
//     or default gateway, but may also be another host if directly connected
//     to the same network as the destination)
func (n *NetworkInterface) SendDatagram(dgram *InternetDatagram, nextHop Address) {
	ip := nextHop.IPv4Numeric()

	// Check ARP table
	if entry, ok := n.arpTable[ip]; ok && n.currentTime-entry.timestamp < ARPTableTTL {
		n.sendIPv4Frame(dgram, entry.ethernetAddr)
		return
	}

	// Check pending ARP
	if pending, ok := n.pendingArp[ip]; ok && n.currentTime-pending.timestamp < ARPRequestTTL {
		pending.datagrams = append(pending.datagrams, dgram)
		return
	}

	// Send ARP request and queue datagram
	n.sendARPRequest(ip)
	n.pendingArp[ip] = &pendingEntry{
		timestamp: n.currentTime,
		datagrams: []*InternetDatagram{dgram},
	}
}

func (n *NetworkInterface) RecvFrame(frame *EthernetFrame) *InternetDatagram {
	// Check destination
	if frame.Header().Dst != n.ethernetAddress && frame.Header().Dst != ETHERNET_BROADCAST {
		return nil
	}

	switch frame.Header().Type {
	case TYPE_IPv4:
		dgram := NewInternetDatagram()
		if dgram.Parse(frame.Payload()) != nil {
			return nil
		}
		return dgram

	case TYPE_ARP:
		arp := NewARPMessage()
		if arp.Parse(frame.Payload()) != nil {
			return nil
		}

		// Learn sender's address
		n.arpTable[arp.SenderIPAddr] = arpEntry{
			ethernetAddr: arp.SenderEthernetAddr,
			timestamp:    n.currentTime,
		}

		// Reply if request for our IP
		if arp.Opcode == ARP_OPCODE_REQUEST && arp.TargetIPAddr == n.ipAddress.IPv4Numeric() {
			n.sendARPReply(arp.SenderEthernetAddr, arp.SenderIPAddr)
		}

		// Send pending datagrams
		if pending, ok := n.pendingArp[arp.SenderIPAddr]; ok {
			for _, dgram := range pending.datagrams {
				n.sendIPv4Frame(dgram, arp.SenderEthernetAddr)
			}
			delete(n.pendingArp, arp.SenderIPAddr)
		}
	}

	return nil
}

// Tick is called periodically when time elapses
func (n *NetworkInterface) Tick(msSinceLastTick uint64) {
	n.currentTime += msSinceLastTick
}

func (n *NetworkInterface) sendIPv4Frame(dgram *InternetDatagram, dstEth EthernetAddress) {
	frame := NewEthernetFrame()
	frame.Header().Src = n.ethernetAddress
	frame.Header().Dst = dstEth
	frame.Header().Type = TYPE_IPv4
	frame.SetPayload(dgram.Serialize())
	n.framesOut = append(n.framesOut, frame)
}

func (n *NetworkInterface) sendARPRequest(targetIP uint32) {
	arp := NewARPMessage()
	arp.Opcode = ARP_OPCODE_REQUEST
	arp.SenderEthernetAddr = n.ethernetAddress
	arp.SenderIPAddr = n.ipAddress.IPv4Numeric()
	arp.TargetIPAddr = targetIP

	frame := NewEthernetFrame()
	frame.Header().Src = n.ethernetAddress
	frame.Header().Dst = ETHERNET_BROADCAST
	frame.Header().Type = TYPE_ARP
	frame.SetPayload(arp.Serialize())
	n.framesOut = append(n.framesOut, frame)
}

func (n *NetworkInterface) sendARPReply(dstEth EthernetAddress, dstIP uint32) {
	arp := NewARPMessage()
	arp.Opcode = ARP_OPCODE_REPLY
	arp.SenderEthernetAddr = n.ethernetAddress
	arp.SenderIPAddr = n.ipAddress.IPv4Numeric()
	arp.TargetEthernetAddr = dstEth
	arp.TargetIPAddr = dstIP

	frame := NewEthernetFrame()
	frame.Header().Src = n.ethernetAddress
	frame.Header().Dst = dstEth
	frame.Header().Type = TYPE_ARP
	frame.SetPayload(arp.Serialize())
	n.framesOut = append(n.framesOut, frame)
}
