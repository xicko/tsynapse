package idle

import (
	"testing"
	"time"
)

func TestAMacSaysWhenItWasLastUsed(t *testing.T) {
	t.Parallel()
	if _, err := Time(t.Context()); err != nil {
		t.Fatal(err)
	}
	got, err := find(`    | |   "HIDIdleTime" = 194707660083`, idleNanoseconds, time.Nanosecond)
	if err != nil || got.Round(time.Second) != 195*time.Second {
		t.Fatalf("find() = %v, %v", got, err)
	}
}
