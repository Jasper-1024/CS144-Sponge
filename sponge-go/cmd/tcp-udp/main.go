package main

// Go version of apps/tcp_udp.cc
//
// Builds a TCP stack on top of UDP, using LossyTCPOverUDPSocketAdapter
// equivalents, then copies data between stdin/stdout and the TCP connection.

import (
	"flag"
	"fmt"
	"io"
	"math"
	"net"
	"os"
	"strconv"
	"sync"

	"sponge-go/netif"
	"sponge-go/socket"
	"sponge-go/tcp"
)

func usage(msg string) {
	fmt.Fprintf(os.Stderr, "Usage: tcp-udp [options] <host> <port>\n\n")
	fmt.Fprintf(os.Stderr, "   Option                                                          Default\n")
	fmt.Fprintf(os.Stderr, "   --                                                              --\n\n")
	fmt.Fprintf(os.Stderr, "   -l              Server (listen) mode.                           (client mode)\n")
	fmt.Fprintf(os.Stderr, "                   In server mode, <host>:<port> is the address to bind.\n\n")
	fmt.Fprintf(os.Stderr, "   -w <winsz>      Use a window of <winsz> bytes                   %d\n", tcp.NewTCPConfig().RecvCapacity)
	fmt.Fprintf(os.Stderr, "   -t <tmout>      Set rt_timeout to tmout                         %d\n", tcp.NewTCPConfig().TimeoutDefault)
	fmt.Fprintf(os.Stderr, "   -Lu <loss>      Set uplink loss to <rate> (float in 0..1)       (no loss)\n")
	fmt.Fprintf(os.Stderr, "   -Ld <loss>      Set downlink loss to <rate> (float in 0..1)     (no loss)\n\n")
	fmt.Fprintf(os.Stderr, "   -h              Show this message and quit.\n\n")
	if msg != "" {
		fmt.Fprintln(os.Stderr, msg)
	}
}

func parseUint16(s string) (uint16, error) {
	v, err := strconv.ParseUint(s, 10, 16)
	if err != nil {
		return 0, err
	}
	return uint16(v), nil
}

func floatLossToUint16(f float64) uint16 {
	if f <= 0 {
		return 0
	}
	if f >= 1 {
		return math.MaxUint16
	}
	return uint16(f * float64(math.MaxUint16))
}

func main() {
	var (
		flagListen   = flag.Bool("l", false, "Server (listen) mode")
		flagWin      = flag.Int("w", tcp.NewTCPConfig().RecvCapacity, "Receive window size")
		flagTimeout  = flag.Int("t", int(tcp.NewTCPConfig().TimeoutDefault), "Retransmission timeout (ms)")
		flagLossUp   = flag.Float64("Lu", 0.0, "Uplink loss rate (0..1)")
		flagLossDown = flag.Float64("Ld", 0.0, "Downlink loss rate (0..1)")
		flagHelp     = flag.Bool("h", false, "Show help")
	)

	flag.Parse()

	if *flagHelp {
		usage("")
		return
	}

	args := flag.Args()
	if len(args) < 2 {
		usage("ERROR: required arguments are missing.")
		os.Exit(1)
	}

	host := args[len(args)-2]
	portStr := args[len(args)-1]

	port, err := parseUint16(portStr)
	if err != nil || port == 0 {
		usage("ERROR: invalid port.")
		os.Exit(1)
	}

	// TCP configuration
	cfg := tcp.NewTCPConfig()
	if *flagWin > 0 {
		cfg.RecvCapacity = *flagWin
	}
	if *flagTimeout > 0 {
		cfg.RTTimeout = uint16(*flagTimeout)
	}

	// FdAdapterConfig
	var fdCfg socket.FdAdapterConfig
	if *flagListen {
		// Server: bind to 0.0.0.0:port, destination will be learned on SYN.
		fdCfg.Source = netif.NewAddress("0.0.0.0", port)
	} else {
		fdCfg.Destination = netif.NewAddress(host, port)
	}
	fdCfg.LossRateUp = floatLossToUint16(*flagLossUp)
	fdCfg.LossRateDown = floatLossToUint16(*flagLossDown)

	// Create UDP socket
	var udpConn *net.UDPConn
	if *flagListen {
		addr := &net.UDPAddr{IP: net.IPv4zero, Port: int(port)}
		udpConn, err = net.ListenUDP("udp", addr)
	} else {
		// Client: use ephemeral local port and sendto() with explicit destination.
		addr := &net.UDPAddr{IP: net.IPv4zero, Port: 0}
		udpConn, err = net.ListenUDP("udp", addr)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating UDP socket: %v\n", err)
		os.Exit(1)
	}
	defer udpConn.Close()

	// Build adapter chain: UDP adapter + optional lossy wrapper
	baseAdapter := socket.NewTCPOverUDPSocketAdapter(udpConn)
	var adapter socket.TCPOverIPv4Adapter = baseAdapter
	if fdCfg.LossRateUp != 0 || fdCfg.LossRateDown != 0 {
		adapter = socket.NewLossyTCPOverIPv4Adapter(adapter)
	}

	sock := socket.NewTCPSpongeSocket(adapter)

	// Connect or listen
	if *flagListen {
		if err := sock.ListenAndAccept(*cfg, fdCfg); err != nil {
			fmt.Fprintf(os.Stderr, "listen_and_accept failed: %v\n", err)
			os.Exit(1)
		}
	} else {
		if err := sock.Connect(*cfg, fdCfg); err != nil {
			fmt.Fprintf(os.Stderr, "connect failed: %v\n", err)
			os.Exit(1)
		}
	}

	// Bidirectional copy stdin<->socket<->stdout
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		_, _ = io.Copy(sock, os.Stdin)
		_ = sock.Close()
	}()

	go func() {
		defer wg.Done()
		_, _ = io.Copy(os.Stdout, sock)
	}()

	wg.Wait()
	sock.WaitUntilClosed()
}
