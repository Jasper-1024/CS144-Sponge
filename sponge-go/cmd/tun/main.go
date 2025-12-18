package main

// Go version of apps/tun.cc
//
// Opens a TUN device (default "tun144"), reads packets, dumps them,
// attempts to parse IPv4 and then TCP, and prints header summaries.

import (
	"encoding/hex"
	"flag"
	"fmt"
	"os"

	"sponge-go/netif"
	"sponge-go/tcp"
	"sponge-go/tuntap"
)

func hexdump(data []byte) {
	const bytesPerLine = 16
	for i := 0; i < len(data); i += bytesPerLine {
		end := i + bytesPerLine
		if end > len(data) {
			end = len(data)
		}
		line := data[i:end]
		fmt.Printf("%04x  %s\n", i, hex.EncodeToString(line))
	}
}

func usage(msg string) {
	fmt.Fprintf(os.Stderr, "Usage: tun [-d DEVICE]\n\n")
	fmt.Fprintf(os.Stderr, "  -d DEVICE   TUN device name (default tun144)\n\n")
	if msg != "" {
		fmt.Fprintln(os.Stderr, msg)
	}
}

func main() {
	var (
		flagDev = flag.String("d", "tun144", "TUN device name")
	)
	flag.Parse()

	devName := *flagDev
	if devName == "" {
		devName = "tun144"
	}

	dev, err := tuntap.Open(tuntap.Config{
		Name: devName,
		Tun:  true,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening TUN device %s: %v\n", devName, err)
		os.Exit(1)
	}
	defer dev.Close()

	buf := make([]byte, 65535)
	for {
		n, err := dev.ReadPacket(buf)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Read error: %v\n", err)
			return
		}
		if n == 0 {
			continue
		}

		data := buf[:n]
		fmt.Println("\n\n***")
		fmt.Println("*** Got packet:")
		fmt.Println("***")
		hexdump(data)

		ip := netif.NewInternetDatagram()
		fmt.Print("attempting to parse as ipv4 datagram... ")
		if err := ip.Parse(data); err != nil {
			fmt.Println("failed.")
			continue
		}
		fmt.Printf("success! len=%d, IPv4 header contents:\n", ip.Header().Len)
		fmt.Println(ip.Header().Summary())

		if ip.Header().Proto != netif.IPv4ProtoTCP {
			fmt.Println("Not TCP, skipping.")
			continue
		}

		fmt.Print("Attempting to parse as a TCP segment... ")
		seg := tcp.NewTCPSegment()
		if err := seg.Parse(ip.Payload(), ip.Header().Src, ip.Header().Dst); err != nil {
			fmt.Println("failed.")
			continue
		}
		fmt.Printf("success! payload len=%d, TCP header contents:\n", len(seg.Payload()))
		fmt.Println(seg.Header().Summary())
	}
}

