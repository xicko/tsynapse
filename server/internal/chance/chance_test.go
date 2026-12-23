package chance

import (
	"testing"
	"time"
)

func TestStaysWithinItsLimit(t *testing.T) {
	t.Parallel()
	seen := map[time.Duration]bool{}
	for range 1000 {
		drawn := UpTo(3)
		if drawn < 0 || drawn > 3 {
			t.Fatalf("UpTo(3) = %d", drawn)
		}
		seen[drawn] = true
	}
	if len(seen) != 4 {
		t.Fatalf("only %v were drawn", seen)
	}
	if UpTo(0) != 0 || UpTo(-time.Second) != 0 {
		t.Fatal("there is a delay where none is allowed")
	}
}
