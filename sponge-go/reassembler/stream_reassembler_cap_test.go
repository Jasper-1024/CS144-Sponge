package reassembler

import "testing"

// TestStreamReassemblerCap tests capacity limits
// C++ Original: tests/fsm_stream_reassembler_cap.cc
func TestStreamReassemblerCap(t *testing.T) {
	// Test 1: Capacity limits with sequential writes
	t.Run("capacity-sequential", func(t *testing.T) {
		h := NewHarness(t, "capacity-sequential", 2)

		h.Execute(&SubmitSegment{Data: "ab", Index: 0})
		h.Execute(&BytesAssembled{Expected: 2})
		h.Execute(&BytesAvailable{Expected: "ab"})

		h.Execute(&SubmitSegment{Data: "cd", Index: 2})
		h.Execute(&BytesAssembled{Expected: 4})
		h.Execute(&BytesAvailable{Expected: "cd"})

		h.Execute(&SubmitSegment{Data: "ef", Index: 4})
		h.Execute(&BytesAssembled{Expected: 6})
		h.Execute(&BytesAvailable{Expected: "ef"})
	})

	// Test 2: Capacity limits with buffered writes
	t.Run("capacity-buffered", func(t *testing.T) {
		h := NewHarness(t, "capacity-buffered", 2)

		h.Execute(&SubmitSegment{Data: "ab", Index: 0})
		h.Execute(&BytesAssembled{Expected: 2})

		h.Execute(&SubmitSegment{Data: "cd", Index: 2})
		h.Execute(&BytesAssembled{Expected: 2})

		h.Execute(&BytesAvailable{Expected: "ab"})
		h.Execute(&BytesAssembled{Expected: 2})

		h.Execute(&SubmitSegment{Data: "cd", Index: 2})
		h.Execute(&BytesAssembled{Expected: 4})

		h.Execute(&BytesAvailable{Expected: "cd"})
	})

	// Test 3: Capacity limits with out-of-order segments
	t.Run("capacity-out-of-order", func(t *testing.T) {
		h := NewHarness(t, "capacity-out-of-order", 2)

		h.Execute(&SubmitSegment{Data: "bX", Index: 1})
		h.Execute(&BytesAssembled{Expected: 0})

		h.Execute(&SubmitSegment{Data: "a", Index: 0})
		h.Execute(&BytesAssembled{Expected: 2})

		h.Execute(&BytesAvailable{Expected: "ab"})
	})

	// Test 4: Capacity of 1
	t.Run("capacity-one", func(t *testing.T) {
		h := NewHarness(t, "capacity-one", 1)

		h.Execute(&SubmitSegment{Data: "ab", Index: 0})
		h.Execute(&BytesAssembled{Expected: 1})

		h.Execute(&SubmitSegment{Data: "ab", Index: 0})
		h.Execute(&BytesAssembled{Expected: 1})

		h.Execute(&BytesAvailable{Expected: "a"})
		h.Execute(&BytesAssembled{Expected: 1})

		h.Execute(&SubmitSegment{Data: "abc", Index: 0})
		h.Execute(&BytesAssembled{Expected: 2})

		h.Execute(&BytesAvailable{Expected: "b"})
		h.Execute(&BytesAssembled{Expected: 2})
	})

	// Test 5: Capacity with EOF handling
	t.Run("capacity-eof", func(t *testing.T) {
		h := NewHarness(t, "capacity-eof", 8)

		h.Execute(&SubmitSegment{Data: "a", Index: 0})
		h.Execute(&BytesAssembled{Expected: 1})
		h.Execute(&BytesAvailable{Expected: "a"})
		h.Execute(&NotAtEof{})

		h.Execute(&SubmitSegment{Data: "bc", Index: 1})
		h.Execute(&BytesAssembled{Expected: 3})
		h.Execute(&NotAtEof{})

		h.Execute(&SubmitSegment{Data: "ghi", Index: 6, Eof: true})
		h.Execute(&BytesAssembled{Expected: 3})
		h.Execute(&NotAtEof{})

		h.Execute(&SubmitSegment{Data: "cdefg", Index: 2})
		h.Execute(&BytesAssembled{Expected: 9})
		h.Execute(&BytesAvailable{Expected: "bcdefghi"})
		h.Execute(&AtEof{})
	})

	// Test 6: Many writes with capacity 3
	t.Run("capacity-three-many-writes", func(t *testing.T) {
		h := NewHarness(t, "capacity-three-many-writes", 3)
		for i := uint64(0); i < 99997; i += 3 {
			segment := string([]byte{byte(i), byte(i + 1), byte(i + 2), byte(i + 13), byte(i + 47), byte(i + 9)})
			h.Execute(&SubmitSegment{Data: segment, Index: i})
			h.Execute(&BytesAssembled{Expected: i + 3})
			h.Execute(&BytesAvailable{Expected: segment[:3]})
		}
	})
}
