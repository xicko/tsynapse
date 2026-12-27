package diskspace

import "math"

type Space struct {
	Free  int64
	Total int64
}

func bounded(value uint64) int64 {
	return int64(min(value, math.MaxInt64))
}

func bytesIn(blocks uint64, size int64) int64 {
	count := bounded(blocks)
	if size > 0 && count > math.MaxInt64/size {
		return math.MaxInt64
	}
	return count * size
}

func unitOf(fragment, block int64) int64 {
	if fragment > 0 {
		return fragment
	}
	return block
}
