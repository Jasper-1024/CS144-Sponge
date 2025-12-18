package netif

// ARP timeout constants
const (
	ARPTableTTL   = 30000 // 30 seconds - how long an ARP mapping is valid
	ARPRequestTTL = 5000  // 5 seconds - how long to wait before retrying ARP request
)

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

	// TODO: Add your private members here
	// Hint: You'll need:
	// - ARP table: map IP -> (MAC address, timestamp)
	// - Pending ARP requests: map IP -> (timestamp, queued datagrams)
	// - Current time tracker
}

// NewNetworkInterface creates a new NetworkInterface
func NewNetworkInterface(ethAddr EthernetAddress, ipAddr Address) *NetworkInterface {
	return &NetworkInterface{
		ethernetAddress: ethAddr,
		ipAddress:       ipAddr,
		framesOut:       make([]*EthernetFrame, 0),
		// TODO: Initialize your private members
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
	// TODO: Implement this method
	//
	// Hints:
	// 1. Convert nextHop to uint32 using nextHop.IPv4Numeric()
	// 2. Check if we have the MAC address in our ARP table (and it's not expired)
	// 3. If yes, send the datagram directly in an Ethernet frame
	// 4. If no, check if we already have a pending ARP request (not expired)
	// 5. If no pending request, send an ARP request and queue the datagram
	// 6. If pending request exists, just queue the datagram
	_ = dgram
	_ = nextHop
}

// RecvFrame receives an Ethernet frame and responds appropriately.
//
// If type is IPv4, returns the datagram.
// If type is ARP request, learn a mapping from the "sender" fields, and send an ARP reply.
// If type is ARP reply, learn a mapping from the "sender" fields.
//
// Returns the IPv4 datagram if the frame contains one destined for us, nil otherwise.
func (n *NetworkInterface) RecvFrame(frame *EthernetFrame) *InternetDatagram {
	// TODO: Implement this method
	//
	// Hints:
	// 1. Check if frame is destined for us (our MAC or broadcast)
	// 2. If IPv4 frame: parse and return the datagram
	// 3. If ARP frame:
	//    a. Parse the ARP message
	//    b. Learn the sender's MAC address (update ARP table)
	//    c. If it's a request for our IP, send an ARP reply
	//    d. If we have pending datagrams for the sender's IP, send them now
	_ = frame
	return nil
}

// Tick is called periodically when time elapses
func (n *NetworkInterface) Tick(msSinceLastTick uint64) {
	// TODO: Implement this method
	//
	// Hint: Update your internal time tracker
	_ = msSinceLastTick
}
