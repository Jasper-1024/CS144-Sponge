package main

// Go version of LRL52's extended Lab 7 app (apps/lab7.cc).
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
// Example (from LRL52's blog):
//   dd if=/dev/urandom bs=1M count=1 of=/tmp/big.txt
//   ./lab7 server cs144.keithw.org 4090 < /tmp/big.txt
//   ./lab7 client cs144.keithw.org 4091 > /tmp/big-received.txt < /dev/null
//
// The bounce server just relays Ethernet frames between the two Lab 7
// processes (one running in client mode, one in server mode).

import (
	"flag"
	"fmt"
	"io"
	"math/rand"
	"net"
	"os"
	"strconv"
	"sync"
	"time"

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

// setupRouter builds the Router and its interfaces, mirroring lab7.cc.
func setupRouter(isClient bool) (*netif.Router, *lab7Config) {
	router := netif.NewRouter()

	cfg := &lab7Config{isClient: isClient}

	// Helper to create a random router-style MAC address.
	randomRouterEthernet := func(seed int64) netif.EthernetAddress {
		// Reuse test helper but seed it for enough variability.
		return netif.RandomPrivateEthernetAddress(int(seed))
	}

	if isClient {
		// Client side topology:
		//   host side:      192.168.0.1/16
		//   internet side:  10.0.0.192/8
		hostEth := randomRouterEthernet(time.Now().UnixNano() ^ 0x100)
		intEth := randomRouterEthernet(time.Now().UnixNano() ^ 0x200)

		cfg.hostIfaceID = router.AddInterface(netif.NewAsyncNetworkInterface(
			hostEth, netif.NewAddress("192.168.0.1", 0)))
		cfg.internetIfaceID = router.AddInterface(netif.NewAsyncNetworkInterface(
			intEth, netif.NewAddress("10.0.0.192", 0)))

		// 192.168.0.0/16 is directly attached on host side
		router.AddRoute(netif.NewAddress("192.168.0.0", 0).IPv4Numeric(),
			16, nil, cfg.hostIfaceID)
		// 10.0.0.0/8 is directly attached on internet side
		router.AddRoute(netif.NewAddress("10.0.0.0", 0).IPv4Numeric(),
			8, nil, cfg.internetIfaceID)
		// 172.16.0.0/12 is reachable via next hop 10.0.0.172
		nextHop := netif.NewAddress("10.0.0.172", 0)
		router.AddRoute(netif.NewAddress("172.16.0.0", 0).IPv4Numeric(),
			12, &nextHop, cfg.internetIfaceID)
	} else {
		// Server side topology:
		//   host side:      172.16.0.1/12
		//   internet side:  10.0.0.172/8
		hostEth := randomRouterEthernet(time.Now().UnixNano() ^ 0x300)
		intEth := randomRouterEthernet(time.Now().UnixNano() ^ 0x400)

		cfg.hostIfaceID = router.AddInterface(netif.NewAsyncNetworkInterface(
			hostEth, netif.NewAddress("172.16.0.1", 0)))
		cfg.internetIfaceID = router.AddInterface(netif.NewAsyncNetworkInterface(
			intEth, netif.NewAddress("10.0.0.172", 0)))

		// 172.16.0.0/12 is directly attached on host side
		router.AddRoute(netif.NewAddress("172.16.0.0", 0).IPv4Numeric(),
			12, nil, cfg.hostIfaceID)
		// 10.0.0.0/8 is directly attached on internet side
		router.AddRoute(netif.NewAddress("10.0.0.0", 0).IPv4Numeric(),
			8, nil, cfg.internetIfaceID)
		// 192.168.0.0/16 is reachable via next hop 10.0.0.192
		nextHop := netif.NewAddress("10.0.0.192", 0)
		router.AddRoute(netif.NewAddress("192.168.0.0", 0).IPv4Numeric(),
			16, &nextHop, cfg.internetIfaceID)
	}

	return router, cfg
}

// setupHostTCP builds the host-side TCPSpongeSocket over Ethernet/IPv4.
func setupHostTCP(isClient bool) (*socket.TCPSpongeSocket, *socket.TCPOverIPv4OverEthernetAdapter, *tcp.TCPConfig, socket.FdAdapterConfig, error) {
	// Host IP and next hop (router's host-side IP)
	var localIP, nextHop netif.Address
	if isClient {
		localIP = netif.NewAddress("192.168.0.50", 0)
		nextHop = netif.NewAddress("192.168.0.1", 0)
	} else {
		localIP = netif.NewAddress("172.16.0.100", 0)
		nextHop = netif.NewAddress("172.16.0.1", 0)
	}

	// Random host Ethernet address
	rand.Seed(time.Now().UnixNano())
	hostEth := netif.RandomPrivateEthernetAddress(rand.Int())

	// Build Ethernet adapter (no real device; frames are exchanged in-process)
	ethAdapter := socket.NewTCPOverIPv4OverEthernetAdapter(hostEth, localIP, nextHop)
	sock := socket.NewTCPSpongeSocket(ethAdapter)

	// TCP configuration
	cfg := tcp.NewTCPConfig()

	// Adapter configuration (addresses and ports)
	var fdCfg socket.FdAdapterConfig
	if isClient {
		// Client: random source port, destination 172.16.0.100:1234
		srcPort := uint16(1024 + rand.Intn(65535-1024))
		fdCfg.Source = netif.NewAddress(localIP.IP(), srcPort)
		fdCfg.Destination = netif.NewAddress("172.16.0.100", 1234)
	} else {
		// Server: bind to 172.16.0.100:1234, destination will be learned
		fdCfg.Source = netif.NewAddress("172.16.0.100", 1234)
	}

	return sock, ethAdapter, cfg, fdCfg, nil
}

// runNetworkLoop connects:
//   host TCP stack <-> Router <-> UDP "Internet" bounce server.
func runNetworkLoop(router *netif.Router, cfg *lab7Config, ethAdapter *socket.TCPOverIPv4OverEthernetAdapter, udpConn *net.UDPConn, debug bool, done <-chan struct{}) {
	hostIface := router.Interface(cfg.hostIfaceID)
	internetIface := router.Interface(cfg.internetIfaceID)

	// Buffer for UDP frames
	buf := make([]byte, 65535)
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-done:
			return
		default:
		}

		// Host -> Router: drain frames from Ethernet adapter
		for {
			select {
			case frame := <-ethAdapter.FramesOut:
				if frame == nil {
					continue
				}
				if debug {
					fmt.Fprintf(os.Stderr, "Host->router: %s\n", frame.String())
				}
				hostIface.RecvFrame(frame)
				// New datagrams may have been produced; route them.
				router.Route()
			default:
				goto hostToRouterDone
			}
		}
	hostToRouterDone:

		// Router -> Host: deliver frames from host-side interface back to Ethernet adapter
		for len(hostIface.FramesOut()) > 0 {
			frame := hostIface.PopFrame()
			if frame == nil {
				break
			}
			if debug {
				fmt.Fprintf(os.Stderr, "Router->host: %s\n", frame.String())
			}
			select {
			case ethAdapter.FramesIn <- frame:
			default:
				// Channel full; drop frame.
			}
		}

		// Router -> Internet: frames from router's internet-side interface go out via UDP
		for len(internetIface.FramesOut()) > 0 {
			frame := internetIface.PopFrame()
			if frame == nil {
				break
			}
			if debug {
				fmt.Fprintf(os.Stderr, "Router->Internet: %s\n", frame.String())
			}
			_, err := udpConn.Write(frame.Serialize())
			if err != nil {
				fmt.Fprintf(os.Stderr, "lab7: UDP write error: %v\n", err)
				// Keep going; transient errors are possible.
			}
		}

		// Internet -> Router: non-blocking-ish read from UDP
		for {
			_ = udpConn.SetReadDeadline(time.Now())
			n, err := udpConn.Read(buf)
			if err != nil {
				if ne, ok := err.(net.Error); ok && ne.Timeout() {
					// No more packets for now.
					break
				}
				fmt.Fprintf(os.Stderr, "lab7: UDP read error: %v\n", err)
				return
			}
			if n == 0 {
				break
			}
			frame := netif.NewEthernetFrame()
			if err := frame.Parse(buf[:n]); err != nil {
				continue
			}
			if debug {
				fmt.Fprintf(os.Stderr, "Internet->router: %s\n", frame.String())
			}
			internetIface.RecvFrame(frame)
			router.Route()
		}

		// Let router interfaces age ARP entries, etc.
		hostIface.Tick(50)
		internetIface.Tick(50)

		select {
		case <-done:
			return
		case <-ticker.C:
		}
	}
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

	// Let the bouncer know we are here (same as C++: send three empty datagrams).
	for i := 0; i < 3; i++ {
		if _, err := udpConn.Write([]byte{}); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to send registration datagram: %v\n", err)
			os.Exit(1)
		}
	}

	// Set up router and host TCP stack.
	router, cfg := setupRouter(isClient)
	cfg.debug = debug

	sock, ethAdapter, tcpCfg, fdCfg, err := setupHostTCP(isClient)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to set up host TCP: %v\n", err)
		os.Exit(1)
	}

	// Start network loop.
	done := make(chan struct{})
	var wgNet sync.WaitGroup
	wgNet.Add(1)
	go func() {
		defer wgNet.Done()
		runNetworkLoop(router, cfg, ethAdapter, udpConn, debug, done)
	}()

	// Connect or listen using our TCP stack.
	if isClient {
		if err := sock.Connect(*tcpCfg, fdCfg); err != nil {
			fmt.Fprintf(os.Stderr, "connect failed: %v\n", err)
			close(done)
			wgNet.Wait()
			os.Exit(1)
		}
	} else {
		if err := sock.ListenAndAccept(*tcpCfg, fdCfg); err != nil {
			fmt.Fprintf(os.Stderr, "listen_and_accept failed: %v\n", err)
			close(done)
			wgNet.Wait()
			os.Exit(1)
		}
	}

	// Bidirectional stream copy between stdin/stdout and our TCP stack.
	var wgIO sync.WaitGroup
	wgIO.Add(2)

	go func() {
		defer wgIO.Done()
		_, _ = io.Copy(sock, os.Stdin)
		_ = sock.Close()
	}()

	go func() {
		defer wgIO.Done()
		_, _ = io.Copy(os.Stdout, sock)
	}()

	wgIO.Wait()
	sock.WaitUntilClosed()

	// Stop network loop and wait for clean exit.
	close(done)
	wgNet.Wait()
}

