package netif

import (
	"bytes"
	"fmt"
	"testing"
)

// Host simulates a network host with send/receive capabilities
type Host struct {
	name                 string
	myAddress            Address
	iface                *AsyncNetworkInterface
	nextHop              Address
	expectingToReceive   []*InternetDatagram
	payloadCounter       int
}

// NewHost creates a new simulated host
func NewHost(name string, myAddress Address, nextHop Address, seed int) *Host {
	return &Host{
		name:               name,
		myAddress:          myAddress,
		iface:              NewAsyncNetworkInterface(RandomPrivateEthernetAddress(seed), myAddress),
		nextHop:            nextHop,
		expectingToReceive: make([]*InternetDatagram, 0),
	}
}

// SendTo sends a datagram to the destination with optional TTL
func (h *Host) SendTo(destination Address, ttl uint8) *InternetDatagram {
	dgram := NewInternetDatagram()
	dgram.Header().Src = h.myAddress.IPv4Numeric()
	dgram.Header().Dst = destination.IPv4Numeric()
	h.payloadCounter++
	dgram.SetPayloadString(fmt.Sprintf("random payload: {%d}", h.payloadCounter))
	dgram.Header().Len = uint16(dgram.Header().HLen*4 + uint8(len(dgram.Payload())))
	dgram.Header().TTL = ttl

	h.iface.SendDatagram(dgram, h.nextHop)
	return dgram
}

// SendToDefault sends with default TTL of 64
func (h *Host) SendToDefault(destination Address) *InternetDatagram {
	return h.SendTo(destination, 64)
}

// Address returns the host's address
func (h *Host) Address() Address {
	return h.myAddress
}

// Interface returns the host's network interface
func (h *Host) Interface() *AsyncNetworkInterface {
	return h.iface
}

// Name returns the host's name
func (h *Host) Name() string {
	return h.name
}

// Expect adds an expected datagram to receive
func (h *Host) Expect(dgram *InternetDatagram) {
	h.expectingToReceive = append(h.expectingToReceive, dgram)
}

// isExpecting checks if a datagram is expected
func (h *Host) isExpecting(dgram *InternetDatagram) bool {
	for _, expected := range h.expectingToReceive {
		if bytes.Equal(dgram.Serialize(), expected.Serialize()) {
			return true
		}
	}
	return false
}

// removeExpectation removes an expected datagram
func (h *Host) removeExpectation(dgram *InternetDatagram) {
	for i, expected := range h.expectingToReceive {
		if bytes.Equal(dgram.Serialize(), expected.Serialize()) {
			h.expectingToReceive = append(h.expectingToReceive[:i], h.expectingToReceive[i+1:]...)
			return
		}
	}
}

// Check verifies all expected datagrams were received
func (h *Host) Check() error {
	for len(h.iface.DatagramsOut()) > 0 {
		dgram := h.iface.PopDatagram()
		if !h.isExpecting(dgram) {
			return fmt.Errorf("Host %s received unexpected Internet datagram: %s payload=\"%s\"",
				h.name, dgram.Header().Summary(), string(dgram.Payload()))
		}
		h.removeExpectation(dgram)
	}

	if len(h.expectingToReceive) > 0 {
		expected := h.expectingToReceive[0]
		return fmt.Errorf("Host %s did NOT receive an expected Internet datagram: %s payload=\"%s\"",
			h.name, expected.Header().Summary(), string(expected.Payload()))
	}
	return nil
}

// Network manages router and hosts, simulates physical connections
type Network struct {
	router *Router
	hosts  map[string]*Host

	// Interface IDs
	defaultID int
	eth0ID    int
	eth1ID    int
	eth2ID    int
	uun3ID    int
	hs4ID     int
	mit5ID    int
}

// randomRouterEthernetAddress generates a router-style Ethernet address
func randomRouterEthernetAddress(seed int) EthernetAddress {
	addr := RandomPrivateEthernetAddress(seed)
	addr[0] = 0x02
	addr[1] = 0
	addr[2] = 0
	return addr
}

