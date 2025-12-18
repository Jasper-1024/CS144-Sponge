package connection

import (
	"fmt"
	"testing"

	"sponge-go/tcp"
	"sponge-go/wrapping"
)

const DefaultTestWindow = 137

// TCPTestHarness provides testing utilities for TCPConnection
type TCPTestHarness struct {
	t         *testing.T
	fsm       *TCPConnection
	cfg       tcp.TCPConfig
	segmentsReceived []*tcp.TCPSegment
	stepsExecuted []string
}

// NewTCPTestHarness creates a new test harness
func NewTCPTestHarness(t *testing.T, cfg tcp.TCPConfig) *TCPTestHarness {
	return &TCPTestHarness{
		t:         t,
		fsm:       NewTCPConnection(cfg),
		cfg:       cfg,
		segmentsReceived: make([]*tcp.TCPSegment, 0),
		stepsExecuted: make([]string, 0),
	}
}

// SendFIN sends a FIN segment to the connection
func (h *TCPTestHarness) SendFIN(seqno wrapping.WrappingInt32, ackno *wrapping.WrappingInt32) {
	seg := tcp.NewTCPSegment()
	seg.Header().FIN = true
	seg.Header().Seqno = seqno
	seg.Header().Win = DefaultTestWindow

	if ackno != nil {
		seg.Header().ACK = true
		seg.Header().Ackno = *ackno
	}

	h.fsm.SegmentReceived(seg)
	h.processOutgoingSegments()
}

// SendACK sends an ACK segment
func (h *TCPTestHarness) SendACK(seqno, ackno wrapping.WrappingInt32, win *uint16) {
	windowSize := uint16(DefaultTestWindow)
	if win != nil {
		windowSize = *win
	}

	seg := tcp.NewTCPSegment()
	seg.Header().ACK = true
	seg.Header().Seqno = seqno
	seg.Header().Ackno = ackno
	seg.Header().Win = windowSize

	h.fsm.SegmentReceived(seg)
	h.processOutgoingSegments()
}

// SendRST sends a RST segment
func (h *TCPTestHarness) SendRST(seqno wrapping.WrappingInt32, ackno *wrapping.WrappingInt32) {
	seg := tcp.NewTCPSegment()
	seg.Header().RST = true
	seg.Header().Seqno = seqno
	seg.Header().Win = DefaultTestWindow

	if ackno != nil {
		seg.Header().ACK = true
		seg.Header().Ackno = *ackno
	}

	h.fsm.SegmentReceived(seg)
	h.processOutgoingSegments()
}

// SendSYN sends a SYN segment
func (h *TCPTestHarness) SendSYN(seqno wrapping.WrappingInt32, ackno *wrapping.WrappingInt32) {
	seg := tcp.NewTCPSegment()
	seg.Header().SYN = true
	seg.Header().Seqno = seqno
	seg.Header().Win = DefaultTestWindow

	if ackno != nil {
		seg.Header().ACK = true
		seg.Header().Ackno = *ackno
	}

	h.fsm.SegmentReceived(seg)
	h.processOutgoingSegments()
}

// SendByte sends a segment with one byte of data
func (h *TCPTestHarness) SendByte(seqno wrapping.WrappingInt32, ackno *wrapping.WrappingInt32, val byte) {
	seg := tcp.NewTCPSegment()
	seg.SetPayload([]byte{val})
	seg.Header().Seqno = seqno
	seg.Header().Win = DefaultTestWindow

	if ackno != nil {
		seg.Header().ACK = true
		seg.Header().Ackno = *ackno
	}

	h.fsm.SegmentReceived(seg)
	h.processOutgoingSegments()
}

// SendData sends a segment with data
func (h *TCPTestHarness) SendData(seqno, ackno wrapping.WrappingInt32, data []byte) {
	seg := tcp.NewTCPSegment()
	seg.SetPayload(data)
	seg.Header().ACK = true
	seg.Header().Seqno = seqno
	seg.Header().Ackno = ackno
	seg.Header().Win = DefaultTestWindow

	h.fsm.SegmentReceived(seg)
	h.processOutgoingSegments()
}

// Connect initiates a connection
func (h *TCPTestHarness) Connect() {
	h.fsm.Connect()
	h.processOutgoingSegments()
	h.stepsExecuted = append(h.stepsExecuted, "connect")
}

// Listen puts the connection in passive LISTEN mode (no-op in TCP FSM)
func (h *TCPTestHarness) Listen() {
	// Listen is passive - no action needed
	h.stepsExecuted = append(h.stepsExecuted, "listen")
}

