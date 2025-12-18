package sender

import (
	"fmt"
	"sponge-go/tcp"
	"sponge-go/wrapping"
	"strings"
	"testing"
	"unicode"
)

const DefaultTestWindow = 137

// TestStep represents a test action or expectation
type TestStep interface {
	Description() string
	Execute(t *testing.T, s *TCPSender, segments *[]*tcp.TCPSegment)
}

// Harness manages test execution and provides detailed failure reporting
type Harness struct {
	t             *testing.T
	name          string
	sender        *TCPSender
	segments      []*tcp.TCPSegment
	stepsExecuted []string
}

// NewHarness creates a new test harness with a TCPSender
func NewHarness(t *testing.T, testName string, config *tcp.TCPConfig) *Harness {
	t.Helper()

	var fixedISN *wrapping.WrappingInt32
	if config.FixedISN != nil {
		isn := wrapping.NewWrappingInt32(*config.FixedISN)
		fixedISN = &isn
	}

	sender := NewTCPSender(config.SendCapacity, config.RTTimeout, fixedISN)
	h := &Harness{
		t:             t,
		name:          testName,
		sender:        sender,
		segments:      make([]*tcp.TCPSegment, 0),
		stepsExecuted: []string{fmt.Sprintf("Initialized with (retx-timeout=%d) and called fill_window()", config.RTTimeout)},
	}

	sender.FillWindow()
	h.collectOutput()

	return h
}

// Execute runs a test step and records the execution history
func (h *Harness) Execute(step TestStep) {
	h.t.Helper()

	// Execute the step
	step.Execute(h.t, h.sender, &h.segments)

	// Collect any new segments
	h.collectOutput()

	// If test failed, print execution history and fail
	if h.t.Failed() {
		h.printFailureHistory(step)
		h.t.FailNow()
	}

	// Record successful execution
	h.stepsExecuted = append(h.stepsExecuted, step.Description())
}

// collectOutput collects segments from the sender's output queue
func (h *Harness) collectOutput() {
	segmentsOut := h.sender.SegmentsOut()
	h.segments = append(h.segments, segmentsOut...)
	// Channel is automatically drained by SegmentsOut(), no manual clearing needed
}

// printFailureHistory prints the execution history when a test fails
func (h *Harness) printFailureHistory(failedStep TestStep) {
	h.t.Helper()
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("\n=== Test Failure: %s ===\n", h.name))
	sb.WriteString(fmt.Sprintf("Failed on step: %s\n\n", failedStep.Description()))
	sb.WriteString("Steps executed successfully:\n")
	for _, step := range h.stepsExecuted {
		sb.WriteString(fmt.Sprintf("  ✓ %s\n", step))
	}
	h.t.Log(sb.String())
}

// ============================================================================
// EXPECTATIONS - Verify TCPSender state
// ============================================================================

// ExpectState verifies the sender is in the expected state
type ExpectState struct {
	Expected string
}

func (es *ExpectState) Description() string {
	return fmt.Sprintf("expect state `%s`", es.Expected)
}

func (es *ExpectState) Execute(t *testing.T, s *TCPSender, segments *[]*tcp.TCPSegment) {
	t.Helper()
	actual := getStateSummary(s)
	if actual != es.Expected {
		t.Errorf("The TCPSender was in state `%s`, but it was expected to be in state `%s`",
			actual, es.Expected)
	}
}

// ExpectSeqno verifies the next sequence number
type ExpectSeqno struct {
	Expected wrapping.WrappingInt32
}

func (esn *ExpectSeqno) Description() string {
	return fmt.Sprintf("expect next seqno %d", esn.Expected.RawValue())
}

func (esn *ExpectSeqno) Execute(t *testing.T, s *TCPSender, segments *[]*tcp.TCPSegment) {
	t.Helper()
	actual := s.NextSeqno()
	if !actual.Equal(esn.Expected) {
		t.Errorf("The TCPSender reported that the next seqno is `%d`, but it was expected to be `%d`",
			actual.RawValue(), esn.Expected.RawValue())
	}
}

// ExpectBytesInFlight verifies bytes in flight
type ExpectBytesInFlight struct {
	Expected int
}

func (ebif *ExpectBytesInFlight) Description() string {
	return fmt.Sprintf("expect %d bytes in flight", ebif.Expected)
}

