//go:build !linux

package procstats

// ai-generated: reports process metrics as unavailable without procfs.
func Read(int) (Sample, bool) {
	return Sample{}, false
}
