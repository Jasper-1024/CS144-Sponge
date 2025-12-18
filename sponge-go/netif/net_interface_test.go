package netif

import (
	"testing"
)

// TestNetInterface tests the NetworkInterface implementation
// This is a translation of tests/net_interface.cc

func TestNetInterface(t *testing.T) {
	// Test 1: typical ARP workflow
	t.Run("typical ARP workflow", func(t *testing.T) {
		localEth := RandomPrivateEthernetAddress(1)
		test := NewNetworkInterfaceTestHarness(t, "typical ARP workflow", localEth, NewAddress("4.3.2.1", 0))

		datagram := MakeDatagram("5.6.7.8", "13.12.11.10")
		test.Execute(SendDatagram{Dgram: datagram, NextHop: NewAddress("192.168.0.1", 0)})

		// outgoing datagram should result in an ARP request
		test.Execute(ExpectFrame{Expected: MakeFrame(
			localEth,
			ETHERNET_BROADCAST,
			TYPE_ARP,
			MakeARP(ARP_OPCODE_REQUEST, localEth, "4.3.2.1", EthernetAddress{}, "192.168.0.1").Serialize(),
		)})
		test.Execute(ExpectNoFrame{})

		targetEth := RandomPrivateEthernetAddress(2)

		test.Execute(Tick{MS: 800})
		test.Execute(ExpectNoFrame{})

		// ARP reply should result in the queued datagram getting sent
		test.Execute(ReceiveFrame{
			Frame: MakeFrame(
				targetEth,
				localEth,
				TYPE_ARP,
				MakeARP(ARP_OPCODE_REPLY, targetEth, "192.168.0.1", localEth, "4.3.2.1").Serialize(),
			),
			Expected: nil,
		})

		test.Execute(ExpectFrame{Expected: MakeFrame(localEth, targetEth, TYPE_IPv4, datagram.Serialize())})
		test.Execute(ExpectNoFrame{})

		// any IP reply directed for our Ethernet address should be passed up the stack
		replyDatagram := MakeDatagram("13.12.11.10", "5.6.7.8")
		test.Execute(ReceiveFrame{
			Frame:    MakeFrame(targetEth, localEth, TYPE_IPv4, replyDatagram.Serialize()),
			Expected: replyDatagram,
		})
		test.Execute(ExpectNoFrame{})

		// incoming frames to another Ethernet address (not ours) should be ignored
		anotherEth := EthernetAddress{1, 1, 1, 1, 1, 1}
		test.Execute(ReceiveFrame{
			Frame:    MakeFrame(targetEth, anotherEth, TYPE_IPv4, replyDatagram.Serialize()),
			Expected: nil,
		})
	})

	// Test 2: reply to ARP request
	t.Run("reply to ARP request", func(t *testing.T) {
		localEth := RandomPrivateEthernetAddress(3)
		remoteEth := RandomPrivateEthernetAddress(4)
		test := NewNetworkInterfaceTestHarness(t, "reply to ARP request", localEth, NewAddress("5.5.5.5", 0))

		// ARP request for a different IP - should be ignored
		test.Execute(ReceiveFrame{
			Frame: MakeFrame(
				remoteEth,
				ETHERNET_BROADCAST,
				TYPE_ARP,
				MakeARP(ARP_OPCODE_REQUEST, remoteEth, "10.0.1.1", EthernetAddress{}, "7.7.7.7").Serialize(),
			),
			Expected: nil,
		})
		test.Execute(ExpectNoFrame{})

		// ARP request for our IP - should reply
		test.Execute(ReceiveFrame{
			Frame: MakeFrame(
				remoteEth,
				ETHERNET_BROADCAST,
				TYPE_ARP,
				MakeARP(ARP_OPCODE_REQUEST, remoteEth, "10.0.1.1", EthernetAddress{}, "5.5.5.5").Serialize(),
			),
			Expected: nil,
		})
		test.Execute(ExpectFrame{Expected: MakeFrame(
			localEth,
			remoteEth,
			TYPE_ARP,
			MakeARP(ARP_OPCODE_REPLY, localEth, "5.5.5.5", remoteEth, "10.0.1.1").Serialize(),
		)})
		test.Execute(ExpectNoFrame{})
	})

	// Test 3: learn from ARP request
	t.Run("learn from ARP request", func(t *testing.T) {
		localEth := RandomPrivateEthernetAddress(5)
		remoteEth := RandomPrivateEthernetAddress(6)
		test := NewNetworkInterfaceTestHarness(t, "learn from ARP request", localEth, NewAddress("5.5.5.5", 0))

		// Receive ARP request - should learn the mapping
		test.Execute(ReceiveFrame{
			Frame: MakeFrame(
				remoteEth,
				ETHERNET_BROADCAST,
				TYPE_ARP,
				MakeARP(ARP_OPCODE_REQUEST, remoteEth, "10.0.1.1", EthernetAddress{}, "5.5.5.5").Serialize(),
			),
			Expected: nil,
		})
		test.Execute(ExpectFrame{Expected: MakeFrame(
			localEth,
			remoteEth,
			TYPE_ARP,
			MakeARP(ARP_OPCODE_REPLY, localEth, "5.5.5.5", remoteEth, "10.0.1.1").Serialize(),
		)})
		test.Execute(ExpectNoFrame{})

		// Now send a datagram to the learned address - should not need ARP
		datagram := MakeDatagram("5.6.7.8", "13.12.11.10")
		test.Execute(SendDatagram{Dgram: datagram, NextHop: NewAddress("10.0.1.1", 0)})
		test.Execute(ExpectFrame{Expected: MakeFrame(localEth, remoteEth, TYPE_IPv4, datagram.Serialize())})
		test.Execute(ExpectNoFrame{})
	})

	// Test 4: pending mappings last five seconds
	t.Run("pending mappings last five seconds", func(t *testing.T) {
		localEth := RandomPrivateEthernetAddress(7)
		test := NewNetworkInterfaceTestHarness(t, "pending mappings last five seconds", localEth, NewAddress("1.2.3.4", 0))

		test.Execute(SendDatagram{Dgram: MakeDatagram("5.6.7.8", "13.12.11.10"), NextHop: NewAddress("10.0.0.1", 0)})
		test.Execute(ExpectFrame{Expected: MakeFrame(
			localEth,
			ETHERNET_BROADCAST,
			TYPE_ARP,
			MakeARP(ARP_OPCODE_REQUEST, localEth, "1.2.3.4", EthernetAddress{}, "10.0.0.1").Serialize(),
		)})
		test.Execute(ExpectNoFrame{})

		test.Execute(Tick{MS: 4990})
		// Another datagram to same destination - should not trigger new ARP (pending)
		test.Execute(SendDatagram{Dgram: MakeDatagram("17.17.17.17", "18.18.18.18"), NextHop: NewAddress("10.0.0.1", 0)})
		test.Execute(ExpectNoFrame{})

		test.Execute(Tick{MS: 20})
		// pending mapping should now expire
		test.Execute(SendDatagram{Dgram: MakeDatagram("42.41.40.39", "13.12.11.10"), NextHop: NewAddress("10.0.0.1", 0)})
		test.Execute(ExpectFrame{Expected: MakeFrame(
			localEth,
			ETHERNET_BROADCAST,
			TYPE_ARP,
			MakeARP(ARP_OPCODE_REQUEST, localEth, "1.2.3.4", EthernetAddress{}, "10.0.0.1").Serialize(),
		)})
		test.Execute(ExpectNoFrame{})
	})

	// Test 5: active mappings last 30 seconds
	t.Run("active mappings last 30 seconds", func(t *testing.T) {
		localEth := RandomPrivateEthernetAddress(8)
		test := NewNetworkInterfaceTestHarness(t, "active mappings last 30 seconds", localEth, NewAddress("4.3.2.1", 0))

		datagram := MakeDatagram("5.6.7.8", "13.12.11.10")
		datagram2 := MakeDatagram("5.6.7.8", "13.12.11.11")
		datagram3 := MakeDatagram("5.6.7.8", "13.12.11.12")
		datagram4 := MakeDatagram("5.6.7.8", "13.12.11.13")

		test.Execute(SendDatagram{Dgram: datagram, NextHop: NewAddress("192.168.0.1", 0)})
		test.Execute(ExpectFrame{Expected: MakeFrame(
			localEth,
			ETHERNET_BROADCAST,
			TYPE_ARP,
			MakeARP(ARP_OPCODE_REQUEST, localEth, "4.3.2.1", EthernetAddress{}, "192.168.0.1").Serialize(),
		)})

		targetEth := RandomPrivateEthernetAddress(9)
		test.Execute(ReceiveFrame{
			Frame: MakeFrame(
				targetEth,
				localEth,
				TYPE_ARP,
				MakeARP(ARP_OPCODE_REPLY, targetEth, "192.168.0.1", localEth, "4.3.2.1").Serialize(),
			),
			Expected: nil,
		})

		test.Execute(ExpectFrame{Expected: MakeFrame(localEth, targetEth, TYPE_IPv4, datagram.Serialize())})
		test.Execute(ExpectNoFrame{})

		// try after 10 seconds -- no ARP should be generated
		test.Execute(Tick{MS: 10000})
		test.Execute(SendDatagram{Dgram: datagram2, NextHop: NewAddress("192.168.0.1", 0)})
		test.Execute(ExpectFrame{Expected: MakeFrame(localEth, targetEth, TYPE_IPv4, datagram2.Serialize())})
		test.Execute(ExpectNoFrame{})

		// another 10 seconds -- no ARP should be generated
		test.Execute(Tick{MS: 10000})
		test.Execute(SendDatagram{Dgram: datagram3, NextHop: NewAddress("192.168.0.1", 0)})
		test.Execute(ExpectFrame{Expected: MakeFrame(localEth, targetEth, TYPE_IPv4, datagram3.Serialize())})
		test.Execute(ExpectNoFrame{})

		// after another 11 seconds, need to ARP again
		test.Execute(Tick{MS: 11000})
		test.Execute(SendDatagram{Dgram: datagram4, NextHop: NewAddress("192.168.0.1", 0)})
		test.Execute(ExpectFrame{Expected: MakeFrame(
			localEth,
			ETHERNET_BROADCAST,
			TYPE_ARP,
			MakeARP(ARP_OPCODE_REQUEST, localEth, "4.3.2.1", EthernetAddress{}, "192.168.0.1").Serialize(),
		)})
		test.Execute(ExpectNoFrame{})

		// ARP reply again
		newTargetEth := RandomPrivateEthernetAddress(10)
		test.Execute(ReceiveFrame{
			Frame: MakeFrame(
				newTargetEth,
				localEth,
				TYPE_ARP,
				MakeARP(ARP_OPCODE_REPLY, newTargetEth, "192.168.0.1", localEth, "4.3.2.1").Serialize(),
			),
			Expected: nil,
		})
		test.Execute(ExpectFrame{Expected: MakeFrame(localEth, newTargetEth, TYPE_IPv4, datagram4.Serialize())})
		test.Execute(ExpectNoFrame{})
	})

	// Test 6: different ARP mappings are independent
	t.Run("different ARP mappings are independent", func(t *testing.T) {
		localEth := RandomPrivateEthernetAddress(11)
		remoteEth1 := RandomPrivateEthernetAddress(12)
		remoteEth2 := RandomPrivateEthernetAddress(13)
		test := NewNetworkInterfaceTestHarness(t, "different ARP mappings are independent", localEth, NewAddress("10.0.0.1", 0))

		// first ARP mapping
		test.Execute(ReceiveFrame{
			Frame: MakeFrame(
				remoteEth1,
				ETHERNET_BROADCAST,
				TYPE_ARP,
				MakeARP(ARP_OPCODE_REQUEST, remoteEth1, "10.0.0.5", EthernetAddress{}, "10.0.0.1").Serialize(),
			),
			Expected: nil,
		})
		test.Execute(ExpectFrame{Expected: MakeFrame(
			localEth,
			remoteEth1,
			TYPE_ARP,
			MakeARP(ARP_OPCODE_REPLY, localEth, "10.0.0.1", remoteEth1, "10.0.0.5").Serialize(),
		)})
		test.Execute(ExpectNoFrame{})

		test.Execute(Tick{MS: 15000})

		// second ARP mapping
		test.Execute(ReceiveFrame{
			Frame: MakeFrame(
				remoteEth2,
				ETHERNET_BROADCAST,
				TYPE_ARP,
				MakeARP(ARP_OPCODE_REQUEST, remoteEth2, "10.0.0.19", EthernetAddress{}, "10.0.0.1").Serialize(),
			),
			Expected: nil,
		})
		test.Execute(ExpectFrame{Expected: MakeFrame(
			localEth,
			remoteEth2,
			TYPE_ARP,
			MakeARP(ARP_OPCODE_REPLY, localEth, "10.0.0.1", remoteEth2, "10.0.0.19").Serialize(),
		)})
		test.Execute(ExpectNoFrame{})

		test.Execute(Tick{MS: 10000})

		// outgoing datagram to first destination
		datagram := MakeDatagram("5.6.7.8", "13.12.11.10")
		test.Execute(SendDatagram{Dgram: datagram, NextHop: NewAddress("10.0.0.5", 0)})

		// outgoing datagram to second destination
		datagram2 := MakeDatagram("100.99.98.97", "4.10.4.10")
		test.Execute(SendDatagram{Dgram: datagram2, NextHop: NewAddress("10.0.0.19", 0)})

		test.Execute(ExpectFrame{Expected: MakeFrame(localEth, remoteEth1, TYPE_IPv4, datagram.Serialize())})
		test.Execute(ExpectFrame{Expected: MakeFrame(localEth, remoteEth2, TYPE_IPv4, datagram2.Serialize())})
		test.Execute(ExpectNoFrame{})

		test.Execute(Tick{MS: 5010})

		// outgoing datagram to second destination (mapping still alive)
		datagram3 := MakeDatagram("150.140.130.120", "144.144.144.144")
		test.Execute(SendDatagram{Dgram: datagram3, NextHop: NewAddress("10.0.0.19", 0)})
		test.Execute(ExpectFrame{Expected: MakeFrame(localEth, remoteEth2, TYPE_IPv4, datagram3.Serialize())})
		test.Execute(ExpectNoFrame{})

		// outgoing datagram to first destination (mapping has expired)
		datagram4 := MakeDatagram("244.244.244.244", "3.3.3.3")
		test.Execute(SendDatagram{Dgram: datagram4, NextHop: NewAddress("10.0.0.5", 0)})
		test.Execute(ExpectFrame{Expected: MakeFrame(
			localEth,
			ETHERNET_BROADCAST,
			TYPE_ARP,
			MakeARP(ARP_OPCODE_REQUEST, localEth, "10.0.0.1", EthernetAddress{}, "10.0.0.5").Serialize(),
		)})
		test.Execute(ExpectNoFrame{})
	})
}
