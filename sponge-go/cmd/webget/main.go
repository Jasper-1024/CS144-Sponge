package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

func getURL(host, path string) {
	// 1. Connect to the "http" service on the host
	// 2. Request the URL path
	// 3. Print everything the server sends back until EOF

	// 标准库 http
	resp, err := http.Get(fmt.Sprintf("http://%s%s", host, path))
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to get URL: %v\n", err)
		return
	}
	// 关闭连接
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "failed to get URL: %s\n", resp.Status)
		return
	}

	bytesCopied, err := io.Copy(os.Stdout, resp.Body)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to copy response body: %v\n", err)
		return
	}
	fmt.Fprintf(os.Stderr, "copied %d bytes\n", bytesCopied)
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s HOST PATH\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "\tExample: %s stanford.edu /class/cs144\n", os.Args[0])
		os.Exit(1)
	}

	host := os.Args[1]
	path := os.Args[2]

	getURL(host, path)
}
