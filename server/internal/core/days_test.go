package core

import (
	"testing"
	"time"
)

func TestADayBeginsWithTheClockOfItsZone(t *testing.T) {
	t.Parallel()
	asked := DaysInput{Days: 3, TimeZone: "Europe/Berlin"}
	began, err := asked.Began(time.Date(2026, 3, 29, 22, 30, 0, 0, time.UTC))
	if err != nil || len(began) != 3 {
		t.Fatalf("the days began at %v, %v", began, err)
	}
	for index, want := range []string{"2026-03-27T23:00:00Z", "2026-03-28T23:00:00Z", "2026-03-29T22:00:00Z"} {
		if got := began[index].Format(time.RFC3339); got != want {
			t.Errorf("day %d began at %s, want %s", index, got, want)
		}
	}
	unknown := DaysInput{Days: 1, TimeZone: "Nowhere/Town"}
	if len(unknown.Resolve(nil)) != 1 {
		t.Error("a zone that nobody knows was taken")
	}
}