// Write writes data to the connection
func (h *TCPTestHarness) Write(data []byte, expectedWritten *int) {
	written := h.fsm.Write(data)
	if expectedWritten != nil && written != *expectedWritten {
		h.t.Fatalf("Expected to write %d bytes, but wrote %d", *expectedWritten, written)
	}
	h.processOutgoingSegments()
	h.stepsExecuted = append(h.stepsExecuted, fmt.Sprintf("write %d bytes", len(data)))
}

// Close closes the outbound stream
func (h *TCPTestHarness) Close() {
	h.fsm.EndInputStream()
	h.processOutgoingSegments()
	h.stepsExecuted = append(h.stepsExecuted, "close")
}

// Tick advances time
func (h *TCPTestHarness) Tick(ms uint64) {
	h.fsm.Tick(ms)
	h.processOutgoingSegments()
	h.stepsExecuted = append(h.stepsExecuted, fmt.Sprintf("tick %d ms", ms))
}

// ExpectState checks if the connection is in the expected state
func (h *TCPTestHarness) ExpectState(expected State) {
	expectedState := NewTCPStateFromState(expected)
	actualState := h.fsm.State()

	if !actualState.Equal(expectedState) {
		h.t.Fatalf("Expected state %v, but got %v", expectedState.Name(), actualState.Name())
	}
	h.stepsExecuted = append(h.stepsExecuted, fmt.Sprintf("expect state %v", expected))
}

// ExpectNotInState checks that the connection is not in the given state
func (h *TCPTestHarness) ExpectNotInState(notExpected State) {
	notExpectedState := NewTCPStateFromState(notExpected)
	actualState := h.fsm.State()

	if actualState.Equal(notExpectedState) {
		h.t.Fatalf("Expected state to NOT be %v, but it was", notExpected)
	}
}

// ExpectSegment expects a segment with specific properties
func (h *TCPTestHarness) ExpectSegment(checker SegmentChecker) *tcp.TCPSegment {
	h.t.Helper() // Mark this as a helper function for better stack traces
	if len(h.segmentsReceived) == 0 {
		h.t.Fatal("Expected a segment but none was received")
	}

	seg := h.segmentsReceived[0]
	h.segmentsReceived = h.segmentsReceived[1:]

	if err := checker(seg); err != nil {
		h.t.Fatalf("Segment check failed: %v", err)
	}

	return seg
}

// ExpectOneSegment expects exactly one segment
func (h *TCPTestHarness) ExpectOneSegment(checker SegmentChecker) *tcp.TCPSegment {
	seg := h.ExpectSegment(checker)

	if len(h.segmentsReceived) > 0 {
		h.t.Fatal("Expected exactly one segment, but more were available")
	}

	return seg
}

// ExpectNoSegment verifies no segment was sent
func (h *TCPTestHarness) ExpectNoSegment() {
	if len(h.segmentsReceived) > 0 {
		h.t.Fatal("Expected no segment, but one was sent")
	}
	h.stepsExecuted = append(h.stepsExecuted, "expect no segment")
}

// ExpectBytesInFlight checks bytes in flight
func (h *TCPTestHarness) ExpectBytesInFlight(expected int) {
	actual := h.fsm.BytesInFlight()
	if actual != expected {
		h.t.Fatalf("Expected %d bytes in flight, but got %d", expected, actual)
	}
}

// ExpectUnassembledBytes checks unassembled bytes
func (h *TCPTestHarness) ExpectUnassembledBytes(expected int) {
	actual := h.fsm.UnassembledBytes()
	if actual != expected {
		h.t.Fatalf("Expected %d unassembled bytes, but got %d", expected, actual)
	}
}

// ExpectLingerTimer checks the linger timer value
func (h *TCPTestHarness) ExpectLingerTimer(expected uint64) {
	actual := h.fsm.TimeSinceLastSegmentReceived()
	if actual != expected {
		h.t.Fatalf("Expected linger timer %d, but got %d", expected, actual)
	}
}

// CanRead checks if a segment is available
func (h *TCPTestHarness) CanRead() bool {
	return len(h.segmentsReceived) > 0
}

// ExpectSegmentAvailable verifies that at least one segment is available
func (h *TCPTestHarness) ExpectSegmentAvailable() {
	if len(h.segmentsReceived) == 0 {
		h.t.Fatal("Expected segment to be available, but none was sent")
	}
	h.stepsExecuted = append(h.stepsExecuted, "expect segment available")
}

// SendSegment sends a segment back into the connection
func (h *TCPTestHarness) SendSegment(seg *tcp.TCPSegment) {
	h.fsm.SegmentReceived(seg)
	h.processOutgoingSegments()
	h.stepsExecuted = append(h.stepsExecuted, "send segment")
}

