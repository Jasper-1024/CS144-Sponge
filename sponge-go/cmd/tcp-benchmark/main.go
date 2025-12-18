package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"runtime/pprof"
	"time"

	"sponge-go/connection"
	"sponge-go/tcp"
)

const chunkSize = 100 * 1024 * 1024  // 100 MB random chunk
const totalData = 2048 * 1024 * 1024 // 1 GB total transfer

// moveSegments moves segments from connection x to connection y
// If reorder is true, segments are delivered in reverse order
func moveSegments(x, y *connection.TCPConnection, segments *[]*tcp.TCPSegment, reorder bool) {
	// Collect all segments from x
	segsOut := x.SegmentsOut()
	*segments = append(*segments, segsOut...)

	// Deliver segments to y (in order or reversed)
	if reorder {
		// Reverse order
		for i := len(*segments) - 1; i >= 0; i-- {
			y.SegmentReceived((*segments)[i])
		}
	} else {
		// Normal order
		for _, seg := range *segments {
			y.SegmentReceived(seg)
		}
	}

	// Clear segments
	*segments = (*segments)[:0]
}

// mainLoop executes the benchmark test loop
func mainLoop(reorder bool, dataToSend []byte) {
	cfg := tcp.NewTCPConfig()
	x := connection.NewTCPConnection(*cfg)
	y := connection.NewTCPConnection(*cfg)

	// Initialize connections
	x.Connect()
	y.EndInputStream()

	xClosed := false
	dataReceived := make([]byte, 0, totalData)
	writeOffset := 0

	firstTime := time.Now()

	loop := func() {
		// Write input into x
		for writeOffset < len(dataToSend) && x.RemainingOutboundCapacity() > 0 {
			want := min(x.RemainingOutboundCapacity(), len(dataToSend)-writeOffset)
			written := x.Write(dataToSend[writeOffset : writeOffset+want])
			if want != written {
				fmt.Fprintf(os.Stderr, "want = %d, written = %d\n", want, written)
				os.Exit(1)
			}
			writeOffset += written
		}

		if writeOffset >= len(dataToSend) && !xClosed {
			x.EndInputStream()
			xClosed = true
		}

		// Exchange segments between x and y
		var segments []*tcp.TCPSegment
		moveSegments(x, y, &segments, reorder)
		moveSegments(y, x, &segments, false)

		// Read output from y
		inboundStream := y.InboundStream().StreamOut()
		availableOutput := inboundStream.BufferSize()
		if availableOutput > 0 {
			buf := make([]byte, availableOutput)
			n, _ := inboundStream.Read(buf)
			dataReceived = append(dataReceived, buf[:n]...)
		}

		// Time passes
		x.Tick(1000)
		y.Tick(1000)
	}

	// Main loop - run until y receives all data
	for !y.InboundStream().StreamOut().Eof() {
		loop()
	}

	// Verify data integrity
	if len(dataReceived) != len(dataToSend) {
		fmt.Fprintf(os.Stderr, "data length mismatch: sent %d, received %d\n",
			len(dataToSend), len(dataReceived))
		os.Exit(1)
	}

	for i := range dataReceived {
		if dataReceived[i] != dataToSend[i] {
			fmt.Fprintf(os.Stderr, "data mismatch at byte %d\n", i)
			os.Exit(1)
		}
	}

	finalTime := time.Now()
	duration := finalTime.Sub(firstTime)

	// Calculate throughput in Gbit/s
	gigabitsPerSecond := float64(totalData*8) / float64(duration.Nanoseconds())

	if reorder {
		fmt.Printf("CPU-limited throughput with reordering: %.2f Gbit/s\n", gigabitsPerSecond)
	} else {
		fmt.Printf("CPU-limited throughput                : %.2f Gbit/s\n", gigabitsPerSecond)
	}

	// Continue loop until both connections are inactive
	for x.Active() || y.Active() {
		loop()
	}
}

var cpuprofile = flag.String("cpuprofile", "cpu.prof", "write cpu profile to file")
var memprofile = flag.String("memprofile", "mem.prof", "write memory profile to file")

func main() {
	flag.Parse()

	// Prepare test data BEFORE profiling starts
	// Generate 100MB random chunk, then repeat to make 1GB
	fmt.Println("Preparing test data...")
	chunk := make([]byte, chunkSize)
	rng := rand.New(rand.NewSource(42)) // 固定种子，确保每次数据相同
	for i := range chunk {
		chunk[i] = byte(rng.Intn(256))
	}
	dataToSend := make([]byte, totalData)
	for i := 0; i < totalData/chunkSize; i++ {
		copy(dataToSend[i*chunkSize:], chunk)
	}
	fmt.Println("Data preparation complete")

	// Start CPU profiling if requested
	if *cpuprofile != "" {
		f, err := os.Create(*cpuprofile)
		if err != nil {
			log.Fatal("could not create CPU profile: ", err)
		}
		defer f.Close()
		if err := pprof.StartCPUProfile(f); err != nil {
			log.Fatal("could not start CPU profile: ", err)
		}
		defer pprof.StopCPUProfile()
	}

	// Run both test modes - THIS is what we want to profile
	mainLoop(false, dataToSend) // Normal order
	mainLoop(true, dataToSend)  // With reordering

	// Write memory profile if requested
	if *memprofile != "" {
		f, err := os.Create(*memprofile)
		if err != nil {
			log.Fatal("could not create memory profile: ", err)
		}
		defer f.Close()
		if err := pprof.WriteHeapProfile(f); err != nil {
			log.Fatal("could not write memory profile: ", err)
		}
	}
}