// NewNetwork creates a new network simulation
func NewNetwork() *Network {
	n := &Network{
		router: NewRouter(),
		hosts:  make(map[string]*Host),
	}

	// Add router interfaces
	n.defaultID = n.router.AddInterface(NewAsyncNetworkInterface(
		randomRouterEthernetAddress(100), NewAddress("171.67.76.46", 0)))
	n.eth0ID = n.router.AddInterface(NewAsyncNetworkInterface(
		randomRouterEthernetAddress(101), NewAddress("10.0.0.1", 0)))
	n.eth1ID = n.router.AddInterface(NewAsyncNetworkInterface(
		randomRouterEthernetAddress(102), NewAddress("172.16.0.1", 0)))
	n.eth2ID = n.router.AddInterface(NewAsyncNetworkInterface(
		randomRouterEthernetAddress(103), NewAddress("192.168.0.1", 0)))
	n.uun3ID = n.router.AddInterface(NewAsyncNetworkInterface(
		randomRouterEthernetAddress(104), NewAddress("198.178.229.1", 0)))
	n.hs4ID = n.router.AddInterface(NewAsyncNetworkInterface(
		randomRouterEthernetAddress(105), NewAddress("143.195.0.2", 0)))
	n.mit5ID = n.router.AddInterface(NewAsyncNetworkInterface(
		randomRouterEthernetAddress(106), NewAddress("128.30.76.255", 0)))

	// Add hosts
	n.hosts["applesauce"] = NewHost("applesauce", NewAddress("10.0.0.2", 0), NewAddress("10.0.0.1", 0), 200)
	n.hosts["default_router"] = NewHost("default_router", NewAddress("171.67.76.1", 0), NewAddress("0.0.0.0", 0), 201)
	n.hosts["cherrypie"] = NewHost("cherrypie", NewAddress("192.168.0.2", 0), NewAddress("192.168.0.1", 0), 202)
	n.hosts["hs_router"] = NewHost("hs_router", NewAddress("143.195.0.1", 0), NewAddress("0.0.0.0", 0), 203)
	n.hosts["dm42"] = NewHost("dm42", NewAddress("198.178.229.42", 0), NewAddress("198.178.229.1", 0), 204)
	n.hosts["dm43"] = NewHost("dm43", NewAddress("198.178.229.43", 0), NewAddress("198.178.229.1", 0), 205)

	// Add routes
	n.router.AddRoute(ip("0.0.0.0"), 0, addrPtr("171.67.76.1"), n.defaultID)
	n.router.AddRoute(ip("10.0.0.0"), 8, nil, n.eth0ID)
	n.router.AddRoute(ip("172.16.0.0"), 16, nil, n.eth1ID)
	n.router.AddRoute(ip("192.168.0.0"), 24, nil, n.eth2ID)
	n.router.AddRoute(ip("198.178.229.0"), 24, nil, n.uun3ID)
	n.router.AddRoute(ip("143.195.0.0"), 17, addrPtr("143.195.0.1"), n.hs4ID)
	n.router.AddRoute(ip("143.195.128.0"), 18, addrPtr("143.195.0.1"), n.hs4ID)
	n.router.AddRoute(ip("143.195.192.0"), 19, addrPtr("143.195.0.1"), n.hs4ID)
	n.router.AddRoute(ip("128.30.76.255"), 16, addrPtr("128.30.0.1"), n.mit5ID)

	return n
}

// Helper to convert IP string to uint32
func ip(s string) uint32 {
	return NewAddress(s, 0).IPv4Numeric()
}

// Helper to create Address pointer
func addrPtr(s string) *Address {
	addr := NewAddress(s, 0)
	return &addr
}

// Host returns a host by name
func (n *Network) Host(name string) *Host {
	return n.hosts[name]
}

// Router returns the router
func (n *Network) Router() *Router {
	return n.router
}

