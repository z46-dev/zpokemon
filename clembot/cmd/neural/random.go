package main

import "fmt"

// randomSource is a small deterministic generator owned by one simulation job.
type randomSource struct {
	state uint64
}

// Intn returns a deterministic value in the half-open range [0, limit).
func (source *randomSource) Intn(limit int) (value int, err error) {
	if limit <= 0 {
		err = fmt.Errorf("random limit must be positive")
		return
	}

	var randomValue uint64 = source.next()
	var offset uint64 = randomValue % uint64(limit)
	if offset > uint64(^uint(0)>>1) {
		err = fmt.Errorf("random offset does not fit an int")
		return
	}
	value = int(offset)
	return
}

// next advances the job-local generator with a SplitMix64 step.
func (source *randomSource) next() (value uint64) {
	source.state += 0x9e3779b97f4a7c15
	value = source.state
	value = (value ^ (value >> 30)) * 0xbf58476d1ce4e5b9
	value = (value ^ (value >> 27)) * 0x94d049bb133111eb
	value ^= value >> 31
	return
}
