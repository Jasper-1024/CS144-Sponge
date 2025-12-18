// Lab7 demonstrates the full TCP/IP stack with router integration
// This is a translation of apps/lab7.cc
package main

import (
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"sponge-go/netif"
	"sponge-go/socket"
	"sponge-go/tcp"
)

const tickIntervalMS = 10

// NetworkInterfaceAdapter wraps NetworkInterface for TCP socket use
type NetworkInterfaceAdapter struct {
	socket.TCPOverIPv4AdapterBase
	iface   *netif.NetworkInterface
	nextHop netif.Address

	// Channels for frame I/O (frames go through router)
	FrameIn  chan *netif.EthernetFrame
	FrameOut chan *netif.EthernetFrame
}

// NewNetworkInterfaceAdapter creates a new adapter
func NewNetworkInterfaceAdapter(ipAddr netif.Address, nextHop netif.Address) *NetworkInterfaceAdapter {
	return &NetworkInterfaceAdapter{
		iface:    netif.NewNetworkInterface(randomHostEthernetAddress(), ipAddr),
		nextHop:  nextHop,
		FrameIn:  make(chan *netif.EthernetFrame, 100),
		FrameOut: make(chan *netif.EthernetFrame, 100),
	}
}

// Interface returns the underlying NetworkInterface
func (a *NetworkInterfaceAdapter) Interface() *netif.NetworkInterface {
	return a.iface
}

// Read attempts to read and parse a TCP segment
func (a *NetworkInterfaceAdapter) Read() *tcp.TCPSegment {
	select {
	case frame := <-a.FrameIn:
		// Give the frame to the NetworkInterface
		dgram := a.iface.RecvFrame(frame)

		// Send any pending frames
		a.sendPending()

		// Try to interpret IPv4 datagram as TCP
		if dgram != nil {
			return a.UnwrapTCPInIP(dgram)
		}
	default:
	}
	return nil
}

// Write sends a TCP segment
func (a *NetworkInterfaceAdapter) Write(seg *tcp.TCPSegment) {
	dgram := a.WrapTCPInIP(seg)
	a.iface.SendDatagram(dgram, a.nextHop)
	a.sendPending()
}

// Tick is called periodically when time elapses
func (a *NetworkInterfaceAdapter) Tick(msSinceLastTick uint64) {
	a.iface.Tick(msSinceLastTick)
	a.sendPending()
}

func (a *NetworkInterfaceAdapter) sendPending() {
	for {
		frame := a.iface.PopFrame()
		if frame == nil {
			break
		}
		select {
		case a.FrameOut <- frame:
		default:
		}
	}
}

// TCPSocketLab7 wraps TCPSpongeSocket for Lab7
type TCPSocketLab7 struct {
	*socket.TCPSpongeSocket
	adapter      *NetworkInterfaceAdapter
	localAddress netif.Address
}

// NewTCPSocketLab7 creates a new Lab7 socket
func NewTCPSocketLab7(ipAddr netif.Address, nextHop netif.Address) *TCPSocketLab7 {
	adapter := NewNetworkInterfaceAdapter(ipAddr, nextHop)
	return &TCPSocketLab7{
		TCPSpongeSocket: socket.NewTCPSpongeSocket(adapter),
		adapter:         adapter,
		localAddress:    ipAddr,
	}
}

// Connect connects to the specified address
func (s *TCPSocketLab7) Connect(address netif.Address) error {
	// Assign random source port
	s.localAddress = netif.NewAddress(s.localAddress.IP(), uint16(time.Now().UnixNano()&0xFFFF))
	fmt.Fprintf(os.Stderr, "DEBUG: Connecting from %s...\n", s.localAddress.String())

	config := socket.FdAdapterConfig{
		Source:      s.localAddress,
		Destination: address,
	}
	return s.TCPSpongeSocket.Connect(socket.DefaultTCPConfig(), config)
}

// Bind binds to the specified address
func (s *TCPSocketLab7) Bind(address netif.Address) error {
	if address.IP() != s.localAddress.IP() {
		return fmt.Errorf("cannot bind to %s", address.String())
	}
	s.localAddress = netif.NewAddress(s.localAddress.IP(), address.Port())
	return nil
}

