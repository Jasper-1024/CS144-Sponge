package reassembler

import (
	"math/rand"
	"testing"
)

// TestStreamReassemblerDup tests duplicate segment handling
// C++ Original: tests/fsm_stream_reassembler_dup.cc
func TestStreamReassemblerDup(t *testing.T) {
	// Test 1: Duplicate segment (already assembled)
	t.Run("duplicate-assembled", func(t *testing.T) {
		h := NewHarness(t, "duplicate-assembled", 65000)

		h.Execute(&SubmitSegment{Data: "abcd", Index: 0})
		h.Execute(&BytesAssembled{Expected: 4})
		h.Execute(&BytesAvailable{Expected: "abcd"})
		h.Execute(&NotAtEof{})

		h.Execute(&SubmitSegment{Data: "abcd", Index: 0})
		h.Execute(&BytesAssembled{Expected: 4})
		h.Execute(&BytesAvailable{Expected: ""})
		h.Execute(&NotAtEof{})
	})

	// Test 2: Duplicate segments at different positions
	t.Run("duplicate-multiple-positions", func(t *testing.T) {
		h := NewHarness(t, "duplicate-multiple-positions", 65000)

		h.Execute(&SubmitSegment{Data: "abcd", Index: 0})
		h.Execute(&BytesAssembled{Expected: 4})
		h.Execute(&BytesAvailable{Expected: "abcd"})
		h.Execute(&NotAtEof{})

		h.Execute(&SubmitSegment{Data: "abcd", Index: 4})
		h.Execute(&BytesAssembled{Expected: 8})
		h.Execute(&BytesAvailable{Expected: "abcd"})
		h.Execute(&NotAtEof{})

		h.Execute(&SubmitSegment{Data: "abcd", Index: 0})
		h.Execute(&BytesAssembled{Expected: 8})
		h.Execute(&BytesAvailable{Expected: ""})
		h.Execute(&NotAtEof{})

		h.Execute(&SubmitSegment{Data: "abcd", Index: 4})
		h.Execute(&BytesAssembled{Expected: 8})
		h.Execute(&BytesAvailable{Expected: ""})
		h.Execute(&NotAtEof{})
	})

	// Test 3: Many random duplicates of assembled data
	t.Run("many-random-duplicates", func(t *testing.T) {
		h := NewHarness(t, "many-random-duplicates", 65000)

		h.Execute(&SubmitSegment{Data: "abcdefgh", Index: 0})
		h.Execute(&BytesAssembled{Expected: 8})
		h.Execute(&BytesAvailable{Expected: "abcdefgh"})
		h.Execute(&NotAtEof{})

		data := "abcdefgh"

		for i := 0; i < 1000; i++ {
			startIdx := rand.Intn(9)
			endIdx := startIdx + rand.Intn(9-startIdx)

			h.Execute(&SubmitSegment{Data: data[startIdx:endIdx], Index: uint64(startIdx)})
			h.Execute(&BytesAssembled{Expected: 8})
			h.Execute(&BytesAvailable{Expected: ""})
			h.Execute(&NotAtEof{})
		}
	})

	// Test 4: Duplicate with extension
	t.Run("duplicate-with-extension", func(t *testing.T) {
		h := NewHarness(t, "duplicate-with-extension", 65000)

		h.Execute(&SubmitSegment{Data: "abcd", Index: 0})
		h.Execute(&BytesAssembled{Expected: 4})
		h.Execute(&BytesAvailable{Expected: "abcd"})
		h.Execute(&NotAtEof{})

		h.Execute(&SubmitSegment{Data: "abcdef", Index: 0})
		h.Execute(&BytesAssembled{Expected: 6})
		h.Execute(&BytesAvailable{Expected: "ef"})
		h.Execute(&NotAtEof{})
	})
}
