package main

// Go version of apps/tcp_ip_ethernet.cc
//
// Builds a TCP stack on top of a Linux TAP device, with an IPv4 and Ethernet
// layer in between, then copies data between stdin/stdout and the TCP
// connection.

import (
	"flag"
	"fmt"
	"io"
	"math/rand"
	"os"
	"strconv"
	"sync"
	"time"

	"sponge-go/netif"
	"sponge-go/socket"
	"sponge-go/tcp"
	"sponge-go/tuntap"
)

const (
	tapDefault          = "tap10"
	localTapIPDefault   = "169.254.10.9"
	gatewayTapIPDefault = "169.254.10.1"
)

func usage(msg string) {
	fmt.Fprintf(os.Stderr, "Usage: tcp-ip-ethernet [options] <host> <port>\n\n")
	fmt.Fprintf(os.Stderr, "   Option                                                          Default\n")
	fmt.Fprintf(os.Stderr, "   --                                                              --\n\n")
	fmt.Fprintf(os.Stderr, "   -a <addr>       Set IP source address (client mode only)        %s\n", localTapIPDefault)
	fmt.Fprintf(os.Stderr, "   -s <port>       Set TCP source port (client mode only)          (random)\n\n")
	fmt.Fprintf(os.Stderr, "   -n <addr>       Set IP next-hop address                         %s\n", gatewayTapIPDefault)
	fmt.Fprintf(os.Stderr, "   -w <winsz>      Use a window of <winsz> bytes                   %d\n", tcp.NewTCPConfig().RecvCapacity)
	fmt.Fprintf(os.Stderr, "   -t <tmout>      Set rt_timeout to tmout                         %d\n", tcp.NewTCPConfig().TimeoutDefault)
	fmt.Fprintf(os.Stderr, "   -d <tapdev>     Connect to tap <tapdev>                         %s\n\n", tapDefault)
	fmt.Fprintf(os.Stderr, "   -h              Show this message.\n\n")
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

func main() {
	var (
		flagAddr    = flag.String("a", localTapIPDefault, "IP source address (client mode only)")
		flagSrcPort = flag.String("s", "", "TCP source port (client mode only)")
		flagNextHop = flag.String("n", gatewayTapIPDefault, "IP next-hop address")
		flagWin     = flag.Int("w", tcp.NewTCPConfig().RecvCapacity, "Receive window size")
		flagTimeout = flag.Int("t", int(tcp.NewTCPConfig().TimeoutDefault), "Retransmission timeout (ms)")
		flagTapDev  = flag.String("d", tapDefault, "TAP device name")
		flagHelp    = flag.Bool("h", false, "Show help")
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

	// Source/Destination addresses
	srcPort := uint16(0)
	if *flagSrcPort != "" {
		srcPort, err = parseUint16(*flagSrcPort)
		if err != nil {
			usage("ERROR: invalid source port.")
			os.Exit(1)
		}
	} else {
		srcPort = uint16(1024 + rand.Intn(65535-1024))
	}

	srcIP := netif.NewAddress(*flagAddr, srcPort)
	dstIP := netif.NewAddress(host, port)
	nextHop := netif.NewAddress(*flagNextHop, 0)

	// Open TAP device
	tapName := *flagTapDev
	if tapName == "" {
		tapName = tapDefault
	}

	dev, err := tuntap.Open(tuntap.Config{
		Name: tapName,
		Tun:  false,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening TAP device %s: %v\n", tapName, err)
		os.Exit(1)
	}
	defer dev.Close()

	// Choose a random private Ethernet address for this host
	localEth := netif.RandomPrivateEthernetAddress(int(time.Now().UnixNano()))

	// Build TAP adapter and socket
	baseAdapter, err := socket.NewTCPOverIPv4OverEthernetTapAdapter(dev, localEth, srcIP, nextHop)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating TAP adapter: %v\n", err)
		os.Exit(1)
	}

	adapter := socket.TCPOverIPv4Adapter(baseAdapter)
	fdCfg := socket.FdAdapterConfig{
		Source:      srcIP,
		Destination: dstIP,
	}

	sock := socket.NewTCPSpongeSocket(adapter)

	if err := sock.Connect(*cfg, fdCfg); err != nil {
		fmt.Fprintf(os.Stderr, "connect failed: %v\n", err)
		os.Exit(1)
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
