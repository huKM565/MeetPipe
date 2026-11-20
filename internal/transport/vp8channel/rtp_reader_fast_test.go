package vp8channel

import (
	"testing"
	"time"

	"github.com/pion/rtp"
)

// ai-generated: checks immediate ordered delivery without clone or retained reorder state.
func TestReorderOrderedFastPathDeliversImmediately(t *testing.T) {
	b := newReorderBuffer()
	for _, seq := range []uint16{100, 101, 102} {
		pkt := &rtp.Packet{Header: rtp.Header{SequenceNumber: seq}}
		calls := 0
		b.push(pkt, func(delivered *rtp.Packet) {
			calls++
			if delivered != pkt {
				t.Errorf("seq=%d was cloned", seq)
			}
		})
		if calls != 1 {
			t.Fatalf("seq=%d calls=%d, want 1", seq, calls)
		}
		if len(b.pkts) != 0 || len(b.free) != 0 || !b.gapSince.IsZero() {
			t.Fatalf("seq=%d left buffered state: pkts=%d free=%d gapSince=%v",
				seq, len(b.pkts), len(b.free), b.gapSince)
		}
	}
}

// ai-generated: checks ordered delivery after a filled gap and fast-path recovery.
func TestReorderFastPathThenGap(t *testing.T) {
	b := newReorderBuffer()
	first := &rtp.Packet{Header: rtp.Header{SequenceNumber: 10}}
	b.push(first, func(*rtp.Packet) {})
	b.push(&rtp.Packet{Header: rtp.Header{SequenceNumber: 12}}, func(*rtp.Packet) {
		t.Fatal("packet after a gap was delivered early")
	})
	var got []uint16
	b.push(&rtp.Packet{Header: rtp.Header{SequenceNumber: 11}}, func(pkt *rtp.Packet) {
		got = append(got, pkt.SequenceNumber)
	})
	if len(got) != 2 || got[0] != 11 || got[1] != 12 {
		t.Fatalf("gap drain=%v, want [11 12]", got)
	}
	if len(b.pkts) != 0 || !b.gapSince.IsZero() {
		t.Fatalf("empty buffer retained gap state: pkts=%d gapSince=%v", len(b.pkts), b.gapSince)
	}
	free := len(b.free)
	next := &rtp.Packet{Header: rtp.Header{SequenceNumber: 13}}
	b.push(next, func(delivered *rtp.Packet) {
		if delivered != next {
			t.Fatal("ordered packet after a gap was cloned")
		}
	})
	if len(b.free) != free {
		t.Fatalf("fast path allocated or recycled a packet: free=%d, want %d", len(b.free), free)
	}
}

// ai-generated: checks duplicate/old drops, timeout loss recovery and zero gap state.
func TestReorderFastPathDuplicateOldTimeoutAndRecovery(t *testing.T) {
	b := newReorderBuffer()
	b.push(&rtp.Packet{Header: rtp.Header{SequenceNumber: 50}}, func(*rtp.Packet) {})
	for _, seq := range []uint16{50, 49} {
		b.push(&rtp.Packet{Header: rtp.Header{SequenceNumber: seq}}, func(*rtp.Packet) {
			t.Fatalf("duplicate/old packet %d was delivered", seq)
		})
	}
	b.push(&rtp.Packet{Header: rtp.Header{SequenceNumber: 52}}, func(*rtp.Packet) {})
	b.gapSince = time.Now().Add(-reorderHold - time.Millisecond)
	var got []uint16
	b.push(&rtp.Packet{Header: rtp.Header{SequenceNumber: 53}}, func(pkt *rtp.Packet) {
		got = append(got, pkt.SequenceNumber)
	})
	if len(got) != 2 || got[0] != 52 || got[1] != 53 {
		t.Fatalf("timeout drain=%v, want [52 53]", got)
	}
	if len(b.pkts) != 0 || !b.gapSince.IsZero() {
		t.Fatalf("timeout left empty-buffer state: pkts=%d gapSince=%v", len(b.pkts), b.gapSince)
	}
	free := len(b.free)
	next := &rtp.Packet{Header: rtp.Header{SequenceNumber: 54}}
	b.push(next, func(delivered *rtp.Packet) {
		if delivered != next {
			t.Fatal("ordered packet after timeout was cloned")
		}
	})
	if len(b.free) != free {
		t.Fatalf("fast path after timeout changed free list: %d, want %d", len(b.free), free)
	}
}
