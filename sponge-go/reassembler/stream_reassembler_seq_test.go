package reassembler

import (
	"strings"
	"testing"
)

// TestStreamReassemblerSeq tests sequential segment submissions
// C++ Original: tests/fsm_stream_reassembler_seq.cc
func TestStreamReassemblerSeq(t *testing.T) {
	// Test 1: Two sequential segments
	t.Run("two-sequential", func(t *testing.T) {
		h := NewHarness(t, "two-sequential", 65000)

		h.Execute(&SubmitSegment{Data: "abcd", Index: 0})
		h.Execute(&BytesAssembled{Expected: 4})
		h.Execute(&BytesAvailable{Expected: "abcd"})
		h.Execute(&NotAtEof{})

		h.Execute(&SubmitSegment{Data: "efgh", Index: 4})
		h.Execute(&BytesAssembled{Expected: 8})
		h.Execute(&BytesAvailable{Expected: "efgh"})
		h.Execute(&NotAtEof{})
	})

	// Test 2: Two sequential segments, read together
	t.Run("two-sequential-read-together", func(t *testing.T) {
		h := NewHarness(t, "two-sequential-read-together", 65000)

		h.Execute(&SubmitSegment{Data: "abcd", Index: 0})
		h.Execute(&BytesAssembled{Expected: 4})
		h.Execute(&NotAtEof{})
		h.Execute(&SubmitSegment{Data: "efgh", Index: 4})
		h.Execute(&BytesAssembled{Expected: 8})

		h.Execute(&BytesAvailable{Expected: "abcdefgh"})
		h.Execute(&NotAtEof{})
	})

	// Test 3: 100 sequential segments
	t.Run("many-sequential", func(t *testing.T) {
		h := NewHarness(t, "many-sequential", 65000)
		var sb strings.Builder

		for i := 0; i < 100; i++ {
			h.Execute(&BytesAssembled{Expected: uint64(4 * i)})
			h.Execute(&SubmitSegment{Data: "abcd", Index: uint64(4 * i)})
			h.Execute(&NotAtEof{})

			sb.WriteString("abcd")
		}

		h.Execute(&BytesAvailable{Expected: sb.String()})
		h.Execute(&NotAtEof{})
	})

	// Test 4: 100 sequential segments, read each immediately
	t.Run("many-sequential-read-each", func(t *testing.T) {
		h := NewHarness(t, "many-sequential-read-each", 65000)

		for i := 0; i < 100; i++ {
			h.Execute(&BytesAssembled{Expected: uint64(4 * i)})
			h.Execute(&SubmitSegment{Data: "abcd", Index: uint64(4 * i)})
			h.Execute(&NotAtEof{})

			h.Execute(&BytesAvailable{Expected: "abcd"})
		}
	})
}
