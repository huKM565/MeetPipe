package gate

import (
	"testing"
	"time"

	"github.com/openlibrecommunity/olcrtc/internal/procstats"
)

// ai-generated: checks CPU delta, periodic RSS peak and the payload-independent sampler contract.
func TestServerMetricsDeltaAndPeak(t *testing.T) {
	samples := []procstats.Sample{
		{CPU: time.Second, RSSBytes: 100},
		{CPU: 2 * time.Second, RSSBytes: 300},
		{CPU: 3 * time.Second, RSSBytes: 200},
	}
	next := 0
	reader := func(int) (procstats.Sample, bool) {
		if next >= len(samples) {
			return procstats.Sample{}, false
		}
		sample := samples[next]
		next++
		return sample, true
	}
	sampler := startServerMetricSampler(123, time.Hour, reader)
	sampler.sample()
	sampler.Stop()
	m := sampler.Metrics(2_000_000)
	if m[metricServerCPUSeconds] != 2 || m[metricServerRSSPeakBytes] != 300 {
		t.Fatalf("metrics=%v, want 2 CPU seconds and 300 RSS bytes", m)
	}
}

// ai-generated: checks CPU seconds per transmitted Mbit.
func TestServerCPUPerMbit(t *testing.T) {
	if got := serverCPUPerMbit(2*time.Second, 2_000_000); got != 0.125 {
		t.Fatalf("cpuPerMbit=%v, want 0.125", got)
	}
}

// ai-generated: checks that unavailable process samples never become zero-valued metrics.
func TestServerMetricsUnavailable(t *testing.T) {
	reader := func(int) (procstats.Sample, bool) { return procstats.Sample{}, false }
	for _, pid := range []int{0, 123} {
		sampler := startServerMetricSampler(pid, time.Hour, reader)
		sampler.Stop()
		m := sampler.Metrics(2_000_000)
		for _, key := range []string{metricServerCPUSeconds, metricServerRSSPeakBytes, metricServerCPUPerMbit} {
			if value, ok := m[key]; ok {
				t.Errorf("pid=%d key=%s: got %v, want absent", pid, key, value)
			}
		}
	}
}

// ai-generated: checks that observational server metrics do not alter scenario verdicts.
func TestServerMetricsDoNotChangeVerdict(t *testing.T) {
	m := Metrics{MetricConnectOK: 1, MetricConnectTotal: 1, MetricConnectP95Ms: 0}
	if failures := Evaluate("S1", m, Local); len(failures) != 0 {
		t.Fatalf("baseline failures=%v", failures)
	}
	m[metricServerCPUSeconds] = 2
	m[metricServerRSSPeakBytes] = 300
	m[metricServerCPUPerMbit] = 0.125
	if failures := Evaluate("S1", m, Local); len(failures) != 0 {
		t.Fatalf("server metrics changed verdict: %v", failures)
	}
}
