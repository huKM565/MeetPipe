package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/openlibrecommunity/olcrtc/internal/diagnostics"
)

type diagnosticsTransport struct {
	serverLinkStub
	snapshot diagnostics.Snapshot
	calls    atomic.Int32
}

// ai-generated: returns a fixed local snapshot and counts diagnostic reads.
func (d *diagnosticsTransport) Diagnostics() diagnostics.Snapshot {
	d.calls.Add(1)
	return d.snapshot
}

// ai-generated: checks additive diagnostics without leaking peer, session or device identifiers.
func TestStatsIncludesDiagnosticsWithoutIdentifiers(t *testing.T) {
	const (
		peerMarker    = "peer-secret-marker"
		sessionMarker = "session-secret-marker"
		keyMarker     = "key-secret-marker"
	)
	ratio := 0.25
	link := &diagnosticsTransport{snapshot: diagnostics.Snapshot{
		BacklogBytes: 123, RelayInFlightBytes: 456, DeliveredRatio: &ratio,
	}}
	m := newMeter()
	m.bind(sessionMarker, "deadbeefdeadbeef")
	m.add(sessionMarker, 7, 9)
	s := &Server{
		ln: link, meter: m, sessionID: sessionMarker,
		peerSessions: map[string]*peerSession{
			peerMarker: {peerID: peerMarker, sessionID: sessionMarker, deviceID: keyMarker},
		},
	}
	rec := httptest.NewRecorder()
	m.statsHandler(func() LinkState { return LinkUp }, s.diagnostics).ServeHTTP(rec,
		httptest.NewRequest(http.MethodGet, "/stats", http.NoBody))

	var body StatsBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("bad json: %v (%s)", err, rec.Body.String())
	}
	if body.Diagnostics.Peers != 1 || body.Diagnostics.Goroutines <= 0 {
		t.Fatalf("diagnostics=%+v, want one peer and live goroutines", body.Diagnostics)
	}
	transport := body.Diagnostics.Transport
	if transport == nil || transport.BacklogBytes != 123 || transport.RelayInFlightBytes != 456 ||
		transport.DeliveredRatio == nil || *transport.DeliveredRatio != ratio {
		t.Fatalf("transport=%+v", transport)
	}
	if link.calls.Load() != 1 {
		t.Fatalf("provider calls=%d, want 1", link.calls.Load())
	}
	for _, marker := range []string{peerMarker, sessionMarker, keyMarker} {
		if strings.Contains(rec.Body.String(), marker) {
			t.Errorf("response contains identifier %q: %s", marker, rec.Body.String())
		}
	}
	if body.Link != LinkUp || body.Total != (StatsDirection{Up: 7, Down: 9}) {
		t.Fatalf("existing stats changed: %s", rec.Body.String())
	}
}

// ai-generated: checks the stats contract when the transport has no diagnostics provider.
func TestStatsWithoutDiagnosticsProvider(t *testing.T) {
	m := newMeter()
	m.bind("s", "deadbeefdeadbeef")
	m.add("s", 7, 9)
	s := &Server{ln: &serverLinkStub{}, peerSessions: map[string]*peerSession{}}
	rec := httptest.NewRecorder()
	m.statsHandler(func() LinkState { return LinkUp }, s.diagnostics).ServeHTTP(rec,
		httptest.NewRequest(http.MethodGet, "/stats", http.NoBody))

	var body StatsBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("bad json: %v (%s)", err, rec.Body.String())
	}
	if body.Diagnostics.Transport != nil || body.Link != LinkUp || body.Total != (StatsDirection{Up: 7, Down: 9}) {
		t.Fatalf("unexpected stats: %s", rec.Body.String())
	}
}

// ai-generated: checks that diagnostics tolerate a nil transport during reconnect.
func TestDiagnosticsDuringReconnect(t *testing.T) {
	s := &Server{peerSessions: map[string]*peerSession{}}
	snapshot := s.diagnostics()
	if snapshot.Peers != 0 || snapshot.Transport != nil {
		t.Fatalf("snapshot=%+v, want no peers or transport", snapshot)
	}
}
