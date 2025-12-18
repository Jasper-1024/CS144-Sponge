package reassembler

import "testing"

// TestStreamReassemblerHoles tests reassembly with holes/gaps
// C++ Original: tests/fsm_stream_reassembler_holes.cc
func TestStreamReassemblerHoles(t *testing.T) {
	// Test 1: Submit segment with hole at beginning
	t.Run("hole-at-beginning", func(t *testing.T) {
		h := NewHarness(t, "hole-at-beginning", 65000)

		h.Execute(&SubmitSegment{Data: "b", Index: 1})

		h.Execute(&BytesAssembled{Expected: 0})
		h.Execute(&BytesAvailable{Expected: ""})
		h.Execute(&NotAtEof{})
	})

	// Test 2: Fill the hole
	t.Run("fill-hole", func(t *testing.T) {
		h := NewHarness(t, "fill-hole", 65000)

		h.Execute(&SubmitSegment{Data: "b", Index: 1})
		h.Execute(&SubmitSegment{Data: "a", Index: 0})

		h.Execute(&BytesAssembled{Expected: 2})
		h.Execute(&BytesAvailable{Expected: "ab"})
		h.Execute(&NotAtEof{})
	})

	// Test 3: EOF with hole
	t.Run("eof-with-hole", func(t *testing.T) {
		h := NewHarness(t, "eof-with-hole", 65000)

		h.Execute(&SubmitSegment{Data: "b", Index: 1, Eof: true})

		h.Execute(&BytesAssembled{Expected: 0})
		h.Execute(&BytesAvailable{Expected: ""})
		h.Execute(&NotAtEof{})

		h.Execute(&SubmitSegment{Data: "a", Index: 0})

		h.Execute(&BytesAssembled{Expected: 2})
		h.Execute(&BytesAvailable{Expected: "ab"})
		h.Execute(&AtEof{})
	})

	// Test 4: Overlapping segments filling hole
	t.Run("overlap-fill-hole", func(t *testing.T) {
		h := NewHarness(t, "overlap-fill-hole", 65000)

		h.Execute(&SubmitSegment{Data: "b", Index: 1})
		h.Execute(&SubmitSegment{Data: "ab", Index: 0})

		h.Execute(&BytesAssembled{Expected: 2})
		h.Execute(&BytesAvailable{Expected: "ab"})
		h.Execute(&NotAtEof{})
	})

	// Test 5: Multiple holes
	t.Run("multiple-holes", func(t *testing.T) {
		h := NewHarness(t, "multiple-holes", 65000)

		h.Execute(&SubmitSegment{Data: "b", Index: 1})
		h.Execute(&BytesAssembled{Expected: 0})
		h.Execute(&BytesAvailable{Expected: ""})
		h.Execute(&NotAtEof{})

		h.Execute(&SubmitSegment{Data: "d", Index: 3})
		h.Execute(&BytesAssembled{Expected: 0})
		h.Execute(&BytesAvailable{Expected: ""})
		h.Execute(&NotAtEof{})

		h.Execute(&SubmitSegment{Data: "c", Index: 2})
		h.Execute(&BytesAssembled{Expected: 0})
		h.Execute(&BytesAvailable{Expected: ""})
		h.Execute(&NotAtEof{})

		h.Execute(&SubmitSegment{Data: "a", Index: 0})

		h.Execute(&BytesAssembled{Expected: 4})
		h.Execute(&BytesAvailable{Expected: "abcd"})
		h.Execute(&NotAtEof{})
	})

	// Test 6: Larger segment covering multiple holes
	t.Run("large-segment-covers-holes", func(t *testing.T) {
		h := NewHarness(t, "large-segment-covers-holes", 65000)

		h.Execute(&SubmitSegment{Data: "b", Index: 1})
		h.Execute(&BytesAssembled{Expected: 0})
		h.Execute(&BytesAvailable{Expected: ""})
		h.Execute(&NotAtEof{})

		h.Execute(&SubmitSegment{Data: "d", Index: 3})
		h.Execute(&BytesAssembled{Expected: 0})
		h.Execute(&BytesAvailable{Expected: ""})
		h.Execute(&NotAtEof{})

		h.Execute(&SubmitSegment{Data: "abc", Index: 0})

		h.Execute(&BytesAssembled{Expected: 4})
		h.Execute(&BytesAvailable{Expected: "abcd"})
		h.Execute(&NotAtEof{})
	})

	// Test 7: Multiple holes filled separately
	t.Run("multiple-holes-separate-fill", func(t *testing.T) {
		h := NewHarness(t, "multiple-holes-separate-fill", 65000)

		h.Execute(&SubmitSegment{Data: "b", Index: 1})
		h.Execute(&BytesAssembled{Expected: 0})
		h.Execute(&BytesAvailable{Expected: ""})
		h.Execute(&NotAtEof{})

		h.Execute(&SubmitSegment{Data: "d", Index: 3})
		h.Execute(&BytesAssembled{Expected: 0})
		h.Execute(&BytesAvailable{Expected: ""})
		h.Execute(&NotAtEof{})

		h.Execute(&SubmitSegment{Data: "a", Index: 0})
		h.Execute(&BytesAssembled{Expected: 2})
		h.Execute(&BytesAvailable{Expected: "ab"})
		h.Execute(&NotAtEof{})

		h.Execute(&SubmitSegment{Data: "c", Index: 2})
		h.Execute(&BytesAssembled{Expected: 4})
		h.Execute(&BytesAvailable{Expected: "cd"})
		h.Execute(&NotAtEof{})

		h.Execute(&SubmitSegment{Data: "", Index: 4, Eof: true})
		h.Execute(&BytesAssembled{Expected: 4})
		h.Execute(&BytesAvailable{Expected: ""})
		h.Execute(&AtEof{})
	})
}
