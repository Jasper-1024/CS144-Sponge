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
//
// TODO: Your code here
//
// Steps:
// 1. Look up the Ethernet address for nextHop in the ARP table
// 2. If found and not expired (within ARPTableTTL):
//   - Send the datagram in an Ethernet frame to that address
//
// 3. If not found or expired:
//   - Check if there's already a pending ARP request for this IP (within ARPRequestTTL)
//   - If yes, just queue the datagram to be sent when the reply arrives
//   - If no, send an ARP request and queue the datagram
func (n *NetworkInterface) SendDatagram(dgram *InternetDatagram, nextHop Address) {
	panic("not implemented")
}

// RecvFrame receives an Ethernet frame and responds appropriately.
//
// If type is IPv4, returns the datagram.
// If type is ARP request, learn a mapping from the "sender" fields, and send an ARP reply.
// If type is ARP reply, learn a mapping from the "sender" fields.
//
// TODO: Your code here
//
// Steps:
// 1. Check if the frame is addressed to us (our Ethernet address or broadcast)
//   - If not, return nil
//
// 2. If the frame type is IPv4:
//   - Parse the payload as an InternetDatagram
//   - Return the datagram
//
// 3. If the frame type is ARP:
//   - Parse the payload as an ARPMessage
//   - Learn the sender's IP-to-Ethernet mapping (update arpTable)
//   - If it's an ARP request for our IP address, send an ARP reply
//   - If we have pending datagrams for the sender's IP, send them now
//   - Return nil
func (n *NetworkInterface) RecvFrame(frame *EthernetFrame) *InternetDatagram {
	panic("not implemented")
}

// Tick is called periodically when time elapses
func (n *NetworkInterface) Tick(msSinceLastTick uint64) {
	n.currentTime += msSinceLastTick
}

// sendIPv4Frame sends an IPv4 datagram in an Ethernet frame
// Helper function - you may use this in your implementation
func (n *NetworkInterface) sendIPv4Frame(dgram *InternetDatagram, dstEth EthernetAddress) {
	frame := NewEthernetFrame()
	frame.Header().Src = n.ethernetAddress
	frame.Header().Dst = dstEth
	frame.Header().Type = TYPE_IPv4
	frame.SetPayload(dgram.Serialize())
	n.framesOut = append(n.framesOut, frame)
}

// sendARPRequest sends an ARP request for the given IP address
// Helper function - you may use this in your implementation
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

// sendARPReply sends an ARP reply to the given Ethernet and IP address
// Helper function - you may use this in your implementation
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
