package main

// Go version of apps/tcp_native.cc
//
// Simple wrapper around the OS TCP stack: either connects to a remote host
// or listens and accepts a single incoming connection, then copies between
// stdin/stdout and the TCP connection.

import (
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"sync"
)

func usage(msg string) {
	fmt.Fprintf(os.Stderr, "Usage: tcp-native [-l] <host> <port>\n\n")
	fmt.Fprintf(os.Stderr, "  -l specifies listen mode; <host>:<port> is the listening address.\n")
	if msg != "" {
		fmt.Fprintln(os.Stderr, msg)
	}
}

func main() {
	var (
		flagListen = flag.Bool("l", false, "Listen mode")
	)
	flag.Parse()

	args := flag.Args()
	if (*flagListen && len(args) < 2) || (!*flagListen && len(args) < 2) {
		usage("ERROR: required arguments are missing.")
		os.Exit(1)
	}

	host := args[0]
	port := args[1]

	var conn net.Conn
	var err error

	if *flagListen {
		ln, err := net.Listen("tcp", net.JoinHostPort(host, port))
		if err != nil {
			fmt.Fprintf(os.Stderr, "listen failed: %v\n", err)
			os.Exit(1)
		}
		defer ln.Close()

		conn, err = ln.Accept()
		if err != nil {
			fmt.Fprintf(os.Stderr, "accept failed: %v\n", err)
			os.Exit(1)
		}
	} else {
		conn, err = net.Dial("tcp", net.JoinHostPort(host, port))
		if err != nil {
			fmt.Fprintf(os.Stderr, "connect failed: %v\n", err)
			os.Exit(1)
		}
	}
	defer conn.Close()

	// Bidirectional copy stdin<->conn<->stdout
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		_, _ = io.Copy(conn, os.Stdin)
		_ = conn.(*net.TCPConn).CloseWrite()
	}()

	go func() {
		defer wg.Done()
		_, _ = io.Copy(os.Stdout, conn)
	}()

	wg.Wait()
}

