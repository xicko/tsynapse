package agents

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const phoneZone = "Asia/Tokyo"

func (b *bench) until(hour, minute int) {
	b.t.Helper()
	zone, err := time.LoadLocation(phoneZone)
	if err != nil {
		b.t.Fatal(err)
	}
	now := b.clock.read().In(zone)
	next := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, zone)
	if !next.After(now) {
		next = next.AddDate(0, 0, 1)
	}
	b.clock.advance(next.Sub(now))
}

func (b *bench) evening(at string) {
	b.t.Helper()
	b.fixture.Settings.Values.MorningAt, b.fixture.Settings.Values.TimeZone = at, phoneZone
	b.planner()
	b.until(17, 0)
	b.until(23, 30)
}

func (b *bench) morning() []core.Message {
	b.t.Helper()
	before := len(b.fixture.Push.Sent())
	if err := b.service.tellMorning(b.t.Context()); err != nil {
		b.t.Fatal(err)
	}
	return b.fixture.Push.Sent()[before:]
}

func (b *bench) away() AgentMorning {
	b.t.Helper()
	response := b.phone.Get("/agent-morning")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentMorning](b.t, response.Body.Bytes())
}

func (b *bench) ranAlone(ending ...nodelink.AgentEvent) string {
	b.t.Helper()
	id := b.hand(scheduledFor("")).SessionID
	b.prompted(id, "", 1)
	b.deliver(id, ending...)
	return id
}

func TestTheMorningTellsOnceWhatRanByItself(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.evening("07:30")
	done, failed := b.ranAlone(said(3, "the private result"), state(4, 1, stateIdle)), b.ranAlone(state(3, 1, stateFailed))
	b.until(7, 29)
	if early := b.morning(); len(early) > 0 {
		t.Fatalf("told too early: %+v", early)
	}
	b.until(7, 30)
	told := b.morning()
	if len(told) != 1 || told[0].Title.String() != "While you were away" || told[0].Body.String() != "Agents: 1 finished, 1 failed" || told[0].Category != "morning" {
		t.Fatalf("the morning told %+v", told)
	}
	b.serve()
	if again := b.morning(); len(again) > 0 {
		t.Fatalf("told twice: %+v", again)
	}
	past := b.away()
	var ids []string
	for _, session := range past.Items {
		ids = append(ids, session.ID)
	}
	if past.Finished != 1 || past.Failed != 1 || past.Waiting != 0 || past.Working != 0 || !slices.Contains(ids, done) || !slices.Contains(ids, failed) || len(ids) != 2 {
		t.Fatalf("the page shows %+v", past)
	}
	b.until(7, 30)
	if next := b.morning(); len(next) > 0 {
		t.Fatalf("an old night was told again: %+v", next)
	}
}

func TestTheMorningIsSilentWithoutNews(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		at      string
		prepare func(b *bench)
		hour    int
	}{
		"nothing ran":           {"07:30", func(*bench) {}, 8},
		"only the owner worked": {"07:30", func(b *bench) { b.deliver(b.startOne().ID, state(1, 1, stateIdle)) }, 8},
		"it is turned off":      {"", func(b *bench) { b.ranAlone(state(3, 1, stateIdle)) }, 8},
		"the hub came too late": {"07:30", func(b *bench) { b.ranAlone(state(3, 1, stateIdle)) }, 11},
		"the owner saw all": {"07:30", func(b *bench) {
			id := b.ranAlone(state(3, 1, stateIdle))
			b.see(id, b.session(id).LastSequence)
		}, 8},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			b.evening(test.at)
			test.prepare(b)
			b.until(test.hour, 0)
			if told := b.morning(); len(told) > 0 {
				t.Fatalf("told %+v", told)
			}
		})
	}
}

func TestTheMorningCountsATaskOnce(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.fixture.Settings.Values.AgentsGoOn = true
	b.evening("07:30")
	b.offers(nodelink.AgentProvider{Name: "claude"}, nodelink.AgentProvider{Name: "codex", Plans: true})
	b.handsOver("claude", nil)
	first := b.ranAlone()
	b.compared(first)
	b.deliver(first, limited(3, stateIdle, b.reset()))
	b.handOver()
	second := b.session(first).HandOver.ToID
	b.turnEnds(second, state(0, 1, stateIdle))
	b.goOn()
	b.until(7, 30)
	if told := b.morning(); len(told) != 1 || told[0].Body.String() != "Agents: 1 finished" {
		t.Fatalf("the morning told %+v", told)
	}
	if past := b.away(); len(past.Items) != 2 {
		t.Fatalf("the page shows %+v", past.Items)
	}
}

func TestTheMorningKnowsWhoWentOnAfterAReset(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.evening("07:30")
	id := b.work()
	b.deliver(id, limited(4, stateWorking, b.reset()))
	b.clock.advance(4 * time.Hour)
	b.deliver(id, state(5, 1, stateWorking), state(6, 1, stateIdle))
	b.until(7, 30)
	if told := b.morning(); len(told) != 1 || told[0].Body.String() != "Agents: 1 finished" {
		t.Fatalf("the morning told %+v", told)
	}
}

func TestTheWordsOfTheMorning(t *testing.T) {
	t.Parallel()
	past := night{finished: 3, failed: 2, waiting: 1, working: 2}
	if got := past.words().String(); got != "Agents: 3 finished, 2 failed, 1 waiting for your answer, 2 still working" {
		t.Fatalf("the words are %q", got)
	}
	if got := past.words().In(wording.Mongolian); got != "Агентууд: 3 дууссан, 2 алдаатай, 1 таны хариуг хүлээж байна, 2 ажиллаж байна" {
		t.Fatalf("the Mongolian words are %q", got)
	}
	if got := (&night{}).words(); !got.IsEmpty() {
		t.Fatalf("a night without agents is told as %q", got)
	}
}