// exchangeFrames exchanges frames between two interfaces
func (n *Network) exchangeFrames2(xName string, x *AsyncNetworkInterface, yName string, y *AsyncNetworkInterface) {
	xFrames := make([]*EthernetFrame, len(x.FramesOut()))
	copy(xFrames, x.FramesOut())
	yFrames := make([]*EthernetFrame, len(y.FramesOut()))
	copy(yFrames, y.FramesOut())

	n.deliver(xName, xFrames, yName, y)
	n.deliver(yName, yFrames, xName, x)

	// Clear frames
	for i := 0; i < len(xFrames); i++ {
		x.PopFrame()
	}
	for i := 0; i < len(yFrames); i++ {
		y.PopFrame()
	}
}

// exchangeFrames3 exchanges frames between three interfaces
func (n *Network) exchangeFrames3(xName string, x *AsyncNetworkInterface,
	yName string, y *AsyncNetworkInterface,
	zName string, z *AsyncNetworkInterface) {
	xFrames := make([]*EthernetFrame, len(x.FramesOut()))
	copy(xFrames, x.FramesOut())
	yFrames := make([]*EthernetFrame, len(y.FramesOut()))
	copy(yFrames, y.FramesOut())
	zFrames := make([]*EthernetFrame, len(z.FramesOut()))
	copy(zFrames, z.FramesOut())

	n.deliver(xName, xFrames, yName, y)
	n.deliver(xName, xFrames, zName, z)
	n.deliver(yName, yFrames, xName, x)
	n.deliver(yName, yFrames, zName, z)
	n.deliver(zName, zFrames, xName, x)
	n.deliver(zName, zFrames, yName, y)

	// Clear frames
	for i := 0; i < len(xFrames); i++ {
		x.PopFrame()
	}
	for i := 0; i < len(yFrames); i++ {
		y.PopFrame()
	}
	for i := 0; i < len(zFrames); i++ {
		z.PopFrame()
	}
}

// deliver delivers frames from src to dst
func (n *Network) deliver(_ string, frames []*EthernetFrame, _ string, dst *AsyncNetworkInterface) {
	for _, frame := range frames {
		dst.RecvFrame(frame)
	}
}

// SimulatePhysicalConnections simulates the physical network topology
func (n *Network) SimulatePhysicalConnections() {
	n.exchangeFrames2("router.default", n.router.Interface(n.defaultID),
		"default_router", n.hosts["default_router"].Interface())
	n.exchangeFrames2("router.eth0", n.router.Interface(n.eth0ID),
		"applesauce", n.hosts["applesauce"].Interface())
	n.exchangeFrames2("router.eth2", n.router.Interface(n.eth2ID),
		"cherrypie", n.hosts["cherrypie"].Interface())
	n.exchangeFrames2("router.hs4", n.router.Interface(n.hs4ID),
		"hs_router", n.hosts["hs_router"].Interface())
	n.exchangeFrames3("router.uun3", n.router.Interface(n.uun3ID),
		"dm42", n.hosts["dm42"].Interface(),
		"dm43", n.hosts["dm43"].Interface())
}

// Simulate runs the network simulation
func (n *Network) Simulate() error {
	for i := 0; i < 256; i++ {
		n.router.Route()
		n.SimulatePhysicalConnections()
	}

	for _, host := range n.hosts {
		if err := host.Check(); err != nil {
			return err
		}
	}
	return nil
}

// copyDatagram creates a copy of a datagram with decremented TTL
func copyDatagramWithTTLDecrement(dgram *InternetDatagram) *InternetDatagram {
	copy := NewInternetDatagram()
	copy.Header().Ver = dgram.Header().Ver
	copy.Header().HLen = dgram.Header().HLen
	copy.Header().TOS = dgram.Header().TOS
	copy.Header().Len = dgram.Header().Len
	copy.Header().ID = dgram.Header().ID
	copy.Header().DF = dgram.Header().DF
	copy.Header().MF = dgram.Header().MF
	copy.Header().Offset = dgram.Header().Offset
	copy.Header().TTL = dgram.Header().TTL - 1 // Decrement TTL
	copy.Header().Proto = dgram.Header().Proto
	copy.Header().Cksum = dgram.Header().Cksum
	copy.Header().Src = dgram.Header().Src
	copy.Header().Dst = dgram.Header().Dst
	copy.SetPayload(dgram.Payload())
	return copy
}