// ExpectData checks that the inbound stream contains expected data
func (h *TCPTestHarness) ExpectData(expected string) {
	buf := make([]byte, len(expected))
	n, _ := h.fsm.InboundStream().StreamOut().Read(buf)
	data := buf[:n]
	if string(data) != expected {
		h.t.Fatalf("Expected data %q, but got %q", expected, string(data))
	}
	h.stepsExecuted = append(h.stepsExecuted, fmt.Sprintf("expect data (%d bytes)", len(expected)))
}

// ExpectNoData checks that there is no data available in the inbound stream
func (h *TCPTestHarness) ExpectNoData() {
	available := h.fsm.InboundStream().StreamOut().BufferSize()
	if available > 0 {
		h.t.Fatalf("Expected no data, but %d bytes available", available)
	}
	h.stepsExecuted = append(h.stepsExecuted, "expect no data")
}

// processOutgoingSegments collects all outgoing segments
func (h *TCPTestHarness) processOutgoingSegments() {
	segs := h.fsm.SegmentsOut()
	h.segmentsReceived = append(h.segmentsReceived, segs...)
}

// SegmentChecker is a function that checks a segment's properties
type SegmentChecker func(*tcp.TCPSegment) error

// WithSYN creates a checker for the SYN flag
func WithSYN(expected bool) SegmentChecker {
	return func(seg *tcp.TCPSegment) error {
		if seg.Header().SYN != expected {
			return fmt.Errorf("expected SYN=%v, got %v", expected, seg.Header().SYN)
		}
		return nil
	}
}

// WithACK creates a checker for the ACK flag
func WithACK(expected bool) SegmentChecker {
	return func(seg *tcp.TCPSegment) error {
		if seg.Header().ACK != expected {
			return fmt.Errorf("expected ACK=%v, got %v", expected, seg.Header().ACK)
		}
		return nil
	}
}

// WithFIN creates a checker for the FIN flag
func WithFIN(expected bool) SegmentChecker {
	return func(seg *tcp.TCPSegment) error {
		if seg.Header().FIN != expected {
			return fmt.Errorf("expected FIN=%v, got %v", expected, seg.Header().FIN)
		}
		return nil
	}
}

// WithRST creates a checker for the RST flag
func WithRST(expected bool) SegmentChecker {
	return func(seg *tcp.TCPSegment) error {
		if seg.Header().RST != expected {
			return fmt.Errorf("expected RST=%v, got %v", expected, seg.Header().RST)
		}
		return nil
	}
}

// WithSeqno creates a checker for the sequence number
func WithSeqno(expected wrapping.WrappingInt32) SegmentChecker {
	return func(seg *tcp.TCPSegment) error {
		if seg.Header().Seqno != expected {
			return fmt.Errorf("expected seqno=%v, got %v", expected, seg.Header().Seqno)
		}
		return nil
	}
}

// WithAckno creates a checker for the acknowledgment number
func WithAckno(expected wrapping.WrappingInt32) SegmentChecker {
	return func(seg *tcp.TCPSegment) error {
		if seg.Header().Ackno != expected {
			return fmt.Errorf("expected ackno=%v, got %v", expected, seg.Header().Ackno)
		}
		return nil
	}
}

// WithPayloadSize creates a checker for the payload size
func WithPayloadSize(expected int) SegmentChecker {
	return func(seg *tcp.TCPSegment) error {
		if len(seg.Payload()) != expected {
			return fmt.Errorf("expected payload size=%d, got %d", expected, len(seg.Payload()))
		}
		return nil
	}
}

// WithData creates a checker for the payload data
func WithData(expected string) SegmentChecker {
	return func(seg *tcp.TCPSegment) error {
		if string(seg.Payload()) != expected {
			return fmt.Errorf("expected data %q, got %q", expected, string(seg.Payload()))
		}
		return nil
	}
}

// WithNoFlags checks that no flags are set
func WithNoFlags() SegmentChecker {
	return func(seg *tcp.TCPSegment) error {
		if seg.Header().SYN {
			return fmt.Errorf("expected no SYN flag")
		}
		if seg.Header().FIN {
			return fmt.Errorf("expected no FIN flag")
		}
		if seg.Header().RST {
			return fmt.Errorf("expected no RST flag")
		}
		// Note: ACK flag can be set with "no flags" in TCP context
		return nil
	}
}

