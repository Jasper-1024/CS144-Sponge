package main

// Go version of apps/udp_tcpdump.cc
//
// Listens on a network interface using libpcap (via gopacket/pcap),
// parses IPv4/IPv6 + UDP, and then tries to interpret the UDP payload
// as a TCP segment produced by the CS144 TCP implementation.

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
	"github.com/google/gopacket/pcap"

	"sponge-go/tcp"
)

func usage(msg string) {
	fmt.Fprintf(os.Stderr, "Usage: udp-tcpdump [-i interface] [bpf-filter...]\n\n")
	fmt.Fprintf(os.Stderr, "  -i interface   Capture on this interface (default: first non-loopback)\n")
	fmt.Fprintf(os.Stderr, "  bpf-filter     Optional pcap filter expression (default: udp)\n\n")
	if msg != "" {
		fmt.Fprintln(os.Stderr, msg)
	}
}

// chooseDefaultDevice picks the first non-loopback device, or the first device
// if all are loopback.
func chooseDefaultDevice() (string, error) {
	devs, err := pcap.FindAllDevs()
	if err != nil {
		return "", err
	}
	if len(devs) == 0 {
		return "", fmt.Errorf("no capture devices found")
	}
	// Prefer a non-loopback device if possible; fall back to the first one.
	for _, d := range devs {
		if !strings.HasPrefix(d.Name, "lo") {
			return d.Name, nil
		}
	}
	return devs[0].Name, nil
}

func main() {
	var (
		iface = flag.String("i", "", "Interface to capture on")
		help  = flag.Bool("h", false, "Show help")
	)
	flag.Parse()

	if *help {
		usage("")
		return
	}

	device := *iface
	if device == "" {
		var err error
		device, err = chooseDefaultDevice()
		if err != nil {
			usage(fmt.Sprintf("ERROR: %v", err))
			os.Exit(1)
		}
	}

	filter := "udp"
	if extra := flag.Args(); len(extra) > 0 {
		filter = strings.Join(extra, " ")
	}

	handle, err := pcap.OpenLive(device, 65535, true, pcap.BlockForever)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error initiating capture on %s: %v\n", device, err)
		os.Exit(1)
	}
	defer handle.Close()

	if err := handle.SetBPFFilter(filter); err != nil {
		fmt.Fprintf(os.Stderr, "Error setting filter %q: %v\n", filter, err)
		os.Exit(1)
	}

	fmt.Fprintf(os.Stderr, "Capturing on interface %s with filter %q\n", device, filter)

	packetSource := gopacket.NewPacketSource(handle, handle.LinkType())

	for packet := range packetSource.Packets() {
		ip4Layer := packet.Layer(layers.LayerTypeIPv4)
		ip6Layer := packet.Layer(layers.LayerTypeIPv6)
		udpLayer := packet.Layer(layers.LayerTypeUDP)

		if udpLayer == nil || (ip4Layer == nil && ip6Layer == nil) {
			continue
		}

		udp, _ := udpLayer.(*layers.UDP)
		srcIP, dstIP := "?", "?"

		if ip4Layer != nil {
			ip4 := ip4Layer.(*layers.IPv4)
			srcIP = ip4.SrcIP.String()
			dstIP = ip4.DstIP.String()
		} else if ip6Layer != nil {
			ip6 := ip6Layer.(*layers.IPv6)
			srcIP = ip6.SrcIP.String()
			dstIP = ip6.DstIP.String()
		}

		payload := udp.Payload
		if len(payload) == 0 {
			continue
		}

		seg := tcp.NewTCPSegment()
		if err := seg.Parse(payload, 0, 0); err != nil {
			// Not a recognizable TCP header; skip.
			continue
		}

		hdr := seg.Header()
		seqlen := seg.LengthInSequenceSpace()

		flags := ""
		if hdr.URG {
			flags += "U"
		}
		if hdr.PSH {
			flags += "P"
		}
		if hdr.RST {
			flags += "R"
		}
		if hdr.SYN {
			flags += "S"
		}
		if hdr.FIN {
			flags += "F"
		}
		if hdr.ACK {
			flags += "."
		}
		if flags == "" {
			flags = "none"
		}

		fmt.Printf("%s:%d > %s:%d Flags [%s] seq %d",
			srcIP, hdr.SPort, dstIP, hdr.DPort, flags, hdr.Seqno.RawValue())

		if seqlen > 0 {
			fmt.Printf(":%d", hdr.Seqno.RawValue()+uint32(seqlen))
		}

		if hdr.ACK {
			fmt.Printf(" ack %d", hdr.Ackno.RawValue())
		}

		fmt.Printf(" win %d length %d\n", hdr.Win, len(payload))
	}
}
