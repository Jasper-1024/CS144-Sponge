package reassembler

import "testing"

// TestStreamReassemblerSingle tests single segment operations
// C++ Original: tests/fsm_stream_reassembler_single.cc
func TestStreamReassemblerSingle(t *testing.T) {
	// Test 1: Empty reassembler
	t.Run("empty", func(t *testing.T) {
		h := NewHarness(t, "empty", 65000)

		h.Execute(&BytesAssembled{Expected: 0})
		h.Execute(&BytesAvailable{Expected: ""})
		h.Execute(&NotAtEof{})
	})

	// Test 2: Single byte "a" at index 0
	t.Run("single-byte-a", func(t *testing.T) {
		h := NewHarness(t, "single-byte-a", 65000)

		h.Execute(&SubmitSegment{Data: "a", Index: 0})

		h.Execute(&BytesAssembled{Expected: 1})
		h.Execute(&BytesAvailable{Expected: "a"})
		h.Execute(&NotAtEof{})
	})

	// Test 3: Single byte "a" with EOF
	t.Run("single-byte-a-eof", func(t *testing.T) {
		h := NewHarness(t, "single-byte-a-eof", 65000)

		h.Execute(&SubmitSegment{Data: "a", Index: 0, Eof: true})

		h.Execute(&BytesAssembled{Expected: 1})
		h.Execute(&BytesAvailable{Expected: "a"})
		h.Execute(&AtEof{})
	})

	// Test 4: Empty string with EOF
	t.Run("empty-eof", func(t *testing.T) {
		h := NewHarness(t, "empty-eof", 65000)

		h.Execute(&SubmitSegment{Data: "", Index: 0, Eof: true})

		h.Execute(&BytesAssembled{Expected: 0})
		h.Execute(&BytesAvailable{Expected: ""})
		h.Execute(&AtEof{})
	})

	// Test 5: Single byte "b" with EOF
	t.Run("single-byte-b-eof", func(t *testing.T) {
		h := NewHarness(t, "single-byte-b-eof", 65000)

		h.Execute(&SubmitSegment{Data: "b", Index: 0, Eof: true})

		h.Execute(&BytesAssembled{Expected: 1})
		h.Execute(&BytesAvailable{Expected: "b"})
		h.Execute(&AtEof{})
	})

	// Test 6: Empty string without EOF
	t.Run("empty-no-eof", func(t *testing.T) {
		h := NewHarness(t, "empty-no-eof", 65000)

		h.Execute(&SubmitSegment{Data: "", Index: 0})

		h.Execute(&BytesAssembled{Expected: 0})
		h.Execute(&BytesAvailable{Expected: ""})
		h.Execute(&NotAtEof{})
	})

	// Test 7: Full capacity string
	t.Run("full-capacity", func(t *testing.T) {
		h := NewHarness(t, "full-capacity", 8)

		h.Execute(&SubmitSegment{Data: "abcdefgh", Index: 0})

		h.Execute(&BytesAssembled{Expected: 8})
		h.Execute(&BytesAvailable{Expected: "abcdefgh"})
		h.Execute(&NotAtEof{})
	})

	// Test 8: Full capacity string with EOF
	t.Run("full-capacity-eof", func(t *testing.T) {
		h := NewHarness(t, "full-capacity-eof", 8)

		h.Execute(&SubmitSegment{Data: "abcdefgh", Index: 0, Eof: true})

		h.Execute(&BytesAssembled{Expected: 8})
		h.Execute(&BytesAvailable{Expected: "abcdefgh"})
		h.Execute(&AtEof{})
	})

	// Test 9: Two overlapping segments
	t.Run("two-overlapping", func(t *testing.T) {
		h := NewHarness(t, "two-overlapping", 8)

		h.Execute(&SubmitSegment{Data: "abc", Index: 0})
		h.Execute(&BytesAssembled{Expected: 3})

		h.Execute(&SubmitSegment{Data: "bcdefgh", Index: 1, Eof: true})

		h.Execute(&BytesAssembled{Expected: 8})
		h.Execute(&BytesAvailable{Expected: "abcdefgh"})
		h.Execute(&AtEof{})
	})

	// Test 10: Three segments with a hole
	t.Run("three-segments-hole", func(t *testing.T) {
		h := NewHarness(t, "three-segments-hole", 8)

		h.Execute(&SubmitSegment{Data: "abc", Index: 0})
		h.Execute(&BytesAssembled{Expected: 3})
		h.Execute(&NotAtEof{})

		h.Execute(&SubmitSegment{Data: "ghX", Index: 6, Eof: true})
		h.Execute(&BytesAssembled{Expected: 3})
		h.Execute(&NotAtEof{})

		h.Execute(&SubmitSegment{Data: "cdefg", Index: 2})
		h.Execute(&BytesAssembled{Expected: 8})
		h.Execute(&BytesAvailable{Expected: "abcdefgh"})
		h.Execute(&NotAtEof{})
	})

	// Test 11: Empty segment handling (credit: Bill Lin 2020)
	t.Run("empty-segment-ignore", func(t *testing.T) {
		h := NewHarness(t, "empty-segment-ignore", 8)

		h.Execute(&SubmitSegment{Data: "abc", Index: 0})
		h.Execute(&BytesAssembled{Expected: 3})
		h.Execute(&NotAtEof{})

		// Stream reassembler should ignore empty segments
		h.Execute(&SubmitSegment{Data: "", Index: 6})
		h.Execute(&BytesAssembled{Expected: 3})
		h.Execute(&NotAtEof{})

		h.Execute(&SubmitSegment{Data: "de", Index: 3, Eof: true})
		h.Execute(&BytesAssembled{Expected: 5})
		h.Execute(&BytesAvailable{Expected: "abcde"})
		h.Execute(&AtEof{})
	})
}