// CombineCheckers combines multiple checkers
func CombineCheckers(checkers ...SegmentChecker) SegmentChecker {
	return func(seg *tcp.TCPSegment) error {
		for _, checker := range checkers {
			if err := checker(seg); err != nil {
				return err
			}
		}
		return nil
	}
}

// Helper constructors for common test scenarios

// InListen creates a harness in LISTEN state
func InListen(t *testing.T, cfg tcp.TCPConfig) *TCPTestHarness {
	h := NewTCPTestHarness(t, cfg)
	return h
}

// InSynSent creates a harness in SYN_SENT state
func InSynSent(t *testing.T, cfg tcp.TCPConfig, txISN wrapping.WrappingInt32) *TCPTestHarness {
	isn := txISN.RawValue()
	cfg.FixedISN = &isn

	h := NewTCPTestHarness(t, cfg)
	h.Connect()
	h.ExpectOneSegment(CombineCheckers(
		WithSYN(true),
		WithACK(false),
		WithSeqno(txISN),
		WithPayloadSize(0),
	))

	return h
}

// InEstablished creates a harness in ESTABLISHED state
func InEstablished(t *testing.T, cfg tcp.TCPConfig, txISN, rxISN wrapping.WrappingInt32) *TCPTestHarness {
	h := InSynSent(t, cfg, txISN)
	// Send SYN-ACK: must acknowledge the SYN we sent (txISN + 1)
	acknoValue := txISN.Add(1)
	h.SendSYN(rxISN, &acknoValue)
	h.ExpectOneSegment(CombineCheckers(
		WithACK(true),
		WithSYN(false),
		WithAckno(rxISN.Add(1)),
		WithPayloadSize(0),
	))

	return h
}

// InFinWait1 creates a harness in FIN_WAIT_1 state
func InFinWait1(t *testing.T, cfg tcp.TCPConfig, txISN, rxISN wrapping.WrappingInt32) *TCPTestHarness {
	h := InEstablished(t, cfg, txISN, rxISN)
	h.Close()
	h.ExpectOneSegment(CombineCheckers(
		WithFIN(true),
		WithACK(true),
		WithAckno(rxISN.Add(1)),
		WithSeqno(txISN.Add(1)),
	))

	return h
}

// InFinWait2 creates a harness in FIN_WAIT_2 state
func InFinWait2(t *testing.T, cfg tcp.TCPConfig, txISN, rxISN wrapping.WrappingInt32) *TCPTestHarness {
	h := InFinWait1(t, cfg, txISN, rxISN)
	h.SendACK(rxISN.Add(1), txISN.Add(2), nil)

	return h
}

// InCloseWait creates a harness in CLOSE_WAIT state
func InCloseWait(t *testing.T, cfg tcp.TCPConfig, txISN, rxISN wrapping.WrappingInt32) *TCPTestHarness {
	h := InEstablished(t, cfg, txISN, rxISN)
	ackno := txISN.Add(1)
	h.SendFIN(rxISN.Add(1), &ackno)
	h.ExpectOneSegment(CombineCheckers(
		WithACK(true),
		WithAckno(rxISN.Add(2)),
	))

	return h
}

// InLastAck creates a harness in LAST_ACK state
func InLastAck(t *testing.T, cfg tcp.TCPConfig, txISN, rxISN wrapping.WrappingInt32) *TCPTestHarness {
	h := InCloseWait(t, cfg, txISN, rxISN)
	h.Close()
	h.ExpectOneSegment(CombineCheckers(
		WithFIN(true),
		WithACK(true),
		WithSeqno(txISN.Add(1)),
		WithAckno(rxISN.Add(2)),
	))

	return h
}

// InClosing creates a harness in CLOSING state
func InClosing(t *testing.T, cfg tcp.TCPConfig, txISN, rxISN wrapping.WrappingInt32) *TCPTestHarness {
	h := InFinWait1(t, cfg, txISN, rxISN)
	ackno := txISN.Add(1)
	h.SendFIN(rxISN.Add(1), &ackno)
	h.ExpectOneSegment(CombineCheckers(
		WithACK(true),
		WithAckno(rxISN.Add(2)),
	))

	return h
}

// InTimeWait creates a harness in TIME_WAIT state
func InTimeWait(t *testing.T, cfg tcp.TCPConfig, txISN, rxISN wrapping.WrappingInt32) *TCPTestHarness {
	h := InFinWait1(t, cfg, txISN, rxISN)
	ackno := txISN.Add(2)
	h.SendFIN(rxISN.Add(1), &ackno)
	h.ExpectOneSegment(CombineCheckers(
		WithACK(true),
		WithAckno(rxISN.Add(2)),
	))

	return h
}
