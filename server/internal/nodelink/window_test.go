package nodelink

import (
	"context"
	"errors"
	"testing"
)

func TestWindowStopsTheSenderUntilFramesAreAcknowledged(t *testing.T) {
	window := NewWindow(2)
	for range 2 {
		if err := window.Acquire(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	if err := window.Acquire(cancelled); !errors.Is(err, context.Canceled) {
		t.Fatalf("a full window let a frame through: %v", err)
	}
	if !window.Release(1) {
		t.Fatal("an open frame could not be acknowledged")
	}
	if err := window.Acquire(cancelled); err != nil {
		t.Fatalf("an acknowledged frame did not make room: %v", err)
	}
}

func TestWindowRefusesAcknowledgementsForFramesNeverSent(t *testing.T) {
	window := NewWindow(4)
	if err := window.Acquire(t.Context()); err != nil {
		t.Fatal(err)
	}
	for _, count := range []int{-1, 2, 1 << 62} {
		if window.Release(count) {
			t.Fatalf("Release(%d) succeeded with at most one open frame", count)
		}
	}
}
