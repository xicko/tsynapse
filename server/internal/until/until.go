package until

import (
	"fmt"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
)

const longestPause = 50 * time.Millisecond

func True(t testing.TB, what string, isTrue func() bool) {
	t.Helper()
	if patience := Patience(); !comes(patience, isTrue) {
		t.Fatal(inVain(patience, ": "+what, busyness()))
	}
}

func TrueOr(t testing.TB, isTrue func() bool, seen func() string) {
	t.Helper()
	if patience := Patience(); !comes(patience, isTrue) {
		t.Fatal(inVain(patience, ": "+seen(), busyness()))
	}
}

func Equal[T comparable](t testing.TB, what string, want T, read func() T) {
	t.Helper()
	var got T
	if patience := Patience(); !comes(patience, func() bool {
		got = read()
		return got == want
	}) {
		t.Fatal(inVain(patience, fmt.Sprintf(": %s is %+v, want %+v", what, got, want), busyness()))
	}
}

func Received[T any](t testing.TB, from <-chan T) T {
	t.Helper()
	var got T
	patience := Patience()
	select {
	case got = <-from:
	case <-time.After(patience):
		t.Fatal(inVain(patience, " for this channel", busyness()))
	}
	return got
}

func StillAfter(duration time.Duration) {
	time.Sleep(duration)
	synctest.Wait()
}

func comes(patience time.Duration, isTrue func() bool) bool {
	deadline := time.Now().Add(patience)
	for pause := time.Millisecond; !isTrue(); pause = min(2*pause, longestPause) {
		if clock.AwakeUntil(deadline) < 0 {
			return false
		}
		time.Sleep(pause)
	}
	return true
}
