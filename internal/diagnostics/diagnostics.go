// Package diagnostics defines read-only transport snapshots exposed by the server.
package diagnostics

// Snapshot contains aggregate transport state without peer, room or session identifiers.
type Snapshot struct {
	BacklogBytes         int      `json:"backlog_bytes,omitempty"`
	RelayInFlightBytes   uint64   `json:"relay_in_flight_bytes,omitempty"`
	OutboundQueuePackets int      `json:"outbound_queue_packets,omitempty"`
	PacingBytesPerSecond uint64   `json:"pacing_bytes_per_second,omitempty"`
	DeliveredRatio       *float64 `json:"delivered_ratio,omitempty"`
}

// Provider supplies a local snapshot without network calls.
type Provider interface {
	Diagnostics() Snapshot
}
