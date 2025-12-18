package bytestream

import (
	"fmt"
	"strings"
	"testing"
)

// TestStep represents a test action or expectation
type TestStep interface {
	Description() string
	Execute(t *testing.T, bs *ByteStream)
}

// Harness manages test execution and provides detailed failure reporting
type Harness struct {
	t             *testing.T
	name          string
	bs            *ByteStream
	stepsExecuted []string
}

// NewHarness creates a new test harness with a ByteStream of given capacity
func NewHarness(t *testing.T, testName string, capacity int) *Harness {
	t.Helper()
	h := &Harness{
		t:             t,
		name:          testName,
		bs:            NewByteStream(capacity),
		stepsExecuted: []string{fmt.Sprintf("Initialized with (capacity=%d)", capacity)},
	}
	return h
}

// Execute runs a test step and records the execution history
func (h *Harness) Execute(step TestStep) {
	h.t.Helper()

	// Execute the step
	step.Execute(h.t, h.bs)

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
// ACTIONS - Modify the ByteStream state
// ============================================================================

// Write action writes data to the ByteStream
type Write struct {
	Data          string
	ExpectedBytes *int // Optional: verify the number of bytes written
}

func (w *Write) Description() string {
	if w.ExpectedBytes != nil {
		return fmt.Sprintf("write \"%s\" (expect %d bytes written)", w.Data, *w.ExpectedBytes)
	}
	return fmt.Sprintf("write \"%s\"", w.Data)
}

func (w *Write) Execute(t *testing.T, bs *ByteStream) {
	t.Helper()
	n, _ := bs.Write([]byte(w.Data))
	if w.ExpectedBytes != nil && n != *w.ExpectedBytes {
		t.Errorf("write returned %d bytes, expected %d", n, *w.ExpectedBytes)
	}
}

// WithBytesWritten adds an expectation for the number of bytes written
func (w *Write) WithBytesWritten(n int) *Write {
	w.ExpectedBytes = &n
	return w
}

// Pop action removes bytes from the ByteStream output
type Pop struct {
	Len int
}

func (p *Pop) Description() string {
	return fmt.Sprintf("pop %d bytes", p.Len)
}

func (p *Pop) Execute(t *testing.T, bs *ByteStream) {
	t.Helper()
	if err := bs.Pop(p.Len); err != nil {
		t.Errorf("pop failed: %v", err)
	}
}

// EndInput action signals that input has ended
type EndInput struct{}

func (e *EndInput) Description() string {
	return "end input"
}

func (e *EndInput) Execute(t *testing.T, bs *ByteStream) {
	t.Helper()
	bs.EndInput()
}

// ============================================================================
// EXPECTATIONS - Verify ByteStream state
// ============================================================================

// InputEnded expectation verifies the input_ended state
type InputEnded struct {
	Expected bool
}

func (ie *InputEnded) Description() string {
	return fmt.Sprintf("expect input_ended = %v", ie.Expected)
}

func (ie *InputEnded) Execute(t *testing.T, bs *ByteStream) {
	t.Helper()
	actual := bs.InputEnded()
	if actual != ie.Expected {
		t.Errorf("input_ended: expected %v, got %v", ie.Expected, actual)
	}
}

// BufferEmpty expectation verifies the buffer_empty state
type BufferEmpty struct {
	Expected bool
}

func (be *BufferEmpty) Description() string {
	return fmt.Sprintf("expect buffer_empty = %v", be.Expected)
}

func (be *BufferEmpty) Execute(t *testing.T, bs *ByteStream) {
	t.Helper()
	actual := bs.BufferEmpty()
	if actual != be.Expected {
		t.Errorf("buffer_empty: expected %v, got %v", be.Expected, actual)
	}
}

// Eof expectation verifies the EOF state
type Eof struct {
	Expected bool
}

func (e *Eof) Description() string {
	return fmt.Sprintf("expect eof = %v", e.Expected)
}

func (e *Eof) Execute(t *testing.T, bs *ByteStream) {
	t.Helper()
	actual := bs.Eof()
	if actual != e.Expected {
		t.Errorf("eof: expected %v, got %v", e.Expected, actual)
	}
}

// BytesRead expectation verifies total bytes read
type BytesRead struct {
	Expected uint64
}

func (br *BytesRead) Description() string {
	return fmt.Sprintf("expect bytes_read = %d", br.Expected)
}

func (br *BytesRead) Execute(t *testing.T, bs *ByteStream) {
	t.Helper()
	actual := bs.BytesRead()
	if actual != br.Expected {
		t.Errorf("bytes_read: expected %d, got %d", br.Expected, actual)
	}
}

// BytesWritten expectation verifies total bytes written
type BytesWritten struct {
	Expected uint64
}

func (bw *BytesWritten) Description() string {
	return fmt.Sprintf("expect bytes_written = %d", bw.Expected)
}

func (bw *BytesWritten) Execute(t *testing.T, bs *ByteStream) {
	t.Helper()
	actual := bs.BytesWritten()
	if actual != bw.Expected {
		t.Errorf("bytes_written: expected %d, got %d", bw.Expected, actual)
	}
}

// RemainingCapacity expectation verifies remaining capacity
type RemainingCapacity struct {
	Expected int
}

func (rc *RemainingCapacity) Description() string {
	return fmt.Sprintf("expect remaining_capacity = %d", rc.Expected)
}

func (rc *RemainingCapacity) Execute(t *testing.T, bs *ByteStream) {
	t.Helper()
	actual := bs.RemainingCapacity()
	if actual != rc.Expected {
		t.Errorf("remaining_capacity: expected %d, got %d", rc.Expected, actual)
	}
}

// BufferSize expectation verifies current buffer size
type BufferSize struct {
	Expected int
}

func (bs *BufferSize) Description() string {
	return fmt.Sprintf("expect buffer_size = %d", bs.Expected)
}

func (bs *BufferSize) Execute(t *testing.T, byteStream *ByteStream) {
	t.Helper()
	actual := byteStream.BufferSize()
	if actual != bs.Expected {
		t.Errorf("buffer_size: expected %d, got %d", bs.Expected, actual)
	}
}

// Peek expectation verifies the data at the front of the stream
type Peek struct {
	Expected string
}

func (p *Peek) Description() string {
	return fmt.Sprintf("expect \"%s\" at front of stream", p.Expected)
}

func (p *Peek) Execute(t *testing.T, bs *ByteStream) {
	t.Helper()
	data, err := bs.Peek(len(p.Expected))
	if err != nil {
		t.Errorf("peek failed: %v", err)
		return
	}
	actual := string(data)
	if actual != p.Expected {
		t.Errorf("peek: expected \"%s\", got \"%s\"", p.Expected, actual)
	}
}

// Error expectation verifies the error state
type Error struct {
	Expected error
}

func (e *Error) Description() string {
	if e.Expected != nil {
		return fmt.Sprintf("expect error = %v", e.Expected)
	}
	return "expect no error"
}

func (e *Error) Execute(t *testing.T, bs *ByteStream) {
	t.Helper()
	actual := bs.Error()
	if e.Expected != actual {
		t.Errorf("error: expected %v, got %v", e.Expected, actual)
	}
}

// SetError action sets the error state
type SetError struct {
	Err error
}

func (se *SetError) Description() string {
	return fmt.Sprintf("set error to %v", se.Err)
}

func (se *SetError) Execute(t *testing.T, bs *ByteStream) {
	t.Helper()
	bs.SetError(se.Err)
}
