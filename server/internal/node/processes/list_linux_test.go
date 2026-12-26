package processes

import (
	"testing"
	"time"
)

func TestParseStat(t *testing.T) {
	t.Parallel()
	const rest = " 7 42 7 0 -1 4194304 1 2 3 4 5 6 7 8 20 0 1 0 98765 1000 200"
	got, running := parseStat([]byte("42 (an odd) name) S" + rest))
	if want := (member{parent: 7, group: 42, session: 7, started: 98765, spent: 110 * time.Millisecond, reaped: 150 * time.Millisecond}); !running || got != want {
		t.Fatalf("parseStat() = %+v, %v, want %+v", got, running, want)
	}
	for _, broken := range []string{"", "42 (sh", "42 (sh) S 7", "42 (sh) Z" + rest, "42 (sh) S x" + rest} {
		if got, running := parseStat([]byte(broken)); running {
			t.Errorf("parseStat(%q) = %+v", broken, got)
		}
	}
}
