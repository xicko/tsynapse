package awake

import (
	"slices"
	"testing"
)

func TestTheHoldEndsWithTheNode(t *testing.T) {
	t.Parallel()
	want := []string{"/usr/bin/caffeinate", "-i", "-w", "4711"}
	if asked := caffeinate(4711).Args; !slices.Equal(asked, want) {
		t.Fatalf("the node starts %q, want %q", asked, want)
	}
}
