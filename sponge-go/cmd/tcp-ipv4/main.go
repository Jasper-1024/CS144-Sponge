package main

// Go version of apps/tcp_ipv4.cc
//
// Builds a TCP stack on top of a Linux TUN device using the same CLI as the
// C++ tool, and then copies data between stdin/stdout and the TCP connection.

import (
	"flag"
	"fmt"
	"io"
	"math"
	"math/rand"
	"os"
	"strconv"
	"sync"

	"sponge-go/netif"
	"sponge-go/socket"
	"sponge-go/tcp"
	"sponge-go/tuntap"
)

const (
	tunDefault          = "tun144"
	localAddressDefault = "169.254.144.9"
)

func usage(msg string) {
	fmt.Fprintf(os.Stderr, "Usage: tcp-ipv4 [options] <host> <port>\n\n")
	fmt.Fprintf(os.Stderr, "   Option                                                          Default\n")
	fmt.Fprintf(os.Stderr, "   --                                                              --\n\n")
	fmt.Fprintf(os.Stderr, "   -l              Server (listen) mode.                           (client mode)\n")
	fmt.Fprintf(os.Stderr, "                   In server mode, <host>:<port> is the address to bind.\n\n")
	fmt.Fprintf(os.Stderr, "   -a <addr>       Set source address (client mode only)           %s\n", localAddressDefault)
	fmt.Fprintf(os.Stderr, "   -s <port>       Set source port (client mode only)              (random)\n\n")
	fmt.Fprintf(os.Stderr, "   -w <winsz>      Use a window of <winsz> bytes                   %d\n", tcp.NewTCPConfig().MaxPayloadSize)
	fmt.Fprintf(os.Stderr, "   -t <tmout>      Set rt_timeout to tmout                         %d\n", tcp.NewTCPConfig().TimeoutDefault)
	fmt.Fprintf(os.Stderr, "   -d <tundev>     Connect to tun <tundev>                         %s\n\n", tunDefault)
	fmt.Fprintf(os.Stderr, "   -Lu <loss>      Set uplink loss to <rate> (float in 0..1)       (no loss)\n")
	fmt.Fprintf(os.Stderr, "   -Ld <loss>      Set downlink loss to <rate> (float in 0..1)     (no loss)\n\n")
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

// floatLossToUint16 maps a float in [0,1] to a uint16 threshold like C++.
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
		flagAddr     = flag.String("a", localAddressDefault, "Source address (client mode only)")
		flagSrcPort  = flag.String("s", "", "Source port (client mode only)")
		flagWin      = flag.Int("w", tcp.NewTCPConfig().RecvCapacity, "Receive window size")
		flagTimeout  = flag.Int("t", int(tcp.NewTCPConfig().TimeoutDefault), "Retransmission timeout (ms)")
		flagTunDev   = flag.String("d", tunDefault, "TUN device name")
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

	// Build TCPConfig
	cfg := tcp.NewTCPConfig()
	if *flagWin > 0 {
		cfg.RecvCapacity = *flagWin
	}
	if *flagTimeout > 0 {
		cfg.RTTimeout = uint16(*flagTimeout)
	}

	// Build FdAdapterConfig
	var fdCfg socket.FdAdapterConfig
	if *flagListen {
		// Server mode: source address is "0:port" (INADDR_ANY, specific port)
		fdCfg.Source = netif.NewAddress("0.0.0.0", port)
	} else {
		// Client mode: destination is host:port, source address/port configurable
		srcPort := uint16(0)
		if *flagSrcPort != "" {
			srcPort, err = parseUint16(*flagSrcPort)
			if err != nil {
				usage("ERROR: invalid source port.")
				os.Exit(1)
			}
		} else {
			// Random ephemeral source port
			srcPort = uint16(1024 + rand.Intn(65535-1024))
		}
		fdCfg.Source = netif.NewAddress(*flagAddr, srcPort)
		fdCfg.Destination = netif.NewAddress(host, port)
	}
	fdCfg.LossRateUp = floatLossToUint16(*flagLossUp)
	fdCfg.LossRateDown = floatLossToUint16(*flagLossDown)

	// Open TUN device
	tunName := *flagTunDev
	if tunName == "" {
		tunName = tunDefault
	}

	dev, err := tuntap.Open(tuntap.Config{
		Name: tunName,
		Tun:  true,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening TUN device %s: %v\n", tunName, err)
		os.Exit(1)
	}
	defer dev.Close()

	// Build adapter (with optional loss wrapper)
	baseAdapter, err := socket.NewTCPOverIPv4OverTunAdapter(dev)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating TUN adapter: %v\n", err)
		os.Exit(1)
	}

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

	// Bidirectional stream copy: stdin -> socket, socket -> stdout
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
