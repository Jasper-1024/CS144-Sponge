package tuntap

// Minimal Linux TUN/TAP wrapper.
//
// This mirrors the role of libsponge/util/tun.hh in the C++ code:
// it opens an existing persistent TUN/TAP device (created e.g. by
// tap.sh/tun.sh) and exposes it as an *os.File-like transport.

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

const (
	ifNameSize = 16 // IFNAMSIZ on Linux

	// Flags from <linux/if_tun.h>
	IFF_TUN   = 0x0001
	IFF_TAP   = 0x0002
	IFF_NO_PI = 0x1000

	// Ioctl number for TUNSETIFF (Linux-specific, 64‑bit).
	// Taken from <linux/if_tun.h>.
	TUNSETIFF = 0x400454ca
)

// ifreq is a minimal translation of struct ifreq with only the fields we need
// (name + flags). Layout matches Linux amd64; this is sufficient for the
// CS144 VM environment.
type ifreq struct {
	Name  [ifNameSize]byte
	Flags uint16
	_     [22]byte // padding to sizeof(struct ifreq)==40 on amd64
}

// Device represents an open TUN or TAP device.
type Device struct {
	file *os.File

	name string
	tun  bool
}

// Config controls how a TUN/TAP device is opened.
type Config struct {
	Name string // e.g. "tun144" or "tap10"
	Tun  bool   // true = TUN, false = TAP
}

// Open opens an existing persistent TUN or TAP device.
//
// Note: this does *not* create the device; it must already exist, e.g. via
// the tap.sh/tun.sh scripts in the repository.
func Open(cfg Config) (*Device, error) {
	if cfg.Name == "" {
		return nil, fmt.Errorf("tuntap: device name must not be empty")
	}

	f, err := os.OpenFile("/dev/net/tun", os.O_RDWR, 0)
	if err != nil {
		return nil, fmt.Errorf("tuntap: open /dev/net/tun: %w", err)
	}

	var req ifreq
	copy(req.Name[:], []byte(cfg.Name))

	flags := IFF_NO_PI
	if cfg.Tun {
		flags |= IFF_TUN
	} else {
		flags |= IFF_TAP
	}
	req.Flags = uint16(flags)

	// Issue TUNSETIFF ioctl to attach to the named device.
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), TUNSETIFF, uintptr(unsafe.Pointer(&req)))
	if errno != 0 {
		f.Close()
		return nil, fmt.Errorf("tuntap: TUNSETIFF %s failed: %v", cfg.Name, errno)
	}

	// Kernel may canonicalize the name (e.g., add suffix), so read back.
	nameBytes := req.Name[:]
	n := 0
	for ; n < len(nameBytes); n++ {
		if nameBytes[n] == 0 {
			break
		}
	}

	return &Device{
		file: f,
		name: string(nameBytes[:n]),
		tun:  cfg.Tun,
	}, nil
}

// Name returns the interface name (e.g. "tun144").
func (d *Device) Name() string {
	if d == nil {
		return ""
	}
	return d.name
}

// IsTUN reports whether this is a TUN (true) or TAP (false) device.
func (d *Device) IsTUN() bool {
	if d == nil {
		return false
	}
	return d.tun
}

// ReadPacket reads a single packet into buf and returns the number of bytes.
// For TUN devices this is an IPv4 packet; for TAP devices, an Ethernet frame.
func (d *Device) ReadPacket(buf []byte) (int, error) {
	if d == nil || d.file == nil {
		return 0, fmt.Errorf("tuntap: device is closed")
	}
	return d.file.Read(buf)
}

// WritePacket writes a single packet. For TUN devices this expects an
// IPv4 packet; for TAP devices, an Ethernet frame.
func (d *Device) WritePacket(p []byte) (int, error) {
	if d == nil || d.file == nil {
		return 0, fmt.Errorf("tuntap: device is closed")
	}
	return d.file.Write(p)
}

// Close closes the underlying file descriptor.
func (d *Device) Close() error {
	if d == nil || d.file == nil {
		return nil
	}
	err := d.file.Close()
	d.file = nil
	return err
}