func (ebif *ExpectBytesInFlight) Execute(t *testing.T, s *TCPSender, segments *[]*tcp.TCPSegment) {
	t.Helper()
	actual := s.BytesInFlight()
	if actual != ebif.Expected {
		t.Errorf("The TCPSender reported %d bytes in flight, but there was expected to be %d bytes in flight",
			actual, ebif.Expected)
	}
}

// ExpectNoSegment verifies no segments were produced
type ExpectNoSegment struct{}

func (ens *ExpectNoSegment) Description() string {
	return "expect no (more) segments"
}

func (ens *ExpectNoSegment) Execute(t *testing.T, s *TCPSender, segments *[]*tcp.TCPSegment) {
	t.Helper()
	if len(*segments) > 0 {
		lastSeg := (*segments)[len(*segments)-1]
		t.Errorf("The TCPSender sent a segment, but should not have. Segment info:\n\t%s with %d bytes",
			lastSeg.Header().Summary(), len(lastSeg.Payload()))
	}
}

// ExpectSegment verifies a segment with specific properties was produced
type ExpectSegment struct {
	ACK         *bool
	RST         *bool
	SYN         *bool
	FIN         *bool
	Seqno       *wrapping.WrappingInt32
	Ackno       *wrapping.WrappingInt32
	Win         *uint16
	PayloadSize *int
	Data        *string
}

func (es *ExpectSegment) WithACK(ack bool) *ExpectSegment {
	es.ACK = &ack
	return es
}

func (es *ExpectSegment) WithRST(rst bool) *ExpectSegment {
	es.RST = &rst
	return es
}

func (es *ExpectSegment) WithSYN(syn bool) *ExpectSegment {
	es.SYN = &syn
	return es
}

func (es *ExpectSegment) WithFIN(fin bool) *ExpectSegment {
	es.FIN = &fin
	return es
}

func (es *ExpectSegment) WithNoFlags() *ExpectSegment {
	falseVal := false
	es.ACK = &falseVal
	es.RST = &falseVal
	es.SYN = &falseVal
	es.FIN = &falseVal
	return es
}

func (es *ExpectSegment) WithSeqno(seqno wrapping.WrappingInt32) *ExpectSegment {
	es.Seqno = &seqno
	return es
}

func (es *ExpectSegment) WithSeqnoU32(seqno uint32) *ExpectSegment {
	isn := wrapping.NewWrappingInt32(seqno)
	es.Seqno = &isn
	return es
}

func (es *ExpectSegment) WithAckno(ackno wrapping.WrappingInt32) *ExpectSegment {
	es.Ackno = &ackno
	return es
}

func (es *ExpectSegment) WithAcknoU32(ackno uint32) *ExpectSegment {
	an := wrapping.NewWrappingInt32(ackno)
	es.Ackno = &an
	return es
}

func (es *ExpectSegment) WithWin(win uint16) *ExpectSegment {
	es.Win = &win
	return es
}

func (es *ExpectSegment) WithPayloadSize(size int) *ExpectSegment {
	es.PayloadSize = &size
	return es
}

func (es *ExpectSegment) WithData(data string) *ExpectSegment {
	es.Data = &data
	return es
}

func (es *ExpectSegment) segmentDescription() string {
	var parts []string

	if es.ACK != nil {
		if *es.ACK {
			parts = append(parts, "A=1")
		} else {
			parts = append(parts, "A=0")
		}
	}
	if es.RST != nil {
		if *es.RST {
			parts = append(parts, "R=1")
		} else {
			parts = append(parts, "R=0")
		}
	}
	if es.SYN != nil {
		if *es.SYN {
			parts = append(parts, "S=1")
		} else {
			parts = append(parts, "S=0")
		}
	}
	if es.FIN != nil {
		if *es.FIN {
			parts = append(parts, "F=1")
		} else {
			parts = append(parts, "F=0")
		}
	}
	if es.Ackno != nil {
		parts = append(parts, fmt.Sprintf("ackno=%d", es.Ackno.RawValue()))
	}
	if es.Win != nil {
		parts = append(parts, fmt.Sprintf("win=%d", *es.Win))
	}
	if es.Seqno != nil {
		parts = append(parts, fmt.Sprintf("seqno=%d", es.Seqno.RawValue()))
	}
	if es.PayloadSize != nil {
		parts = append(parts, fmt.Sprintf("payload_size=%d", *es.PayloadSize))
	}
	if es.Data != nil {
		dataStr := *es.Data
		if len(dataStr) > 16 {
			dataStr = dataStr[:16] + "..."
		}
		// Escape non-printable characters
		var escaped strings.Builder
		for _, ch := range dataStr {
			if unicode.IsPrint(ch) {
				escaped.WriteRune(ch)
			} else {
				escaped.WriteString(fmt.Sprintf("<%d>", ch))
			}
		}
		parts = append(parts, fmt.Sprintf("\"%s\"", escaped.String()))
	}

	return "(" + strings.Join(parts, ",") + ",...)"
}

