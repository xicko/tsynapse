package notifications

import (
	"slices"
	"testing"
)

func (s *batchSize) sizesOver(turns, fits int) []int {
	sizes := make([]int, 0, turns)
	for range turns {
		size := s.next
		sizes = append(sizes, size)
		if size <= fits {
			s.worked(size)
		} else {
			s.wasTooLarge(size)
		}
	}
	return sizes
}

func TestASlowLinkStaysAtWhatWorks(t *testing.T) {
	t.Parallel()
	size := newBatchSize()
	want := []int{100, 50, 25, 50, 25, 25, 25, 25, 25, 25, 25, 25, 50, 25}
	if got := size.sizesOver(len(want), 30); !slices.Equal(got, want) {
		t.Fatalf("tried %v, want %v", got, want)
	}
}

func TestBatchesAreLargeAgainSoonAfterTheHubWasAway(t *testing.T) {
	t.Parallel()
	size := newBatchSize()
	size.sizesOver(20, 0)
	want := []int{1, 2, 4, 8, 16, 32, 64, 100}
	if got := size.sizesOver(len(want), 100); !slices.Equal(got, want) {
		t.Fatalf("tried %v, want %v", got, want)
	}
}

func TestOneBadNotificationDoesNotLowerTheLimit(t *testing.T) {
	t.Parallel()
	size := newBatchSize()
	size.takeApart(100)
	size.takeApart(50)
	want := []int{25, 50, 100}
	if got := size.sizesOver(len(want), 100); !slices.Equal(got, want) {
		t.Fatalf("tried %v, want %v", got, want)
	}
}
