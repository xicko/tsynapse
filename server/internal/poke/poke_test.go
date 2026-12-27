package poke

import "testing"

func TestKeepsOneAndNeverWaits(t *testing.T) {
	t.Parallel()
	channel := make(chan struct{}, 1)
	Send(channel)
	Send(channel)
	if len(channel) != 1 {
		t.Fatalf("%d wait, want 1", len(channel))
	}
	Send(nil)
}
