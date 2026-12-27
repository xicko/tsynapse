package care

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func (b *bench) run(ctx context.Context, lasts time.Duration, problem error) {
	b.t.Helper()
	start, err := b.service.Begin(b.t.Context())
	if err != nil {
		b.t.Fatal(err)
	}
	b.now = b.now.Add(lasts)
	start.End(ctx, problem)
}

func TestAHubThatStopsAgainAndAgainSaysWhy(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	for range 3 {
		bench.run(t.Context(), time.Minute, errors.New("the port is taken"))
	}
	bench.look(1)
	bench.wantTold()

	if _, err := bench.service.Begin(t.Context()); err != nil {
		t.Fatal(err)
	}
	bench.look(1)
	bench.wantTold("The hub stops again and again: The last reason: the port is taken. " +
		"Look into ~/tsynapse/hub.sh logs. If an update did it, go back with ~/tsynapse/hub.sh back.")
	bench.look(50)
	bench.wantTold()
	bench.look(20)
	bench.wantTold("Solved: The hub has been running for an hour again.")
}

func TestACrashCountsAndAnAskedStopDoesNot(t *testing.T) {
	t.Parallel()
	asked, stop := context.WithCancel(t.Context())
	stop()
	bench := newBench(t)
	for range 6 {
		bench.run(asked, 10*time.Second, context.DeadlineExceeded)
	}
	bench.look(1)
	bench.wantTold()

	for range 4 {
		if _, err := bench.service.Begin(t.Context()); err != nil {
			t.Fatal(err)
		}
		bench.now = bench.now.Add(time.Minute)
	}
	bench.look(1)
	if sent := bench.Push.Sent(); len(sent) != 1 || strings.Contains(sent[0].Body.String(), "reason") {
		t.Fatalf("sent %+v", sent)
	}
	if listed := bench.list().Items; len(listed) != 1 || !strings.Contains(listed[0].Detail, "3 times") {
		t.Fatalf("listed %+v", listed)
	}
}

func TestOnlyTheLastStartsAreKept(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	for range keptStarts + 5 {
		bench.run(t.Context(), time.Second, nil)
	}
	starts, err := bench.service.queries.ListStarts(t.Context())
	if err != nil || len(starts) != keptStarts {
		t.Fatalf("kept %d starts, %v", len(starts), err)
	}
}
