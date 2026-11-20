//go:build linux

package procstats

import (
	"testing"
	"time"
)

// ai-generated: checks stat parsing with a comm containing spaces and a parenthesis.
func TestParseLinuxProcStat(t *testing.T) {
	cpu, ok := parseLinuxProcStat([]byte("123 (name with ) space) S 1 2 3 4 5 6 7 8 9 10 140 30 20\n"))
	if !ok || cpu != 1700*time.Millisecond {
		t.Fatalf("cpu=%v ok=%v, want 1.7s and true", cpu, ok)
	}
	for _, raw := range []string{
		"123 (short) S 1 2\n",
		"123 (bad) S 1 2 3 4 5 6 7 8 9 10 nope 30 20\n",
		"123 (bad) S 1 2 3 4 5 6 7 8 9 10 140 nope 20\n",
		"123 (overflow) S 1 2 3 4 5 6 7 8 9 10 18446744073709551615 30 20\n",
		"123 (overflow sum) S 1 2 3 4 5 6 7 8 9 10 18446744073709551614 30 20\n",
		"123 missing terminator 140 30\n",
	} {
		if cpu, ok := parseLinuxProcStat([]byte(raw)); ok {
			t.Errorf("parse %q: cpu=%v, want failure", raw, cpu)
		}
	}
}

// ai-generated: checks resident-page parsing and malformed statm input.
func TestParseLinuxProcStatm(t *testing.T) {
	rss, ok := parseLinuxProcStatm([]byte("100 25 20 5 0 10 0\n"), 4096)
	if !ok || rss != 102400 {
		t.Fatalf("rss=%d ok=%v, want 102400 and true", rss, ok)
	}
	for _, raw := range []string{"", "100\n", "100 nope\n", "100 -1\n"} {
		if rss, ok := parseLinuxProcStatm([]byte(raw), 4096); ok {
			t.Errorf("parse %q: rss=%d, want failure", raw, rss)
		}
	}
}

// ai-generated: checks that absent and invalid processes produce no sample.
func TestReadMissingProcess(t *testing.T) {
	for _, pid := range []int{0, -1, 1 << 30} {
		if sample, ok := Read(pid); ok {
			t.Errorf("Read(%d)=%+v, want no sample", pid, sample)
		}
	}
}
