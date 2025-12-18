package reassembler

import "testing"

// TestStreamReassemblerOverlapping tests overlapping segment handling
// C++ Original: tests/fsm_stream_reassembler_overlapping.cc
func TestStreamReassemblerOverlapping(t *testing.T) {
	// Test 1: Overlapping assembled (unread) section
	t.Run("overlap-assembled-unread", func(t *testing.T) {
		const cap = 1000
		h := NewHarness(t, "overlap-assembled-unread", cap)

		h.Execute(&SubmitSegment{Data: "a", Index: 0})
		h.Execute(&SubmitSegment{Data: "ab", Index: 0})

		h.Execute(&BytesAssembled{Expected: 2})
		h.Execute(&BytesAvailable{Expected: "ab"})
	})

	// Test 2: Overlapping assembled (read) section
	t.Run("overlap-assembled-read", func(t *testing.T) {
		const cap = 1000
		h := NewHarness(t, "overlap-assembled-read", cap)

		h.Execute(&SubmitSegment{Data: "a", Index: 0})
		h.Execute(&BytesAvailable{Expected: "a"})

		h.Execute(&SubmitSegment{Data: "ab", Index: 0})
		h.Execute(&BytesAvailable{Expected: "b"})
		h.Execute(&BytesAssembled{Expected: 2})
	})

	// Test 3: Overlapping unassembled section, resulting in assembly
	t.Run("overlap-unassembled-assembly", func(t *testing.T) {
		const cap = 1000
		h := NewHarness(t, "overlap-unassembled-assembly", cap)

		h.Execute(&SubmitSegment{Data: "b", Index: 1})
		h.Execute(&BytesAvailable{Expected: ""})

		h.Execute(&SubmitSegment{Data: "ab", Index: 0})
		h.Execute(&BytesAvailable{Expected: "ab"})
		h.Execute(&UnassembledBytes{Expected: 0})
		h.Execute(&BytesAssembled{Expected: 2})
	})

	// Test 4: Overlapping unassembled section, not resulting in assembly
	t.Run("overlap-unassembled-no-assembly-1", func(t *testing.T) {
		const cap = 1000
		h := NewHarness(t, "overlap-unassembled-no-assembly-1", cap)

		h.Execute(&SubmitSegment{Data: "b", Index: 1})
		h.Execute(&BytesAvailable{Expected: ""})

		h.Execute(&SubmitSegment{Data: "bc", Index: 1})
		h.Execute(&BytesAvailable{Expected: ""})
		h.Execute(&UnassembledBytes{Expected: 2})
		h.Execute(&BytesAssembled{Expected: 0})
	})

	// Test 5: Overlapping unassembled section, not resulting in assembly
	t.Run("overlap-unassembled-no-assembly-2", func(t *testing.T) {
		const cap = 1000
		h := NewHarness(t, "overlap-unassembled-no-assembly-2", cap)

		h.Execute(&SubmitSegment{Data: "c", Index: 2})
		h.Execute(&BytesAvailable{Expected: ""})

		h.Execute(&SubmitSegment{Data: "bcd", Index: 1})
		h.Execute(&BytesAvailable{Expected: ""})
		h.Execute(&UnassembledBytes{Expected: 3})
		h.Execute(&BytesAssembled{Expected: 0})
	})

	// Test 6: Overlapping multiple unassembled sections
	t.Run("overlap-multiple-unassembled", func(t *testing.T) {
		const cap = 1000
		h := NewHarness(t, "overlap-multiple-unassembled", cap)

		h.Execute(&SubmitSegment{Data: "b", Index: 1})
		h.Execute(&SubmitSegment{Data: "d", Index: 3})
		h.Execute(&BytesAvailable{Expected: ""})

		h.Execute(&SubmitSegment{Data: "bcde", Index: 1})
		h.Execute(&BytesAvailable{Expected: ""})
		h.Execute(&BytesAssembled{Expected: 0})
		h.Execute(&UnassembledBytes{Expected: 4})
	})

	// Test 7: Submission over existing
	t.Run("submission-over-existing", func(t *testing.T) {
		const cap = 1000
		h := NewHarness(t, "submission-over-existing", cap)

		h.Execute(&SubmitSegment{Data: "c", Index: 2})
		h.Execute(&SubmitSegment{Data: "bcd", Index: 1})

		h.Execute(&BytesAvailable{Expected: ""})
		h.Execute(&BytesAssembled{Expected: 0})
		h.Execute(&UnassembledBytes{Expected: 3})

		h.Execute(&SubmitSegment{Data: "a", Index: 0})
		h.Execute(&BytesAvailable{Expected: "abcd"})
		h.Execute(&BytesAssembled{Expected: 4})
		h.Execute(&UnassembledBytes{Expected: 0})
	})

	// Test 8: Submission within existing
	t.Run("submission-within-existing", func(t *testing.T) {
		const cap = 1000
		h := NewHarness(t, "submission-within-existing", cap)

		h.Execute(&SubmitSegment{Data: "bcd", Index: 1})
		h.Execute(&SubmitSegment{Data: "c", Index: 2})

		h.Execute(&BytesAvailable{Expected: ""})
		h.Execute(&BytesAssembled{Expected: 0})
		h.Execute(&UnassembledBytes{Expected: 3})

		h.Execute(&SubmitSegment{Data: "a", Index: 0})
		h.Execute(&BytesAvailable{Expected: "abcd"})
		h.Execute(&BytesAssembled{Expected: 4})
		h.Execute(&UnassembledBytes{Expected: 0})
	})
}
