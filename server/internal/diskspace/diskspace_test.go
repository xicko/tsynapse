package diskspace

import (
	"math"
	"path/filepath"
	"testing"
)

func TestBlocksAreCountedInFragments(t *testing.T) {
	t.Parallel()
	if unit := unitOf(4096, 1<<20); unit != 4096 {
		t.Fatalf("unitOf() = %d, want the fragment size", unit)
	}
	if unit := unitOf(0, 4096); unit != 4096 {
		t.Fatalf("unitOf() = %d, want the block size", unit)
	}
	for _, testCase := range []struct {
		blocks     uint64
		size, want int64
	}{
		{blocks: 3, size: 4096, want: 12288},
		{blocks: 1 << 62, size: 4096, want: math.MaxInt64},
		{blocks: math.MaxInt64, size: 2, want: math.MaxInt64},
	} {
		if got := bytesIn(testCase.blocks, testCase.size); got != testCase.want {
			t.Errorf("bytesIn(%d, %d) = %d, want %d", testCase.blocks, testCase.size, got, testCase.want)
		}
	}
}

func TestTheDiskOfADirectoryIsMeasured(t *testing.T) {
	t.Parallel()
	measured, err := Measure(t.TempDir())
	if err != nil || measured.Free <= 0 || measured.Total < measured.Free {
		t.Fatalf("Measure() = %+v, %v", measured, err)
	}
	if _, err := Measure(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("a directory that is not there was measured")
	}
}
