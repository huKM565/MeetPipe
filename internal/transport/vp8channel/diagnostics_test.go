package vp8channel

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// ai-generated: checks aggregate live-lane values and exclusion of released peers.
func TestVP8DiagnosticsReadsLiveAndReleasedPeers(t *testing.T) {
	const epoch = uint32(0xdeadbeef)
	conn := &kcpConn{}
	conn.delivery.count(100, 2, 0, 0)
	conn.delivery.count(100, 0, 1, 0)
	live := newPeerSession(epoch, &kcpRuntime{conn: conn}, make(chan *packetBuffer, 1))
	live.diag.Queued.Store(7)
	live.diag.Pacing.Store(12000)
	released := newPeerSession(2, &kcpRuntime{conn: &kcpConn{}}, make(chan *packetBuffer, 1))
	released.diag.Queued.Store(99)
	released.diag.Pacing.Store(99000)
	p := &streamTransport{}
	p.dataDiag.Queued.Store(3)
	p.dataDiag.Pacing.Store(9000)
	p.peers.sessions = map[uint32]*peerSession{epoch: live}

	snapshot := p.Diagnostics()
	if snapshot.OutboundQueuePackets != 10 || snapshot.PacingBytesPerSecond != 12000 {
		t.Fatalf("snapshot=%+v, want queue 10 and pacing 12000", snapshot)
	}
	if snapshot.DeliveredRatio == nil || *snapshot.DeliveredRatio != 0.5 {
		t.Fatalf("delivered ratio=%v, want 0.5", snapshot.DeliveredRatio)
	}
	raw, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatalf("marshal diagnostics: %v", err)
	}
	if strings.Contains(string(raw), formatPeerID(epoch)) {
		t.Fatalf("diagnostics contain a peer epoch: %s", raw)
	}
}

// ai-generated: checks that diagnostics and writer teardown are race-free.
func TestVP8DiagnosticsConcurrentWithPeerWriter(_ *testing.T) {
	sess := newPeerSession(1, &kcpRuntime{conn: &kcpConn{}}, make(chan *packetBuffer, 1))
	p := &streamTransport{
		closeCh: make(chan struct{}), frameInterval: time.Millisecond, batchSize: 1, sendWindow: 1,
	}
	p.peers.sessions = map[uint32]*peerSession{1: sess}
	lane := dataLane{
		out: sess.out, conn: func() *kcpConn { return nil }, diag: &sess.diag,
	}
	writerDone := make(chan struct{})
	go func() {
		p.peerWriterPump(lane, sess.done)
		close(writerDone)
	}()
	for range 100 {
		_ = p.Diagnostics()
	}
	p.peers.mu.Lock()
	delete(p.peers.sessions, sess.epoch)
	p.peers.mu.Unlock()
	close(sess.done)
	<-writerDone
}

// ai-generated: distinguishes an unknown delivered ratio from a measured zero.
func TestVP8DiagnosticsDeliveredRatioUnknownAndZero(t *testing.T) {
	conn := &kcpConn{}
	sess := newPeerSession(1, &kcpRuntime{conn: conn}, make(chan *packetBuffer, 1))
	p := &streamTransport{}
	p.peers.sessions = map[uint32]*peerSession{1: sess}
	if ratio := p.Diagnostics().DeliveredRatio; ratio != nil {
		t.Fatalf("ratio before pushes=%v, want nil", *ratio)
	}
	conn.delivery.count(100, 2, 0, 0)
	ratio := p.Diagnostics().DeliveredRatio
	if ratio == nil || *ratio != 0 {
		t.Fatalf("ratio with no acknowledgements=%v, want measured zero", ratio)
	}
}

// ai-generated: checks that a corrupt atomic queue gauge cannot overflow the JSON integer type.
func TestVP8DiagnosticsQueueOverflowClamps(t *testing.T) {
	p := &streamTransport{}
	p.dataDiag.Queued.Store(^uint64(0))
	snapshot := p.Diagnostics()
	if snapshot.OutboundQueuePackets != int(^uint(0)>>1) {
		t.Fatalf("queue=%d, want max int %d", snapshot.OutboundQueuePackets, int(^uint(0)>>1))
	}
}
