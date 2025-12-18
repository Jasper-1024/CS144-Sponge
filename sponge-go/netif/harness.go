package netif

import (
	"bytes"
	"fmt"
	"testing"
)

// NetworkInterfaceTestHarness provides testing utilities for NetworkInterface
type NetworkInterfaceTestHarness struct {
	t              *testing.T
	testName       string
	iface          *NetworkInterface
	stepsExecuted  []string
}

// NewNetworkInterfaceTestHarness creates a new test harness
func NewNetworkInterfaceTestHarness(t *testing.T, testName string, ethAddr EthernetAddress, ipAddr Address) *NetworkInterfaceTestHarness {
	h := &NetworkInterfaceTestHarness{
		t:              t,
		testName:       testName,
		iface:          NewNetworkInterface(ethAddr, ipAddr),
		stepsExecuted:  make([]string, 0),
	}
	h.stepsExecuted = append(h.stepsExecuted,
		fmt.Sprintf("Initialized with (ethernet_address=%s, ip_address=%s)", ethAddr, ipAddr.IP()))
	return h
}

// Execute runs a test step
func (h *NetworkInterfaceTestHarness) Execute(step NetworkInterfaceTestStep) {
	h.t.Helper()
	if err := step.Execute(h.iface); err != nil {
		h.t.Fatalf("Test '%s' failed on step '%s': %v\nSteps executed: %v",
			h.testName, step.Description(), err, h.stepsExecuted)
	}
	h.stepsExecuted = append(h.stepsExecuted, step.Description())
}

// NetworkInterfaceTestStep is the interface for test steps
type NetworkInterfaceTestStep interface {
	Description() string
	Execute(iface *NetworkInterface) error
}

// SendDatagram action: send an IP datagram
type SendDatagram struct {
	Dgram   *InternetDatagram
	NextHop Address
}

func (s SendDatagram) Description() string {
	return fmt.Sprintf("request to send datagram (to next hop %s): %s",
		s.NextHop.IP(), s.Dgram.Header().Summary())
}

func (s SendDatagram) Execute(iface *NetworkInterface) error {
	iface.SendDatagram(s.Dgram, s.NextHop)
	return nil
}

// ReceiveFrame action: receive an Ethernet frame
type ReceiveFrame struct {
	Frame    *EthernetFrame
	Expected *InternetDatagram // nil if no datagram expected
}

func (r ReceiveFrame) Description() string {
	return fmt.Sprintf("frame arrives (%s)", r.Frame.String())
}

func (r ReceiveFrame) Execute(iface *NetworkInterface) error {
	result := iface.RecvFrame(r.Frame)

	if result == nil && r.Expected == nil {
		return nil
	} else if result != nil && r.Expected == nil {
		return fmt.Errorf("an arriving Ethernet frame was passed up the stack as an Internet datagram, but was not expected to be")
	} else if r.Expected != nil && result == nil {
		return fmt.Errorf("an arriving Ethernet frame was expected to be passed up the stack as an Internet datagram, but wasn't")
	} else if !bytes.Equal(result.Serialize(), r.Expected.Serialize()) {
		return fmt.Errorf("NetworkInterface::recv_frame() produced a different Internet datagram than was expected")
	}
	return nil
}

// ExpectFrame expectation: expect a specific frame to be sent
type ExpectFrame struct {
	Expected *EthernetFrame
}

func (e ExpectFrame) Description() string {
	return fmt.Sprintf("frame transmitted (%s)", e.Expected.String())
}

func (e ExpectFrame) Execute(iface *NetworkInterface) error {
	if len(iface.FramesOut()) == 0 {
		return fmt.Errorf("NetworkInterface was expected to send an Ethernet frame, but did not")
	}

	actual := iface.FramesOut()[0]
	iface.PopFrame()

	if !bytes.Equal(actual.Serialize(), e.Expected.Serialize()) {
		return fmt.Errorf("NetworkInterface sent a different Ethernet frame than was expected:\nactual:   %s\nexpected: %s",
			actual.String(), e.Expected.String())
	}
	return nil
}

// ExpectNoFrame expectation: expect no frame to be sent
type ExpectNoFrame struct{}

func (e ExpectNoFrame) Description() string {
	return "no frame transmitted"
}

func (e ExpectNoFrame) Execute(iface *NetworkInterface) error {
	if len(iface.FramesOut()) > 0 {
		return fmt.Errorf("NetworkInterface sent an Ethernet frame although none was expected: %s",
			iface.FramesOut()[0].String())
	}
	return nil
}

// Tick action: advance time
type Tick struct {
	MS uint64
}

func (t Tick) Description() string {
	return fmt.Sprintf("%d ms pass", t.MS)
}

func (t Tick) Execute(iface *NetworkInterface) error {
	iface.Tick(t.MS)
	return nil
}

// Helper functions for creating test data

// MakeDatagram creates a test datagram
func MakeDatagram(srcIP, dstIP string) *InternetDatagram {
	dgram := NewInternetDatagram()
	dgram.Header().Src = NewAddress(srcIP, 0).IPv4Numeric()
	dgram.Header().Dst = NewAddress(dstIP, 0).IPv4Numeric()
	dgram.SetPayloadString("hello")
	dgram.Header().Len = uint16(dgram.Header().HLen*4 + uint8(len(dgram.Payload())))
	return dgram
}

// MakeARP creates a test ARP message
func MakeARP(opcode uint16, senderEth EthernetAddress, senderIP string,
	targetEth EthernetAddress, targetIP string) *ARPMessage {
	arp := NewARPMessage()
	arp.Opcode = opcode
	arp.SenderEthernetAddr = senderEth
	arp.SenderIPAddr = NewAddress(senderIP, 0).IPv4Numeric()
	arp.TargetEthernetAddr = targetEth
	arp.TargetIPAddr = NewAddress(targetIP, 0).IPv4Numeric()
	return arp
}

// MakeFrame creates a test Ethernet frame
func MakeFrame(src, dst EthernetAddress, frameType uint16, payload []byte) *EthernetFrame {
	frame := NewEthernetFrame()
	frame.Header().Src = src
	frame.Header().Dst = dst
	frame.Header().Type = frameType
	frame.SetPayload(payload)
	return frame
}

// RandomPrivateEthernetAddress generates a random private Ethernet address
func RandomPrivateEthernetAddress(seed int) EthernetAddress {
	// Use a simple deterministic approach for reproducibility
	addr := EthernetAddress{}
	for i := 0; i < 6; i++ {
		seed = seed*1103515245 + 12345
		addr[i] = byte(seed >> 16)
	}
	addr[0] |= 0x02 // Set locally administered bit
	addr[0] &= 0xfe // Clear multicast bit
	return addr
}
