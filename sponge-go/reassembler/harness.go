package reassembler

import (
	"fmt"
	"strings"
	"testing"
)

// TestStep represents a test action or expectation
type TestStep interface {
	Description() string
	Execute(t *testing.T, r *StreamReassembler)
}

// Harness manages test execution and provides detailed failure reporting
type Harness struct {
	t             *testing.T
	name          string
	r             *StreamReassembler
	stepsExecuted []string
}

// NewHarness creates a new test harness with a StreamReassembler of given capacity
func NewHarness(t *testing.T, testName string, capacity int) *Harness {
	t.Helper()
	h := &Harness{
		t:             t,
		name:          testName,
		r:             NewStreamReassembler(capacity),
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
// ACTIONS - Modify the StreamReassembler state
// ============================================================================

// SubmitSegment action submits a substring to the reassembler
type SubmitSegment struct {
	Data  string
	Index uint64
	Eof   bool
}

func (s *SubmitSegment) Description() string {
	return fmt.Sprintf("substring submitted with data \"%s\", index `%d`, eof `%v`", s.Data, s.Index, s.Eof)
}

func (s *SubmitSegment) Execute(t *testing.T, r *StreamReassembler) {
	t.Helper()
	r.PushSubstring([]byte(s.Data), s.Index, s.Eof)
}

// WithEof adds an EOF flag to the segment
func (s *SubmitSegment) WithEof(eof bool) *SubmitSegment {
	s.Eof = eof
	return s
}

// ============================================================================
// EXPECTATIONS - Verify StreamReassembler state
// ============================================================================

// BytesAvailable expectation verifies the bytes available in the output stream
type BytesAvailable struct {
	Expected string
}

func (ba *BytesAvailable) Description() string {
	return fmt.Sprintf("stream_out().buffer_size() returned %d, and stream_out().read(%d) returned the string \"%s\"",
		len(ba.Expected), len(ba.Expected), ba.Expected)
}

func (ba *BytesAvailable) Execute(t *testing.T, r *StreamReassembler) {
	t.Helper()
	bs := r.StreamOut()
	if bs.BufferSize() != len(ba.Expected) {
		t.Errorf("The reassembler was expected to have `%d` bytes available, but there were `%d`",
			len(ba.Expected), bs.BufferSize())
		return
	}

	data := make([]byte, len(ba.Expected))
	n, _ := bs.Read(data)
	actual := string(data[:n])

	if actual != ba.Expected {
		t.Errorf("The reassembler was expected to have bytes \"%s\", but there were \"%s\"",
			ba.Expected, actual)
	}
}

// BytesAssembled expectation verifies total bytes assembled
type BytesAssembled struct {
	Expected uint64
}

func (ba *BytesAssembled) Description() string {
	return fmt.Sprintf("net bytes assembled = %d", ba.Expected)
}

func (ba *BytesAssembled) Execute(t *testing.T, r *StreamReassembler) {
	t.Helper()
	actual := r.StreamOut().BytesWritten()
	if actual != ba.Expected {
		t.Errorf("The reassembler was expected to have `%d` total bytes assembled, but there were `%d`",
			ba.Expected, actual)
	}
}

// UnassembledBytes expectation verifies bytes not yet assembled
type UnassembledBytes struct {
	Expected int
}

func (ub *UnassembledBytes) Description() string {
	return fmt.Sprintf("bytes not assembled = %d", ub.Expected)
}

func (ub *UnassembledBytes) Execute(t *testing.T, r *StreamReassembler) {
	t.Helper()
	actual := r.UnassembledBytes()
	if actual != ub.Expected {
		t.Errorf("The reassembler was expected to have `%d` bytes not assembled, but there were `%d`",
			ub.Expected, actual)
	}
}

// AtEof expectation verifies the reassembler is at EOF
type AtEof struct{}

func (ae *AtEof) Description() string {
	return "at EOF"
}

func (ae *AtEof) Execute(t *testing.T, r *StreamReassembler) {
	t.Helper()
	if !r.StreamOut().Eof() {
		t.Errorf("The reassembler was expected to be at EOF, but was not")
	}
}

// NotAtEof expectation verifies the reassembler is not at EOF
type NotAtEof struct{}

func (nae *NotAtEof) Description() string {
	return "not at EOF"
}

func (nae *NotAtEof) Execute(t *testing.T, r *StreamReassembler) {
	t.Helper()
	if r.StreamOut().Eof() {
		t.Errorf("The reassembler was expected to **not** be at EOF, but was")
	}
}
