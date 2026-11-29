// Per-key traffic metering.
//
// The server pairs each peer to one ring key (see muxconn pinning). This
// meter attributes per-stream byte counts to the paired key's stable id and
// exposes the totals on a loopback /stats endpoint an operator's agent polls.
// Only key ids (hex(sha256(key))[:16]) are ever exposed - never the key
// material.
//
// ai-generated: per-key meter behind the crypto.keys ring.
package server

import (
	"encoding/json"
	"net/http"
	"sync"
	"sync/atomic"

	"github.com/google/uuid"

	"github.com/openlibrecommunity/olcrtc/internal/crypto"
)

// keyCounters holds one key's cumulative byte totals since srv start.
// up = client→internet, down = internet→client.
type keyCounters struct {
	up   atomic.Uint64 // ai-generated: TCP and UDP can update these without the map lock.
	down atomic.Uint64
}

// meter accumulates per-key traffic and maps sessions to their paired key.
// Safe for concurrent use: OnTraffic fires from many stream goroutines while
// the stats handler reads snapshots.
type meter struct {
	mu              sync.Mutex
	perKey          map[string]*keyCounters
	sessionKey      map[string]string // sessionID -> keyID
	instanceID      string            // ai-generated: identifies a lifetime of the counters.
	keyringRevision string            // ai-generated: the confirmed keyring revision.
}

func newMeter() *meter {
	return &meter{
		perKey:     make(map[string]*keyCounters),
		sessionKey: make(map[string]string),
		instanceID: uuid.NewString(), // ai-generated: fresh ID on each counter reset.
	}
}

// ai-generated: publish or clear the applied keyring fingerprint.
func (m *meter) setKeyringRevision(revision string) {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.keyringRevision = revision
}

// bind records which key a session was paired to. keyID "" (single key
// without an id, or unpaired) is ignored - such traffic stays uncounted
// rather than polluting a bucket. A nil meter (a Server built by hand in
// tests) meters nothing.
func (m *meter) bind(sessionID, keyID string) {
	if m == nil || keyID == "" || sessionID == "" {
		return
	}
	m.mu.Lock()
	m.sessionKey[sessionID] = keyID
	m.ensureKeyCounters(keyID)
	m.mu.Unlock()
}

// ai-generated: get or initialize the authenticated key's counters under mu.
func (m *meter) ensureKeyCounters(keyID string) *keyCounters {
	counters := m.perKey[keyID]
	if counters == nil {
		counters = &keyCounters{}
		m.perKey[keyID] = counters
	}
	return counters
}

// ai-generated: attribute an authenticated datagram to its pinned key even before session bookkeeping finishes.
func (m *meter) datagramCounters(entry *crypto.RingEntry) *keyCounters {
	if m == nil || entry == nil || entry.KeyID == "" {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.ensureKeyCounters(entry.KeyID)
}

// keyOf is the id of the key a session was bound to, or "" for a session that
// was not: the access log (access.go) names its streams by it.
//
// ai-generated: the whole method (access_log).
func (m *meter) keyOf(sessionID string) string {
	if m == nil {
		return ""
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.sessionKey[sessionID]
}

// ai-generated: resolve the counters once when a TCP stream or UDP flow opens.
func (m *meter) countersFor(sessionID string) *keyCounters {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.perKey[m.sessionKey[sessionID]]
}

// StatsDirection is one {up,down} pair in the /stats JSON. Exported so the
// agent (and integration tests) can decode the endpoint without redefining it.
type StatsDirection struct {
	Up   uint64 `json:"up"`
	Down uint64 `json:"down"`
}

// StatsBody is the /stats response: what the carrier session is doing, then
// per-key totals plus a grand total.
type StatsBody struct {
	// Link says whether the server is joined to its room (see LinkState).
	// It was added beside the totals rather than inside them so a parser
	// that only knows the totals keeps working.
	Link            LinkState                 `json:"link"`
	Keys            map[string]StatsDirection `json:"keys"`
	Total           StatsDirection            `json:"total"`
	InstanceID      string                    `json:"instance_id"`      // ai-generated: changes when counters reset.
	KeyringRevision string                    `json:"keyring_revision"` // ai-generated: empty while applying a reload.
}

// snapshot copies the current counters for serialization.
func (m *meter) snapshot() StatsBody {
	m.mu.Lock()
	defer m.mu.Unlock()
	// ai-generated: include the counter generation and read byte counts atomically.
	resp := StatsBody{
		Keys:            make(map[string]StatsDirection, len(m.perKey)),
		InstanceID:      m.instanceID,
		KeyringRevision: m.keyringRevision,
	}
	for keyID, c := range m.perKey {
		counts := StatsDirection{Up: c.up.Load(), Down: c.down.Load()}
		resp.Keys[keyID] = counts
		resp.Total.Up += counts.Up
		resp.Total.Down += counts.Down
	}
	return resp
}

// statsHandler serves GET /stats with the current snapshot as JSON. link is
// read per request - the carrier state at the moment the agent asked, not at
// the moment the listener was bound - and must not be nil.
//
// ai-generated: the link parameter and the StatsBody field it fills.
func (m *meter) statsHandler(link func() LinkState) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/stats", func(w http.ResponseWriter, _ *http.Request) {
		body := m.snapshot()
		body.Link = link()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(body)
	})
	return mux
}
