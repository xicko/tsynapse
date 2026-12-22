package files

import "math"

type space struct {
	free  int64
	total int64
}

func (s space) forUploads(promised int64) int64 {
	return s.free - promised - reservedBytes
}

func bounded(value uint64) int64 {
	if value > math.MaxInt64 {
		return math.MaxInt64
	}
	return int64(value)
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
