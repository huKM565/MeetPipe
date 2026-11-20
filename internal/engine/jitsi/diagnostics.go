package jitsi

import "github.com/openlibrecommunity/olcrtc/internal/diagnostics"

// ai-generated: returns aggregate bridge and active relay queue state without identifiers.
func (s *Session) Diagnostics() diagnostics.Snapshot {
	gauge := s.backlogGauge
	if gauge == nil {
		gauge = s.bridgeBacklog
	}
	out := diagnostics.Snapshot{BacklogBytes: gauge()}
	s.relayMu.Lock()
	for _, state := range s.relayWin {
		if state != nil && state.active && state.sent >= state.echoed {
			out.RelayInFlightBytes += state.sent - state.echoed
		}
	}
	s.relayMu.Unlock()
	return out
}
