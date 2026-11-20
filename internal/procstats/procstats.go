// Package procstats reads process CPU time and resident memory without external commands.
package procstats

import "time"

// Sample is one process resource reading. A failed read is reported separately.
type Sample struct {
	CPU      time.Duration
	RSSBytes uint64
}