func (es *ExpectSegment) Description() string {
	return "expect segment sent with " + es.segmentDescription()
}

func (es *ExpectSegment) Execute(t *testing.T, s *TCPSender, segments *[]*tcp.TCPSegment) {
	t.Helper()

	if len(*segments) == 0 {
		t.Errorf("The Sender should have produced a segment that existed, but it did not")
		return
	}

	seg := (*segments)[0]
	*segments = (*segments)[1:] // Pop the first segment

	hdr := seg.Header()

	if es.ACK != nil && hdr.ACK != *es.ACK {
		t.Errorf("The Sender produced a segment with `ack = %v`, but ack was expected to be `%v`",
			hdr.ACK, *es.ACK)
	}
	if es.RST != nil && hdr.RST != *es.RST {
		t.Errorf("The Sender produced a segment with `rst = %v`, but rst was expected to be `%v`",
			hdr.RST, *es.RST)
	}
	if es.SYN != nil && hdr.SYN != *es.SYN {
		t.Errorf("The Sender produced a segment with `syn = %v`, but syn was expected to be `%v`",
			hdr.SYN, *es.SYN)
	}
	if es.FIN != nil && hdr.FIN != *es.FIN {
		t.Errorf("The Sender produced a segment with `fin = %v`, but fin was expected to be `%v`",
			hdr.FIN, *es.FIN)
	}
	if es.Seqno != nil && !hdr.Seqno.Equal(*es.Seqno) {
		t.Errorf("The Sender produced a segment with `seqno = %d`, but seqno was expected to be `%d`",
			hdr.Seqno.RawValue(), es.Seqno.RawValue())
	}
	if es.Ackno != nil && !hdr.Ackno.Equal(*es.Ackno) {
		t.Errorf("The Sender produced a segment with `ackno = %d`, but ackno was expected to be `%d`",
			hdr.Ackno.RawValue(), es.Ackno.RawValue())
	}
	if es.Win != nil && hdr.Win != *es.Win {
		t.Errorf("The Sender produced a segment with `win = %d`, but win was expected to be `%d`",
			hdr.Win, *es.Win)
	}
	if es.PayloadSize != nil && len(seg.Payload()) != *es.PayloadSize {
		t.Errorf("The Sender produced a segment with `payload_size = %d`, but payload_size was expected to be `%d`",
			len(seg.Payload()), *es.PayloadSize)
	}
	if len(seg.Payload()) > tcp.NewTCPConfig().MaxPayloadSize {
		t.Errorf("packet has length (%d) greater than the maximum", len(seg.Payload()))
	}
	if es.Data != nil && string(seg.Payload()) != *es.Data {
		t.Errorf("payloads differ. expected \"%s\" but found \"%s\"",
			*es.Data, string(seg.Payload()))
	}
}

// ============================================================================
// ACTIONS - Modify the TCPSender state
// ============================================================================

// WriteBytes writes data to the sender's stream
type WriteBytes struct {
	Data     string
	EndInput bool
}

func (wb *WriteBytes) WithEndInput(endInput bool) *WriteBytes {
	wb.EndInput = endInput
	return wb
}

func (wb *WriteBytes) Description() string {
	desc := fmt.Sprintf("write bytes: \"%s", wb.Data)
	if len(wb.Data) > 16 {
		desc = fmt.Sprintf("write bytes: \"%s...", wb.Data[:16])
	}
	desc += "\""
	if wb.EndInput {
		desc += " + EOF"
	}
	return desc
}

func (wb *WriteBytes) Execute(t *testing.T, s *TCPSender, segments *[]*tcp.TCPSegment) {
	t.Helper()
	s.StreamIn().Write([]byte(wb.Data))
	if wb.EndInput {
		s.StreamIn().EndInput()
	}
	s.FillWindow()
}

