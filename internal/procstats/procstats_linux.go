//go:build linux

package procstats

import (
	"os"
	"strconv"
	"strings"
	"time"
)

const linuxClockTick = 100

// ai-generated: reads CPU and RSS from procfs, returning false if either is unavailable.
func Read(pid int) (Sample, bool) {
	if pid <= 0 {
		return Sample{}, false
	}
	base := "/proc/" + strconv.Itoa(pid) + "/"
	stat, err := os.ReadFile(base + "stat")
	if err != nil {
		return Sample{}, false
	}
	statm, err := os.ReadFile(base + "statm")
	if err != nil {
		return Sample{}, false
	}
	cpu, ok := parseLinuxProcStat(stat)
	if !ok {
		return Sample{}, false
	}
	rss, ok := parseLinuxProcStatm(statm, os.Getpagesize())
	if !ok {
		return Sample{}, false
	}
	return Sample{CPU: cpu, RSSBytes: rss}, true
}

// ai-generated: parses utime and stime after the final comm terminator.
func parseLinuxProcStat(raw []byte) (time.Duration, bool) {
	text := string(raw)
	end := strings.LastIndex(text, ") ")
	if end < 0 {
		return 0, false
	}
	fields := strings.Fields(text[end+2:])
	if len(fields) < 13 {
		return 0, false
	}
	utime, err := strconv.ParseUint(fields[11], 10, 64)
	if err != nil {
		return 0, false
	}
	stime, err := strconv.ParseUint(fields[12], 10, 64)
	if err != nil || utime > ^uint64(0)-stime {
		return 0, false
	}
	ticks := utime + stime
	const maxTicks = uint64((1<<63 - 1) / int64(time.Second/linuxClockTick))
	if ticks > maxTicks {
		return 0, false
	}
	return time.Duration(ticks) * (time.Second / linuxClockTick), true
}

// ai-generated: parses the resident page count from statm.
func parseLinuxProcStatm(raw []byte, pageSize int) (uint64, bool) {
	fields := strings.Fields(string(raw))
	if len(fields) < 2 || pageSize <= 0 {
		return 0, false
	}
	resident, err := strconv.ParseUint(fields[1], 10, 64)
	if err != nil {
		return 0, false
	}
	return resident * uint64(pageSize), true
}
