package jitsi

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"testing"

	"github.com/zarazaex69/j"
)

// ai-generated: measures EndpointMessage construction and JSON/base64 encoding.
func BenchmarkEndpointMessageMarshal12KiB(b *testing.B) {
	payload := bytes.Repeat([]byte{0xab}, 12*1024)
	b.ReportAllocs()
	b.SetBytes(12 * 1024)
	for range b.N {
		raw, err := json.Marshal(newEndpointMessage("endpoint", payload))
		if err != nil {
			b.Fatalf("marshal endpoint message: %v", err)
		}
		if len(raw) == 0 {
			b.Fatal("empty endpoint message")
		}
	}
}

// ai-generated: measures decoding the current msgPayload.raw wire shape.
func BenchmarkDecodeRaw12KiB(b *testing.B) {
	encoded := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0xab}, 12*1024))
	msg := j.BridgeMessage{Class: colibriClassEndpointMessage, Fields: map[string]any{
		"msgPayload": map[string]any{"raw": encoded},
	}}
	b.ReportAllocs()
	b.SetBytes(12 * 1024)
	for range b.N {
		if raw := decodeRaw(msg); len(raw) != 12*1024 {
			b.Fatalf("decoded length=%d", len(raw))
		}
	}
}

// ai-generated: measures decoding the legacy top-level raw wire shape.
func BenchmarkDecodeRawLegacy12KiB(b *testing.B) {
	encoded := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0xab}, 12*1024))
	msg := j.BridgeMessage{Class: colibriClassEndpointMessage, Fields: map[string]any{"raw": encoded}}
	b.ReportAllocs()
	b.SetBytes(12 * 1024)
	for range b.N {
		if raw := decodeRaw(msg); len(raw) != 12*1024 {
			b.Fatalf("decoded length=%d", len(raw))
		}
	}
}
