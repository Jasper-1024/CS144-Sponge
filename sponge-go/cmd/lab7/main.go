package main

// Go version of Lab 7 app - Full TCP/IP Stack Integration
//
// This program "puts everything together":
//   - builds a TCP stack (TCPSpongeSocket) over Ethernet/IPv4
//   - connects that stack to a software Router
//   - connects the Router to a UDP "bounce" server on the Internet
//
// Usage:
//   lab7 client HOST PORT [debug]
//   lab7 server HOST PORT [debug]
//
// Example:
//   dd if=/dev/urandom bs=1M count=1 of=/tmp/big.txt
//   ./lab7 server cs144.keithw.org 4090 < /tmp/big.txt
//   ./lab7 client cs144.keithw.org 4091 > /tmp/big-received.txt < /dev/null
//
// The bounce server just relays Ethernet frames between the two Lab 7
// processes (one running in client mode, one in server mode).

import (
	"flag"
	"fmt"
	"net"
	"os"
	"strconv"

	"sponge-go/netif"
	"sponge-go/socket"
	"sponge-go/tcp"
)

// lab7Config holds the fixed addressing scheme used by the original C++ app.
type lab7Config struct {
	isClient bool
	debug    bool

	// Router interface indices
	hostIfaceID     int
	internetIfaceID int
}

func printUsage(prog string) {
	fmt.Fprintf(os.Stderr, "Usage: %s client HOST PORT [debug]\n", prog)
	fmt.Fprintf(os.Stderr, "   or: %s server HOST PORT [debug]\n", prog)
}

func parsePort(s string) (uint16, error) {
	v, err := strconv.ParseUint(s, 10, 16)
	if err != nil {
		return 0, err
	}
	if v == 0 {
		return 0, fmt.Errorf("port must be non-zero")
	}
	return uint16(v), nil
}

// setupRouter builds the Router and its interfaces.
//
// For client mode:
//   - host side:      192.168.0.1/16
//   - internet side:  10.0.0.192/8
//   - route 172.16.0.0/12 via next hop 10.0.0.172
//
// For server mode:
//   - host side:      172.16.0.1/12
//   - internet side:  10.0.0.172/8
//   - route 192.168.0.0/16 via next hop 10.0.0.192
//
// TODO: Your code here
// 1. Create a new Router
// 2. Create random Ethernet addresses for router interfaces
// 3. Add host-side and internet-side interfaces to the router
// 4. Add routing table entries for directly attached networks
// 5. Add routing table entry for remote network via next hop
func setupRouter(isClient bool) (*netif.Router, *lab7Config) {
	panic("not implemented")
}

// setupHostTCP builds the host-side TCPSpongeSocket over Ethernet/IPv4.
//
// For client mode:
//   - local IP: 192.168.0.50
//   - next hop (router): 192.168.0.1
//   - destination: 172.16.0.100:1234
//
// For server mode:
//   - local IP: 172.16.0.100
//   - next hop (router): 172.16.0.1
//   - bind to port 1234
//
// TODO: Your code here
// 1. Set up local IP and next hop based on client/server mode
// 2. Create a random host Ethernet address
// 3. Build the Ethernet adapter
// 4. Create TCPSpongeSocket with the adapter
// 5. Configure TCP and adapter settings
func setupHostTCP(isClient bool) (*socket.TCPSpongeSocket, *socket.TCPOverIPv4OverEthernetAdapter, *tcp.TCPConfig, socket.FdAdapterConfig, error) {
	panic("not implemented")
}

// runNetworkLoop connects:
//   host TCP stack <-> Router <-> UDP "Internet" bounce server.
//
// This is the main event loop that:
// 1. Drains frames from host Ethernet adapter and feeds them to router
// 2. Delivers frames from router back to host adapter
// 3. Sends frames from router's internet interface via UDP
// 4. Receives frames from UDP and feeds them to router's internet interface
// 5. Periodically ticks interfaces for ARP aging
//
// TODO: Your code here
func runNetworkLoop(router *netif.Router, cfg *lab7Config, ethAdapter *socket.TCPOverIPv4OverEthernetAdapter, udpConn *net.UDPConn, debug bool, done <-chan struct{}) {
	panic("not implemented")
}

func main() {
	flag.Usage = func() {
		printUsage(os.Args[0])
	}
	flag.Parse()

	args := flag.Args()
	if len(args) != 3 && len(args) != 4 {
		printUsage(os.Args[0])
		os.Exit(1)
	}

	role := args[0]
	bounceHost := args[1]
	bouncePortStr := args[2]
	debug := len(args) == 4

	isClient := false
	switch role {
	case "client":
		isClient = true
	case "server":
		isClient = false
	default:
		printUsage(os.Args[0])
		os.Exit(1)
	}

	if _, err := parsePort(bouncePortStr); err != nil {
		fmt.Fprintf(os.Stderr, "Invalid bounce port: %v\n", err)
		os.Exit(1)
	}

	// Resolve and connect to the UDP "bounce" server.
	remoteAddr, err := net.ResolveUDPAddr("udp", net.JoinHostPort(bounceHost, bouncePortStr))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to resolve %s:%s: %v\n", bounceHost, bouncePortStr, err)
		os.Exit(1)
	}

	udpConn, err := net.DialUDP("udp", nil, remoteAddr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to dial UDP %s: %v\n", remoteAddr.String(), err)
		os.Exit(1)
	}
	defer udpConn.Close()

	// Let the bouncer know we are here (send three empty datagrams).
	for i := 0; i < 3; i++ {
		if _, err := udpConn.Write([]byte{}); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to send registration datagram: %v\n", err)
			os.Exit(1)
		}
	}

	// TODO: Your code here
	// 1. Set up router and host TCP stack using setupRouter and setupHostTCP
	// 2. Start network loop in a goroutine
	// 3. Connect (client) or ListenAndAccept (server) using the TCP socket
	// 4. Perform bidirectional stream copy between stdin/stdout and TCP socket
	// 5. Wait for connection to close and clean up

	_ = isClient
	_ = debug
	_ = udpConn
	panic("not implemented")
}