// TestRouter tests the Router implementation
// This is a translation of apps/network_simulator.cc
func TestRouter(t *testing.T) {
	t.Run("traffic between two ordinary hosts (applesauce to cherrypie)", func(t *testing.T) {
		network := NewNetwork()
		dgramSent := network.Host("applesauce").SendToDefault(network.Host("cherrypie").Address())
		expected := copyDatagramWithTTLDecrement(dgramSent)
		network.Host("cherrypie").Expect(expected)
		if err := network.Simulate(); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("traffic between two ordinary hosts (cherrypie to applesauce)", func(t *testing.T) {
		network := NewNetwork()
		dgramSent := network.Host("cherrypie").SendToDefault(network.Host("applesauce").Address())
		expected := copyDatagramWithTTLDecrement(dgramSent)
		network.Host("applesauce").Expect(expected)
		if err := network.Simulate(); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("applesauce sending to the Internet", func(t *testing.T) {
		network := NewNetwork()
		dgramSent := network.Host("applesauce").SendToDefault(NewAddress("1.2.3.4", 0))
		expected := copyDatagramWithTTLDecrement(dgramSent)
		network.Host("default_router").Expect(expected)
		if err := network.Simulate(); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("sending to the HS network and Internet", func(t *testing.T) {
		network := NewNetwork()

		// Test 1: applesauce to 143.195.131.17
		dgramSent := network.Host("applesauce").SendToDefault(NewAddress("143.195.131.17", 0))
		expected := copyDatagramWithTTLDecrement(dgramSent)
		network.Host("hs_router").Expect(expected)
		if err := network.Simulate(); err != nil {
			t.Fatal(err)
		}

		// Test 2: cherrypie to 143.195.193.52
		network = NewNetwork()
		dgramSent = network.Host("cherrypie").SendToDefault(NewAddress("143.195.193.52", 0))
		expected = copyDatagramWithTTLDecrement(dgramSent)
		network.Host("hs_router").Expect(expected)
		if err := network.Simulate(); err != nil {
			t.Fatal(err)
		}

		// Test 3: cherrypie to 143.195.223.255
		network = NewNetwork()
		dgramSent = network.Host("cherrypie").SendToDefault(NewAddress("143.195.223.255", 0))
		expected = copyDatagramWithTTLDecrement(dgramSent)
		network.Host("hs_router").Expect(expected)
		if err := network.Simulate(); err != nil {
			t.Fatal(err)
		}

		// Test 4: cherrypie to 143.195.224.0 (should go to default router)
		network = NewNetwork()
		dgramSent = network.Host("cherrypie").SendToDefault(NewAddress("143.195.224.0", 0))
		expected = copyDatagramWithTTLDecrement(dgramSent)
		network.Host("default_router").Expect(expected)
		if err := network.Simulate(); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("two hosts on the same network (dm42 to dm43)", func(t *testing.T) {
		network := NewNetwork()
		dgramSent := network.Host("dm42").SendToDefault(network.Host("dm43").Address())
		expected := copyDatagramWithTTLDecrement(dgramSent)
		network.Host("dm43").Expect(expected)
		if err := network.Simulate(); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("TTL expiration", func(t *testing.T) {
		// TTL = 1, should be dropped after decrement
		network := NewNetwork()
		_ = network.Host("applesauce").SendTo(NewAddress("1.2.3.4", 0), 1)
		// No expectation - datagram should be dropped
		if err := network.Simulate(); err != nil {
			t.Fatal(err)
		}

		// TTL = 0, should be dropped immediately
		network = NewNetwork()
		_ = network.Host("applesauce").SendTo(NewAddress("1.2.3.4", 0), 0)
		// No expectation - datagram should be dropped
		if err := network.Simulate(); err != nil {
			t.Fatal(err)
		}
	})
}
