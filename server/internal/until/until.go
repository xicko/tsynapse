package until

import (
	"testing"
	"testing/synctest"
	"time"
)

const (
	patience     = time.Minute
	longestPause = 50 * time.Millisecond
)

func True(t testing.TB, what string, isTrue func() bool) {
	t.Helper()
	if !comes(isTrue) {
		t.Fatalf("waited %s in vain: %s", patience, what)
	}
}

func Equal[T comparable](t testing.TB, what string, want T, read func() T) {
	t.Helper()
	var got T
	if !comes(func() bool {
		got = read()
		return got == want
	}) {
		t.Fatalf("waited %s in vain: %s is %+v, want %+v", patience, what, got, want)
	}
}

func Received[T any](t testing.TB, from <-chan T) T {
	t.Helper()
	var got T
	select {
	case got = <-from:
	case <-time.After(patience):
		t.Fatalf("waited %s in vain for this channel", patience)
	}
	return got
}

func StillAfter(duration time.Duration) {
	time.Sleep(duration)
	synctest.Wait()
}

func comes(isTrue func() bool) bool {
	deadline := time.Now().Add(patience)
	for pause := time.Millisecond; !isTrue(); pause = min(2*pause, longestPause) {
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(pause)
	}
	return true
}