// ListenAndAccept listens and accepts a connection
func (s *TCPSocketLab7) ListenAndAccept() error {
	config := socket.FdAdapterConfig{
		Source:    s.localAddress,
		Listening: true,
	}
	return s.TCPSpongeSocket.ListenAndAccept(socket.DefaultTCPConfig(), config)
}

// Adapter returns the underlying adapter
func (s *TCPSocketLab7) Adapter() *NetworkInterfaceAdapter {
	return s.adapter
}

// randomHostEthernetAddress generates a random host Ethernet address
func randomHostEthernetAddress() netif.EthernetAddress {
	return netif.RandomPrivateEthernetAddress(int(time.Now().UnixNano()))
}

// randomRouterEthernetAddress generates a random router Ethernet address
func randomRouterEthernetAddress() netif.EthernetAddress {
	addr := netif.RandomPrivateEthernetAddress(int(time.Now().UnixNano()))
	addr[0] = 0x02
	addr[1] = 0
	addr[2] = 0
	return addr
}

func main() {
	isClient := flag.Bool("c", false, "Run as client")
	isServer := flag.Bool("s", false, "Run as server")
	bounceHost := flag.String("host", "localhost", "Bounce server host")
	bouncePort := flag.String("port", "3000", "Bounce server port")
	debug := flag.Bool("d", false, "Enable debug output")
	flag.Parse()

	if !*isClient && !*isServer {
		fmt.Fprintln(os.Stderr, "Usage: lab7 -c|-s [-host HOST] [-port PORT] [-d]")
		os.Exit(1)
	}

	if err := programBody(*isClient, *bounceHost, *bouncePort, *debug); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func programBody(isClient bool, bounceHost, bouncePort string, debug bool) error {
	// Connect to bounce server
	bounceAddr := net.JoinHostPort(bounceHost, bouncePort)
	internetSocket, err := net.Dial("udp", bounceAddr)
	if err != nil {
		return fmt.Errorf("failed to connect to bounce server: %v", err)
	}
	defer internetSocket.Close()

	// Let bouncer know where we are
	for i := 0; i < 3; i++ {
		internetSocket.Write([]byte{})
	}

	// Set up the router
	router := netif.NewRouter()

	var hostSide, internetSide int

	if isClient {
		hostSide = router.AddInterface(netif.NewAsyncNetworkInterface(
			randomRouterEthernetAddress(), netif.NewAddress("192.168.0.1", 0)))
		internetSide = router.AddInterface(netif.NewAsyncNetworkInterface(
			randomRouterEthernetAddress(), netif.NewAddress("10.0.0.192", 0)))
		router.AddRoute(netif.NewAddress("192.168.0.0", 0).IPv4Numeric(), 16, nil, hostSide)
		router.AddRoute(netif.NewAddress("10.0.0.0", 0).IPv4Numeric(), 8, nil, internetSide)
		nextHop := netif.NewAddress("10.0.0.172", 0)
		router.AddRoute(netif.NewAddress("172.16.0.0", 0).IPv4Numeric(), 12, &nextHop, internetSide)
	} else {
		hostSide = router.AddInterface(netif.NewAsyncNetworkInterface(
			randomRouterEthernetAddress(), netif.NewAddress("172.16.0.1", 0)))
		internetSide = router.AddInterface(netif.NewAsyncNetworkInterface(
			randomRouterEthernetAddress(), netif.NewAddress("10.0.0.172", 0)))
		router.AddRoute(netif.NewAddress("172.16.0.0", 0).IPv4Numeric(), 12, nil, hostSide)
		router.AddRoute(netif.NewAddress("10.0.0.0", 0).IPv4Numeric(), 8, nil, internetSide)
		nextHop := netif.NewAddress("10.0.0.192", 0)
		router.AddRoute(netif.NewAddress("192.168.0.0", 0).IPv4Numeric(), 16, &nextHop, internetSide)
	}

	// Set up the TCP socket
	var sock *TCPSocketLab7
	if isClient {
		sock = NewTCPSocketLab7(netif.NewAddress("192.168.0.50", 0), netif.NewAddress("192.168.0.1", 0))
	} else {
		sock = NewTCPSocketLab7(netif.NewAddress("172.16.0.100", 0), netif.NewAddress("172.16.0.1", 0))
	}

	var exitFlag atomic.Bool
	var wg sync.WaitGroup

	// Network thread
	wg.Add(1)
	go func() {
		defer wg.Done()
		networkLoop(router, sock, internetSocket.(*net.UDPConn), hostSide, internetSide, &exitFlag, debug)
	}()

	// Main thread: connect/listen and bidirectional copy
	if isClient {
		// Connect to server
		if err := sock.Connect(netif.NewAddress("172.16.0.100", 1234)); err != nil {
			exitFlag.Store(true)
			return fmt.Errorf("connect failed: %v", err)
		}
		fmt.Fprintln(os.Stderr, "DEBUG: Connected!")
	} else {
		// Listen and accept
		if err := sock.Bind(netif.NewAddress("172.16.0.100", 1234)); err != nil {
			exitFlag.Store(true)
			return fmt.Errorf("bind failed: %v", err)
		}
		if err := sock.ListenAndAccept(); err != nil {
			exitFlag.Store(true)
			return fmt.Errorf("accept failed: %v", err)
		}
		fmt.Fprintln(os.Stderr, "DEBUG: Accepted connection!")
	}

	// Bidirectional copy between stdin/stdout and socket
	var copyWg sync.WaitGroup

	// stdin -> socket
	copyWg.Add(1)
	go func() {
		defer copyWg.Done()
		io.Copy(sock, os.Stdin)
		sock.Close()
	}()

	// socket -> stdout
	copyWg.Add(1)
	go func() {
		defer copyWg.Done()
		io.Copy(os.Stdout, sock)
	}()

	copyWg.Wait()
	sock.WaitUntilClosed()
	exitFlag.Store(true)
	wg.Wait()

	return nil
}

func networkLoop(router *netif.Router, sock *TCPSocketLab7, internetSocket *net.UDPConn,
	hostSide, internetSide int, exitFlag *atomic.Bool, debug bool) {

	ticker := time.NewTicker(tickIntervalMS * time.Millisecond)
	defer ticker.Stop()

	// Set read deadline for non-blocking reads
	internetSocket.SetReadDeadline(time.Now().Add(1 * time.Millisecond))

	for !exitFlag.Load() {
		// Frames from host to router
		select {
		case frame := <-sock.Adapter().FrameOut:
			if debug {
				fmt.Fprintf(os.Stderr, "DEBUG: Host -> Router: %s\n", frame.String())
			}
			router.Interface(hostSide).RecvFrame(frame)
		default:
		}

		// Route packets
		router.Route()

		// Frames from router to host
		for {
			frame := router.Interface(hostSide).PopFrame()
			if frame == nil {
				break
			}
			if debug {
				fmt.Fprintf(os.Stderr, "DEBUG: Router -> Host: %s\n", frame.String())
			}
			select {
			case sock.Adapter().FrameIn <- frame:
			default:
			}
		}

		// Frames from router to internet
		for {
			frame := router.Interface(internetSide).PopFrame()
			if frame == nil {
				break
			}
			if debug {
				fmt.Fprintf(os.Stderr, "DEBUG: Router -> Internet: %s\n", frame.String())
			}
			internetSocket.Write(frame.Serialize())
		}

		// Frames from internet to router
		buf := make([]byte, 65536)
		internetSocket.SetReadDeadline(time.Now().Add(1 * time.Millisecond))
		n, err := internetSocket.Read(buf)
		if err == nil && n > 0 {
			frame := netif.NewEthernetFrame()
			if frame.Parse(buf[:n]) == nil {
				if debug {
					fmt.Fprintf(os.Stderr, "DEBUG: Internet -> Router: %s\n", frame.String())
				}
				router.Interface(internetSide).RecvFrame(frame)
			}
		}

		// Tick
		select {
		case <-ticker.C:
			sock.Adapter().Tick(tickIntervalMS)
			for i := 0; i < router.NumInterfaces(); i++ {
				router.Interface(i).Tick(tickIntervalMS)
			}
		default:
		}
	}
}
