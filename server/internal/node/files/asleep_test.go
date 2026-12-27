package files

import (
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock/clocktest"
)

func TestAFileThatWasNotTakenDoesNotWaitLongerBecauseOfSleep(t *testing.T) {
	t.Parallel()
	waiting := &deliveries{setbacks: map[string]setback{
		"slept through it": {until: clocktest.BeforeNap(longestSetback).Add(longestSetback)},
		"slept a little":   {until: clocktest.BeforeNap(time.Hour).Add(longestSetback)},
	}}
	if waiting.mustWait("slept through it") {
		t.Error("the hours of sleep did not count")
	}
	if !waiting.mustWait("slept a little") {
		t.Error("the wait ended too early")
	}
}
