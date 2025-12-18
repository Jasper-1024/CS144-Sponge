package netif

import (
	"fmt"
	"net"
	"strconv"
	"strings"
)

// Address represents an IP address with optional port
// Simplified version of the C++ Address class
type Address struct {
	ip   string
	port uint16
}

// NewAddress creates an Address from IP string and port
func NewAddress(ip string, port uint16) Address {
	return Address{ip: ip, port: port}
}

// ParseAddress parses an IP address string (e.g., "192.168.0.1")
func ParseAddress(ipStr string) (Address, error) {
	// Handle "ip:port" format
	if strings.Contains(ipStr, ":") {
		parts := strings.Split(ipStr, ":")
		if len(parts) == 2 {
			port, err := strconv.ParseUint(parts[1], 10, 16)
			if err != nil {
				return Address{}, fmt.Errorf("invalid port: %s", parts[1])
			}
			return Address{ip: parts[0], port: uint16(port)}, nil
		}
	}
	return Address{ip: ipStr, port: 0}, nil
}

// IP returns the IP address string
func (a Address) IP() string {
	return a.ip
}

// Port returns the port number
func (a Address) Port() uint16 {
	return a.port
}

// IPv4Numeric returns the IP address as a 32-bit integer (network byte order)
func (a Address) IPv4Numeric() uint32 {
	ip := net.ParseIP(a.ip)
	if ip == nil {
		return 0
	}
	ip = ip.To4()
	if ip == nil {
		return 0
	}
	return uint32(ip[0])<<24 | uint32(ip[1])<<16 | uint32(ip[2])<<8 | uint32(ip[3])
}

// FromIPv4Numeric creates an Address from a 32-bit numeric IP
func FromIPv4Numeric(ip uint32) Address {
	return Address{
		ip: fmt.Sprintf("%d.%d.%d.%d",
			(ip>>24)&0xff, (ip>>16)&0xff, (ip>>8)&0xff, ip&0xff),
		port: 0,
	}
}

// String returns a human-readable representation
func (a Address) String() string {
	if a.port != 0 {
		return fmt.Sprintf("%s:%d", a.ip, a.port)
	}
	return a.ip
}

// Equal checks if two addresses are equal
func (a Address) Equal(other Address) bool {
	return a.IPv4Numeric() == other.IPv4Numeric()
}
