package agents

import (
	"context"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const finishedBody = "Finished on workshop"

func (b *bench) turnsAgain(id string) {
	b.t.Helper()
	number := b.deliver(id)
	b.deliver(id, state(number+1, 1, stateWorking))
	b.wantState(id, stateWorking)
	b.deliver(id, said(number+2, "more"), state(number+3, 1, stateIdle))
}

func (b *bench) passes(span time.Duration) {
	b.t.Helper()
	b.clock.advance(span)
	if err := b.service.tellLaterFinishes(b.t.Context()); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) finishedOnce() string {
	b.t.Helper()
	id := b.work()
	b.deliver(id, state(4, 1, stateIdle))
	b.wantPushed(finishedBody)
	return id
}

func TestTurnsThatBeginByThemselvesArePushedTogether(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.finishedOnce()
	for range 3 {
		b.passes(shortlyAfter / 4)
		b.turnsAgain(id)
	}
	b.wantPushed(finishedBody)
	b.passes(shortlyAfter / 4)
	b.wantPushed(finishedBody, finishedBody)
	b.passes(shortlyAfter)
	b.wantPushed(finishedBody, finishedBody)
	b.turnsAgain(id)
	b.wantPushed(finishedBody, finishedBody, finishedBody)
}

func TestALaterFinishIsKeptWhileTheDatabaseFails(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.finishedOnce()
	b.turnsAgain(id)
	b.clock.advance(shortlyAfter)
	broken, cancel := context.WithCancel(t.Context())
	cancel()
	for range 2 {
		if err := b.service.tellLaterFinishes(broken); err == nil {
			t.Fatal("a database that fails was not told")
		}
	}
	b.wantPushed(finishedBody)
	b.passes(time.Second)
	b.wantPushed(finishedBody, finishedBody)
	b.passes(shortlyAfter)
	b.wantPushed(finishedBody, finishedBody)
}

func TestAnAnswerToAMessageIsPushedAtOnce(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.finishedOnce()
	b.deliver(id, nodelink.AgentEvent{Number: 5, Run: 1, Kind: kindPrompt, Text: "and now?"})
	b.turnsAgain(id)
	b.wantPushed(finishedBody, finishedBody)
	b.passes(shortlyAfter)
	b.wantPushed(finishedBody, finishedBody)
}

func TestALaterFinishIsPushedOnlyWhenItIsStillNews(t *testing.T) {
	t.Parallel()
	for name, happens := range map[string]func(b *bench, id string){
		"the owner read it":     func(b *bench, id string) { b.see(id, b.session(id).LastSequence) },
		"the agent works again": func(b *bench, id string) { b.deliver(id, state(b.deliver(id)+1, 1, stateWorking)) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			id := b.finishedOnce()
			b.turnsAgain(id)
			happens(b, id)
			b.passes(shortlyAfter)
			b.wantPushed(finishedBody)
		})
	}
}
