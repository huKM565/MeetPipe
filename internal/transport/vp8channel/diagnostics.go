package vp8channel

import (
	"sync/atomic"

	"github.com/openlibrecommunity/olcrtc/internal/diagnostics"
)

type laneDiagnostics struct {
	Queued atomic.Uint64
	Pacing atomic.Uint64
}

// ai-generated: combines single-peer and live per-peer diagnostics from atomics only.
func (p *streamTransport) Diagnostics() diagnostics.Snapshot {
	var conn *kcpConn
	if p.data != nil {
		conn = p.dataConn()
	}
	out := readLaneDiagnostics(&p.dataDiag, conn)
	for _, sess := range p.peers.snapshot() {
		var peerConn *kcpConn
		if sess.data != nil {
			peerConn = sess.data.conn
		}
		mergeLaneDiagnostics(&out, readLaneDiagnostics(&sess.diag, peerConn))
	}
	return out
}

// ai-generated: reads one lane without touching writer-owned fields.
func readLaneDiagnostics(diag *laneDiagnostics, conn *kcpConn) diagnostics.Snapshot {
	out := diagnostics.Snapshot{}
	if diag != nil {
		queued := diag.Queued.Load()
		maxInt := int(^uint(0) >> 1)
		if queued > uint64(maxInt) {
			out.OutboundQueuePackets = maxInt
		} else {
			out.OutboundQueuePackets = int(queued) //nolint:gosec // clamped to max int immediately above
		}
		out.PacingBytesPerSecond = diag.Pacing.Load()
	}
	if conn != nil {
		if ratio, ok := conn.delivery.ratio(); ok {
			out.DeliveredRatio = &ratio
		}
	}
	return out
}

// ai-generated: merges queue totals, maximum pacing and the worst known delivery ratio.
func mergeLaneDiagnostics(dst *diagnostics.Snapshot, src diagnostics.Snapshot) {
	dst.OutboundQueuePackets += src.OutboundQueuePackets
	dst.PacingBytesPerSecond = max(dst.PacingBytesPerSecond, src.PacingBytesPerSecond)
	if src.DeliveredRatio == nil {
		return
	}
	if dst.DeliveredRatio == nil || *src.DeliveredRatio < *dst.DeliveredRatio {
		ratio := *src.DeliveredRatio
		dst.DeliveredRatio = &ratio
	}
}

// ai-generated: reads cumulative push and acknowledgement counters as a delivery ratio.
func (t *deliveryTrack) ratio() (float64, bool) {
	pushes := t.pushesTotal.Load()
	if pushes == 0 {
		return 0, false
	}
	return float64(t.acksTotal.Load()) / float64(pushes), true
}
