package receiver

import (
	"fmt"
	"strings"
	"testing"

	"sponge-go/tcp"
	"sponge-go/wrapping"
)

// TestStep represents a test action or expectation
type TestStep interface {
	Description() string
	Execute(t *testing.T, r *TCPReceiver)
}

// Harness manages test execution and provides detailed failure reporting
type Harness struct {
	t             *testing.T
	name          string
	r             *TCPReceiver
	stepsExecuted []string
}

// NewHarness creates a new test harness with a TCPReceiver of given capacity
func NewHarness(t *testing.T, testName string, capacity int) *Harness {
	t.Helper()
	h := &Harness{
		t:             t,
		name:          testName,
		r:             NewTCPReceiver(capacity),
		stepsExecuted: []string{fmt.Sprintf("Initialized with (capacity=%d)", capacity)},
	}
	return h
}

// Execute runs a test step and records the execution history
func (h *Harness) Execute(step TestStep) {
	h.t.Helper()

	// Execute the step
	step.Execute(h.t, h.r)

	// If test failed, print execution history and fail
	if h.t.Failed() {
		h.printFailureHistory(step)
		h.t.FailNow()
	}

	// Record successful execution
	h.stepsExecuted = append(h.stepsExecuted, step.Description())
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
// ACTIONS - Modify the TCPReceiver state
// ============================================================================

// SegmentArrives represents a segment arriving at the receiver
type SegmentArrives struct {
	ACK    bool
	RST    bool
	SYN    bool
	FIN    bool
	Seqno  wrapping.WrappingInt32
	Ackno  wrapping.WrappingInt32
	Win    uint16
	Data   string
	Result *SegmentResult
}

type SegmentResult string

const (
	SegmentResultOK     SegmentResult = "OK"
	SegmentResultNotSYN SegmentResult = "NOT_SYN"
)

func (sa *SegmentArrives) WithACK(ackno wrapping.WrappingInt32) *SegmentArrives {
	sa.ACK = true
	sa.Ackno = ackno
	return sa
}

func (sa *SegmentArrives) WithRST() *SegmentArrives {
	sa.RST = true
	return sa
}

func (sa *SegmentArrives) WithSYN() *SegmentArrives {
	sa.SYN = true
	return sa
}

func (sa *SegmentArrives) WithFIN() *SegmentArrives {
	sa.FIN = true
	return sa
}

func (sa *SegmentArrives) WithSeqno(seqno wrapping.WrappingInt32) *SegmentArrives {
	sa.Seqno = seqno
	return sa
}

func (sa *SegmentArrives) WithSeqnoU32(seqno uint32) *SegmentArrives {
	sa.Seqno = wrapping.NewWrappingInt32(seqno)
	return sa
}

func (sa *SegmentArrives) WithWin(win uint16) *SegmentArrives {
	sa.Win = win
	return sa
}

func (sa *SegmentArrives) WithData(data string) *SegmentArrives {
	sa.Data = data
	return sa
}

func (sa *SegmentArrives) WithResult(result SegmentResult) *SegmentArrives {
	sa.Result = &result
	return sa
}

func (sa *SegmentArrives) Description() string {
	seg := sa.buildSegment()
	desc := fmt.Sprintf("segment arrives %s", seg.Header().Summary())
	if len(sa.Data) > 0 {
		desc += fmt.Sprintf(" with data \"%s\"", sa.Data)
	}
	return desc
}

func (sa *SegmentArrives) buildSegment() *tcp.TCPSegment {
	seg := tcp.NewTCPSegment()
	seg.SetPayloadString(sa.Data)
	seg.Header().ACK = sa.ACK
	seg.Header().FIN = sa.FIN
	seg.Header().SYN = sa.SYN
	seg.Header().RST = sa.RST
	seg.Header().Ackno = sa.Ackno
	seg.Header().Seqno = sa.Seqno
	seg.Header().Win = sa.Win
	return seg
}

func (sa *SegmentArrives) Execute(t *testing.T, r *TCPReceiver) {
	t.Helper()
	seg := sa.buildSegment()

	r.SegmentReceived(seg)

	// Check result if expected
	if sa.Result != nil {
		var actualResult SegmentResult
		if _, ok := r.Ackno(); !ok {
			actualResult = SegmentResultNotSYN
		} else {
			actualResult = SegmentResultOK
		}

		if actualResult != *sa.Result {
			t.Errorf("TCPReceiver::SegmentReceived() resulted in %s, but expected %s",
				actualResult, *sa.Result)
		}
	}
}

// ============================================================================
// EXPECTATIONS - Verify TCPReceiver state
// ============================================================================

// ExpectAckno verifies the ackno value
type ExpectAckno struct {
	Expected *wrapping.WrappingInt32
}

func (ea *ExpectAckno) Description() string {
	if ea.Expected != nil {
		return fmt.Sprintf("expect ackno %d", ea.Expected.RawValue())
	}
	return "expect no ackno available"
}

func (ea *ExpectAckno) Execute(t *testing.T, r *TCPReceiver) {
	t.Helper()
	actual, actualOk := r.Ackno()
	expectedOk := ea.Expected != nil

	if actualOk != expectedOk {
		actualStr := "none"
		if actualOk {
			actualStr = fmt.Sprintf("%d", actual.RawValue())
		}
		expectedStr := "none"
		if ea.Expected != nil {
			expectedStr = fmt.Sprintf("%d", ea.Expected.RawValue())
		}
		t.Errorf("The TCPReceiver reported ackno `%s`, but it was expected to be `%s`",
			actualStr, expectedStr)
		return
	}

	if actualOk && !actual.Equal(*ea.Expected) {
		t.Errorf("The TCPReceiver reported ackno `%d`, but it was expected to be `%d`",
			actual.RawValue(), ea.Expected.RawValue())
	}
}

// ExpectWindow verifies the window size
type ExpectWindow struct {
	Expected int
}

func (ew *ExpectWindow) Description() string {
	return fmt.Sprintf("expect window %d", ew.Expected)
}

func (ew *ExpectWindow) Execute(t *testing.T, r *TCPReceiver) {
	t.Helper()
	actual := r.WindowSize()
	if actual != ew.Expected {
		t.Errorf("The TCPReceiver reported window `%d`, but it was expected to be `%d`",
			actual, ew.Expected)
	}
}

// ExpectUnassembledBytes verifies unassembled bytes count
type ExpectUnassembledBytes struct {
	Expected int
}

func (eub *ExpectUnassembledBytes) Description() string {
	return fmt.Sprintf("expect %d unassembled bytes", eub.Expected)
}

func (eub *ExpectUnassembledBytes) Execute(t *testing.T, r *TCPReceiver) {
	t.Helper()
	actual := r.UnassembledBytes()
	if actual != eub.Expected {
		t.Errorf("The TCPReceiver reported `%d` unassembled bytes, but there was expected to be `%d` unassembled bytes",
			actual, eub.Expected)
	}
}

// ExpectTotalAssembledBytes verifies total assembled bytes
type ExpectTotalAssembledBytes struct {
	Expected uint64
}

func (etab *ExpectTotalAssembledBytes) Description() string {
	return fmt.Sprintf("expect %d assembled bytes, in total", etab.Expected)
}

func (etab *ExpectTotalAssembledBytes) Execute(t *testing.T, r *TCPReceiver) {
	t.Helper()
	actual := r.StreamOut().StreamOut().BytesWritten()
	if actual != etab.Expected {
		t.Errorf("The TCPReceiver stream reported `%d` bytes written, but there was expected to be `%d` bytes written (in total)",
			actual, etab.Expected)
	}
}

// ExpectBytes verifies bytes available in the stream
type ExpectBytes struct {
	Expected string
}

func (eb *ExpectBytes) Description() string {
	return fmt.Sprintf("expect bytes available: \"%s\"", eb.Expected)
}

func (eb *ExpectBytes) Execute(t *testing.T, r *TCPReceiver) {
	t.Helper()
	stream := r.StreamOut().StreamOut()
	if stream.BufferSize() != len(eb.Expected) {
		t.Errorf("The TCPReceiver reported `%d` bytes available, but there were expected to be `%d` bytes available",
			stream.BufferSize(), len(eb.Expected))
		return
	}

	data := make([]byte, len(eb.Expected))
	n, _ := stream.Read(data)
	actual := string(data[:n])

	if actual != eb.Expected {
		t.Errorf("the TCPReceiver assembled \"%s\", but was expected to assemble \"%s\"",
			actual, eb.Expected)
	}
}

// ExpectState verifies the TCPReceiver state
type ExpectState struct {
	Expected string
}

func (es *ExpectState) Description() string {
	return fmt.Sprintf("expect state `%s`", es.Expected)
}

func (es *ExpectState) Execute(t *testing.T, r *TCPReceiver) {
	t.Helper()
	// For now, we'll implement a simple state determination
	// A full implementation would require tracking more state
	actual := getStateSummary(r)
	if actual != es.Expected {
		t.Errorf("The TCPReceiver was in state `%s`, but it was expected to be in state `%s`",
			actual, es.Expected)
	}
}

// getStateSummary returns a state summary for the TCPReceiver
// C++ logic from tcp_state.cc:
//   - ERROR if stream has error
//   - LISTEN if no ackno
//   - FIN_RECV if input ended
//   - SYN_RECV otherwise
func getStateSummary(r *TCPReceiver) string {
	// Check for errors first (not implemented yet)
	// TODO: if r.StreamOut().StreamOut().Error() { return tcp.TCPReceiverStateSummaryError }

	if _, ok := r.Ackno(); !ok {
		return tcp.TCPReceiverStateSummaryListen
	}
	if r.StreamOut().StreamOut().InputEnded() {
		return tcp.TCPReceiverStateSummaryFinRecv
	}
	return tcp.TCPReceiverStateSummarySynRecv
}

// ExpectEof verifies EOF state
type ExpectEof struct{}

func (ee *ExpectEof) Description() string {
	return "expect receiver.stream_out().eof() == true"
}

func (ee *ExpectEof) Execute(t *testing.T, r *TCPReceiver) {
	t.Helper()
	if !r.StreamOut().StreamOut().Eof() {
		t.Errorf("The TCPReceiver stream reported eof() == false, but was expected to be true")
	}
}

// ExpectInputNotEnded verifies input not ended state
type ExpectInputNotEnded struct{}

func (eine *ExpectInputNotEnded) Description() string {
	return "expect receiver.stream_out().input_ended() == false"
}

func (eine *ExpectInputNotEnded) Execute(t *testing.T, r *TCPReceiver) {
	t.Helper()
	if r.StreamOut().StreamOut().InputEnded() {
		t.Errorf("The TCPReceiver stream reported input_ended() == true, but was expected to be false")
	}
}
