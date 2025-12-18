package connection

import (
	"sponge-go/tcp"
	"sponge-go/wrapping"
	"testing"
)

func TestFSMListenRelaxed(t *testing.T) {
	cfg := *tcp.NewTCPConfig()

	// test #1: START -> LISTEN -> SYN -> SYN/ACK -> ACK
	t.Run("test-1", func(t *testing.T) {
		h := NewTCPTestHarness(t, cfg)

		// tell the FSM to listen
		h.Listen()
		h.ExpectState(LISTEN)
		h.Tick(1)
		h.ExpectState(LISTEN)

		h.SendSYN(wrapping.NewWrappingInt32(0), nil)
		h.Tick(1)

		seg := h.ExpectOneSegment(CombineCheckers(
			WithSYN(true),
			WithACK(true),
			WithAckno(wrapping.NewWrappingInt32(1)),
		))
		h.ExpectState(SYN_RCVD)

		/* remove requirement for corrective ACK in response to out-of-window seqno
		   const WrappingInt32 syn_seqno = seg.header().seqno;
		   test_1.send_ack(WrappingInt32{0}, syn_seqno + 1);
		   test_1.execute(Tick(1));

		   test_1.execute(
		       ExpectOneSegment{}.with_no_flags().with_ack(true).with_ackno(1).with_seqno(seg.header().seqno + 1),
		       "test 1 failed: wrong response to old seqno");

		   test_1.send_ack(WrappingInt32(cfg.recv_capacity + 1), syn_seqno + 1);
		   test_1.execute(Tick(1));

		   test_1.execute(
		       ExpectOneSegment{}.with_no_flags().with_ack(true).with_ackno(1).with_seqno(seg.header().seqno + 1));
		*/

		h.SendACK(wrapping.NewWrappingInt32(1), seg.Header().Seqno.Add(1), nil)
		h.Tick(1)
		h.ExpectNoSegment()
		h.ExpectState(ESTABLISHED)
	})
}
