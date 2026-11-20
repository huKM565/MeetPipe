package server

import (
	"os"
	"runtime"

	"github.com/openlibrecommunity/olcrtc/internal/diagnostics"
	"github.com/openlibrecommunity/olcrtc/internal/procstats"
)

// ServerDiagnostics is the additive diagnostics object in the stats response.
//
//nolint:revive // the public stats contract explicitly names this type ServerDiagnostics.
type ServerDiagnostics struct {
	Peers      int                   `json:"peers"`
	Goroutines int                   `json:"goroutines"`
	RSSBytes   uint64                `json:"rss_bytes,omitempty"`
	Transport  *diagnostics.Snapshot `json:"transport,omitempty"`
}

// ai-generated: reads aggregate server state without network calls or transport identifiers.
func (s *Server) diagnostics() ServerDiagnostics {
	s.sessMu.RLock()
	peers, ln := len(s.peerSessions), s.ln
	s.sessMu.RUnlock()
	out := ServerDiagnostics{Peers: peers, Goroutines: runtime.NumGoroutine()}
	if sample, ok := procstats.Read(os.Getpid()); ok {
		out.RSSBytes = sample.RSSBytes
	}
	provider, ok := ln.(diagnostics.Provider)
	if !ok {
		return out
	}
	snapshot := provider.Diagnostics()
	out.Transport = &snapshot
	return out
}
