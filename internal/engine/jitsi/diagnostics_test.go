package jitsi

import (
	"encoding/json"
	"strings"
	"testing"
)

// ai-generated: checks aggregate queue values without exposing peer IDs.
func TestJitsiDiagnosticsSumsQueuesWithoutPeerIDs(t *testing.T) {
	const (
		firstPeer  = "peer-secret-first"
		secondPeer = "peer-secret-second"
	)
	s := &Session{
		backlogGauge: func() int { return 777 },
		relayWin: map[string]*relayState{
			firstPeer:  {sent: 1000, echoed: 250, active: true},
			secondPeer: {sent: 500, echoed: 100, active: true},
			"inactive": {sent: 900, echoed: 0, active: false},
		},
		peerQueues: map[string]*peerQueue{
			firstPeer:  {ch: make(chan []byte, 1)},
			secondPeer: {ch: make(chan []byte, 1)},
		},
	}
	snapshot := s.Diagnostics()
	if snapshot.BacklogBytes != 777 || snapshot.RelayInFlightBytes != 1150 {
		t.Fatalf("snapshot=%+v, want backlog 777 and relay in flight 1150", snapshot)
	}
	raw, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatalf("marshal diagnostics: %v", err)
	}
	for _, peerID := range []string{firstPeer, secondPeer} {
		if strings.Contains(string(raw), peerID) {
			t.Errorf("diagnostics contain peer ID %q: %s", peerID, raw)
		}
	}
}

// ai-generated: checks diagnostics with no Jitsi session and empty reconnect maps.
func TestJitsiDiagnosticsDuringReconnect(t *testing.T) {
	s := &Session{relayWin: map[string]*relayState{}, peerQueues: map[string]*peerQueue{}}
	snapshot := s.Diagnostics()
	if snapshot.BacklogBytes != 0 || snapshot.RelayInFlightBytes != 0 {
		t.Fatalf("snapshot=%+v, want zero values", snapshot)
	}
}