// Tick advances time
type Tick struct {
	MS              uint64
	MaxRetxExceeded *bool
}

func (tk *Tick) WithMaxRetxExceeded(exceeded bool) *Tick {
	tk.MaxRetxExceeded = &exceeded
	return tk
}

func (tk *Tick) Description() string {
	desc := fmt.Sprintf("%d ms pass", tk.MS)
	if tk.MaxRetxExceeded != nil {
		desc += fmt.Sprintf(" with max_retx_exceeded = %v", *tk.MaxRetxExceeded)
	}
	return desc
}

func (tk *Tick) Execute(t *testing.T, s *TCPSender, segments *[]*tcp.TCPSegment) {
	t.Helper()
	s.Tick(tk.MS)

	if tk.MaxRetxExceeded != nil {
		maxRetxAttempts := uint(tcp.NewTCPConfig().MaxRetxAttempts)
		actualExceeded := s.ConsecutiveRetransmissions() > maxRetxAttempts
		if actualExceeded != *tk.MaxRetxExceeded {
			expected := "less than or equal to"
			if *tk.MaxRetxExceeded {
				expected = "greater than"
			}
			t.Errorf("after %dms passed the TCP Sender reported\n\tconsecutive_retransmissions = %d\nbut it should have been\n\t%s %d",
				tk.MS, s.ConsecutiveRetransmissions(), expected, maxRetxAttempts)
		}
	}
}

// AckReceived simulates receiving an acknowledgment
type AckReceived struct {
	Ackno wrapping.WrappingInt32
	Win   *uint16
}

func (ar *AckReceived) WithWin(win uint16) *AckReceived {
	ar.Win = &win
	return ar
}

func (ar *AckReceived) Description() string {
	win := DefaultTestWindow
	if ar.Win != nil {
		win = int(*ar.Win)
	}
	return fmt.Sprintf("ack %d winsize %d", ar.Ackno.RawValue(), win)
}

func (ar *AckReceived) Execute(t *testing.T, s *TCPSender, segments *[]*tcp.TCPSegment) {
	t.Helper()
	win := uint16(DefaultTestWindow)
	if ar.Win != nil {
		win = *ar.Win
	}
	s.AckReceived(ar.Ackno, win)
	s.FillWindow()
}

// Close closes the sender's stream
type Close struct{}

func (c *Close) Description() string {
	return "close"
}

func (c *Close) Execute(t *testing.T, s *TCPSender, segments *[]*tcp.TCPSegment) {
	t.Helper()
	s.StreamIn().EndInput()
	s.FillWindow()
}

// ============================================================================
// State Summary Helper
// ============================================================================

// getStateSummary returns a state summary for the TCPSender
// This function strictly follows the C++ implementation in tcp_state.cc:17-33
func getStateSummary(s *TCPSender) string {
	// 1. Check if stream has an error
	if s.stream.Error() != nil {
		return tcp.TCPSenderStateSummaryError
	}

	// 2. Check if no SYN sent (CLOSED state)
	if s.nextSeqno == 0 {
		return tcp.TCPSenderStateSummaryClosed
	}

	// 3. Check if SYN sent but not acknowledged (SYN_SENT state)
	// In C++: next_seqno_absolute() == bytes_in_flight()
	// This condition is true when everything sent is still in flight (SYN not ACKed)
	if s.nextSeqno == uint64(s.BytesInFlight()) {
		return tcp.TCPSenderStateSummarySynSent
	}

	// 4. Check if stream input has not ended (SYN_ACKED state)
	if !s.stream.InputEnded() {
		return tcp.TCPSenderStateSummarySynAcked
	}

	// 5. Check if FIN not sent yet (SYN_ACKED state)
	// In C++: next_seqno_absolute() < stream_in().bytes_written() + 2
	// The +2 accounts for SYN (1) and FIN (1)
	if s.nextSeqno < s.stream.BytesWritten()+2 {
		return tcp.TCPSenderStateSummarySynAcked
	}

	// 6. Check if FIN sent but not acknowledged (FIN_SENT state)
	if s.BytesInFlight() > 0 {
		return tcp.TCPSenderStateSummaryFinSent
	}

	// 7. FIN acknowledged (FIN_ACKED state)
	return tcp.TCPSenderStateSummaryFinAcked
}
