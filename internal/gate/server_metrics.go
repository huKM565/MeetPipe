package gate

import (
	"sync"
	"time"

	"github.com/openlibrecommunity/olcrtc/internal/procstats"
)

const (
	metricPayloadBytes       = "payload_bytes"
	metricServerCPUSeconds   = "server_cpu_seconds"
	metricServerRSSPeakBytes = "server_rss_peak_bytes"
	metricServerCPUPerMbit   = "server_cpu_per_mbit"
)

type serverMetricReader func(pid int) (procstats.Sample, bool)

type serverMetricSampler struct {
	pid    int
	read   serverMetricReader
	start  procstats.Sample
	end    procstats.Sample
	peak   uint64
	active bool
	hasEnd bool
	stop   chan struct{}
	done   chan struct{}
	once   sync.Once
}

// ai-generated: starts periodic server sampling only after a valid initial read.
func startServerMetricSampler(pid int, interval time.Duration, read serverMetricReader) *serverMetricSampler {
	s := &serverMetricSampler{pid: pid, read: read}
	if pid <= 0 {
		return s
	}
	initial, ok := read(pid)
	if !ok {
		return s
	}
	s.start, s.peak, s.active = initial, initial.RSSBytes, true
	s.stop, s.done = make(chan struct{}), make(chan struct{})
	go s.run(interval)
	return s
}

// ai-generated: samples RSS periodically until stopped.
func (s *serverMetricSampler) run(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	defer close(s.done)
	for {
		select {
		case <-ticker.C:
			s.sample()
		case <-s.stop:
			return
		}
	}
}

// ai-generated: records one RSS sample without inventing data after a failed read.
func (s *serverMetricSampler) sample() {
	current, ok := s.read(s.pid)
	if ok && current.RSSBytes > s.peak {
		s.peak = current.RSSBytes
	}
}

// ai-generated: stops periodic sampling and captures the final process reading.
func (s *serverMetricSampler) Stop() {
	s.once.Do(func() {
		if !s.active {
			return
		}
		close(s.stop)
		<-s.done
		final, ok := s.read(s.pid)
		if !ok {
			return
		}
		if final.RSSBytes > s.peak {
			s.peak = final.RSSBytes
		}
		s.end, s.hasEnd = final, true
	})
}

// ai-generated: converts valid samples into additive report metrics.
func (s *serverMetricSampler) Metrics(payloadBytes int64) Metrics {
	m := Metrics{}
	if !s.hasEnd || payloadBytes <= 0 || s.end.CPU < s.start.CPU {
		return m
	}
	cpu := s.end.CPU - s.start.CPU
	m[metricServerCPUSeconds] = cpu.Seconds()
	m[metricServerRSSPeakBytes] = float64(s.peak)
	m[metricServerCPUPerMbit] = serverCPUPerMbit(cpu, payloadBytes)
	return m
}

// ai-generated: calculates CPU seconds per transmitted Mbit.
func serverCPUPerMbit(cpu time.Duration, payloadBytes int64) float64 {
	return cpu.Seconds() / (float64(payloadBytes) * 8 / 1e6)
}
