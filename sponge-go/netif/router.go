package netif

// AsyncNetworkInterface wraps NetworkInterface to make the host-side
// interface asynchronous: instead of returning received datagrams
// immediately (from the RecvFrame method), it stores them for
// later retrieval. Otherwise, behaves identically to the underlying
// implementation of NetworkInterface.
type AsyncNetworkInterface struct {
	*NetworkInterface
	datagramsOut []*InternetDatagram
}

// NewAsyncNetworkInterface creates a new AsyncNetworkInterface
func NewAsyncNetworkInterface(ethAddr EthernetAddress, ipAddr Address) *AsyncNetworkInterface {
	return &AsyncNetworkInterface{
		NetworkInterface: NewNetworkInterface(ethAddr, ipAddr),
		datagramsOut:     make([]*InternetDatagram, 0),
	}
}

// NewAsyncNetworkInterfaceFrom creates an AsyncNetworkInterface from an existing NetworkInterface
func NewAsyncNetworkInterfaceFrom(iface *NetworkInterface) *AsyncNetworkInterface {
	return &AsyncNetworkInterface{
		NetworkInterface: iface,
		datagramsOut:     make([]*InternetDatagram, 0),
	}
}

// RecvFrame receives an Ethernet frame and responds appropriately.
// - If type is IPv4, pushes to the datagramsOut queue for later retrieval by the owner.
// - If type is ARP request, learn a mapping from the "sender" fields, and send an ARP reply.
// - If type is ARP reply, learn a mapping from the "target" fields.
func (a *AsyncNetworkInterface) RecvFrame(frame *EthernetFrame) {
	dgram := a.NetworkInterface.RecvFrame(frame)
	if dgram != nil {
		a.datagramsOut = append(a.datagramsOut, dgram)
	}
}

// DatagramsOut returns the queue of Internet datagrams that have been received
func (a *AsyncNetworkInterface) DatagramsOut() []*InternetDatagram {
	return a.datagramsOut
}

// PopDatagram removes and returns the first datagram from the queue
func (a *AsyncNetworkInterface) PopDatagram() *InternetDatagram {
	if len(a.datagramsOut) == 0 {
		return nil
	}
	dgram := a.datagramsOut[0]
	a.datagramsOut = a.datagramsOut[1:]
	return dgram
}

// ClearDatagrams clears the datagram queue
func (a *AsyncNetworkInterface) ClearDatagrams() {
	a.datagramsOut = a.datagramsOut[:0]
}

// Router has multiple network interfaces and performs longest-prefix-match
// routing between them.
type Router struct {
	interfaces []*AsyncNetworkInterface
	// Routing table entries. We keep a simple slice and perform a linear
	// longest-prefix match search for each datagram, which is sufficient
	// for the small table sizes used in the labs.
	routes []routeEntry
}

// routeEntry stores a single routing rule.
type routeEntry struct {
	prefix uint32   // route_prefix
	length uint8    // prefix_length (number of high-order bits to match)
	next   *Address // optional next_hop; nil => directly attached network
	iface  int      // index into Router.interfaces
}

// NewRouter creates a new Router
func NewRouter() *Router {
	return &Router{
		interfaces: make([]*AsyncNetworkInterface, 0),
	}
}

// AddInterface adds an interface to the router
// Returns the index of the interface after it has been added
func (r *Router) AddInterface(iface *AsyncNetworkInterface) int {
	r.interfaces = append(r.interfaces, iface)
	return len(r.interfaces) - 1
}

// Interface accesses an interface by index
func (r *Router) Interface(n int) *AsyncNetworkInterface {
	if n < 0 || n >= len(r.interfaces) {
		return nil
	}
	return r.interfaces[n]
}

// NumInterfaces returns the number of interfaces
func (r *Router) NumInterfaces() int {
	return len(r.interfaces)
}

// AddRoute adds a route (a forwarding rule)
//
// Parameters:
//   - routePrefix: The "up-to-32-bit" IPv4 address prefix to match the datagram's
//     destination address against
//   - prefixLength: For this route to be applicable, how many high-order
//     (most-significant) bits of the route_prefix will need to match the
//     corresponding bits of the datagram's destination address?
//   - nextHop: The IP address of the next hop. Will be nil if the network is
//     directly attached to the router (in which case, the next hop address
//     should be the datagram's final destination).
//   - interfaceNum: The index of the interface to send the datagram out on.
func (r *Router) AddRoute(routePrefix uint32, prefixLength uint8, nextHop *Address, interfaceNum int) {
	if interfaceNum < 0 || interfaceNum >= len(r.interfaces) {
		// Silently ignore invalid interfaces (tests never supply them).
		return
	}
	entry := routeEntry{
		prefix: routePrefix,
		length: prefixLength,
		next:   nextHop,
		iface:  interfaceNum,
	}
	r.routes = append(r.routes, entry)
}

// routeOneDatagram sends a single datagram from the appropriate outbound interface
// to the next hop, as specified by the route with the longest prefix_length that
// matches the datagram's destination address.
//
// TODO: Your code here
//
// Steps:
// 1. Find the longest-prefix match in the routing table:
//   - For each route entry, compute the mask from prefix_length
//   - Check if (destination & mask) == (route_prefix & mask)
//   - Track the route with the longest matching prefix_length
//
// 2. If no route matches, drop the datagram (return without doing anything)
//
// 3. Check TTL:
//   - If TTL is 0 or would become 0 after decrement, drop the datagram
//
// 4. Decrement the TTL
//
// 5. Send the datagram out the appropriate interface:
//   - If next_hop is nil (directly attached network), use the datagram's
//     destination address as the next hop
//   - Otherwise, use the next_hop from the routing table entry
//   - Call iface.SendDatagram(dgram, nextHop)
func (r *Router) routeOneDatagram(dgram *InternetDatagram) {
	panic("not implemented")
}

// Route routes packets between the interfaces.
// Go through all the interfaces, and route every incoming datagram to its
// proper outgoing interface.
//
// TODO: Your code here
//
// For each interface:
//   - While there are datagrams in the interface's output queue
//   - Pop each datagram and call routeOneDatagram
func (r *Router) Route() {
	panic("not implemented")
}
