package agents

import (
	"maps"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) tellOfWork(news *workNews) map[string]string {
	b.t.Helper()
	before := len(b.fixture.Push.ShownWork())
	if _, err := b.service.tellOfWork(b.t.Context(), news); err != nil {
		b.t.Fatal(err)
	}
	if told := b.fixture.Push.ShownWork()[before:]; len(told) > 0 {
		return told[0]
	}
	return nil
}

func (b *bench) wantWork(news *workNews, want map[string]string) {
	b.t.Helper()
	got := b.tellOfWork(news)
	for _, moment := range []string{"begun", "since"} {
		if (got[moment] == "") != (want[moment] == "") {
			b.t.Fatalf("%s is %q in %v", moment, got[moment], got)
		}
		delete(got, moment)
		delete(want, moment)
	}
	if !maps.Equal(got, want) {
		b.t.Fatalf("phones hear %v, want %v", got, want)
	}
}

func TestPhonesHearWhoWorksAndWhoWaits(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	news := newWorkNews()
	b.linked(workshop)
	b.wantWork(news, map[string]string{"atWork": "0"})

	one := b.startOne()
	b.deliver(one.ID, state(1, 1, stateWorking), listed(2, true,
		nodelink.AgentTask{Text: "Read the secret plan", State: nodelink.TaskDone}, nodelink.AgentTask{Text: "Write", State: nodelink.TaskWorking}))
	b.wantWork(news, map[string]string{
		"atWork": "1", "waiting": "0", "begun": "now", "sessionId": one.ID, "title": one.Title, "computer": "workshop", "tasksDone": "1", "tasksTotal": "2",
	})

	other := b.startOne()
	b.deliver(other.ID, state(1, 1, stateWorking))
	b.wantWork(news, map[string]string{"atWork": "2", "waiting": "0", "begun": "then", "tasksDone": "1", "tasksTotal": "2"})

	asked := b.ask(other.ID)
	b.wantWork(news, map[string]string{
		"atWork": "2", "waiting": "1", "begun": "then", "sessionId": other.ID, "title": other.Title, "computer": "workshop",
		"asks": kindPermission, "tool": "Bash", "since": "asked", "tasksDone": "1", "tasksTotal": "2",
	})

	b.decide(b.phone, asked.id, "allow", "")
	asked.wait(t)
	b.deliver(one.ID, state(3, 1, stateIdle))
	b.deliver(other.ID, state(2, 1, stateIdle))
	b.wantWork(news, map[string]string{"atWork": "0"})
	b.clock.advance(time.Hour)
	b.wantWork(news, map[string]string{})
}

func TestAComputerThatIsAwayIsNotAtWork(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	news := newWorkNews()
	b.work()
	if told := b.tellOfWork(news); told["atWork"] != "1" {
		t.Fatalf("phones hear %v", told)
	}
	b.linked()
	for passed := time.Duration(0); passed < awayAfter; passed += workLook {
		b.clock.advance(workLook)
		if told := b.tellOfWork(news); told != nil {
			t.Fatalf("after %s phones hear %v", passed, told)
		}
	}
	b.clock.advance(workLook)
	b.wantWork(news, map[string]string{"atWork": "0"})
	b.linked(workshop)
	b.clock.advance(workLook)
	if told := b.tellOfWork(news); told["atWork"] != "1" || told["goesOn"] != "" {
		t.Fatalf("phones hear %v of a computer that is back", told)
	}
}

func TestPhonesHearOfWorkAFewTimesOnly(t *testing.T) {
	t.Parallel()
	news, now := newWorkNews(), time.Now()
	hears := func(after time.Duration, current work) bool {
		now = now.Add(after)
		if !news.isDue(current, now) {
			return false
		}
		news.tell(current, now)
		return true
	}
	for index, step := range []struct {
		after time.Duration
		work  work
		hears bool
	}{
		{0, work{working: 1}, true},
		{time.Second, work{working: 1}, false},
		{time.Second, work{working: 1, tasks: taskCount{1, 5}}, false},
		{workBetween, work{working: 1, tasks: taskCount{2, 5}}, true},
		{workRepeat - time.Second, work{working: 1, tasks: taskCount{2, 5}}, false},
		{time.Second, work{working: 1, tasks: taskCount{2, 5}}, true},
		{time.Second, work{working: 2}, true},
		{time.Second, work{working: 3}, true},
		{time.Second, work{working: 4}, true},
		{time.Second, work{working: 5}, false},
		{time.Second, work{}, true},
		{time.Second, work{working: 1}, false},
		{workBetween, work{working: 1}, true},
		{time.Second, work{}, true},
		{24 * time.Hour, work{}, false},
	} {
		if got := hears(step.after, step.work); got != step.hears {
			t.Fatalf("step %d: phones hear it: %t", index, got)
		}
	}
}

func TestWorkThatGoesOnAfterARestartIsSaidToGoOn(t *testing.T) {
	t.Parallel()
	news, began := newWorkNews(), time.Now()
	for index, step := range []struct {
		work   work
		goesOn string
	}{{work{working: 1}, "true"}, {work{working: 2}, "true"}, {work{}, ""}, {work{working: 1}, ""}} {
		now := began.Add(time.Duration(index) * time.Minute)
		if !news.isDue(step.work, now) {
			t.Fatalf("step %d is not told", index)
		}
		if told := news.tell(step.work, now); told["goesOn"] != step.goesOn {
			t.Fatalf("step %d: %v", index, told)
		}
	}
	if news.begun != began.Add(3*time.Minute) {
		t.Fatalf("the work began at %s", news.begun)
	}
}

func TestAQuestionToNobodyInParticularIsNotAtWork(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.answersQuestions()
	b.deliver(b.question("How long do eggs boil?").ID, state(1, 1, stateWorking))
	b.wantWork(newWorkNews(), map[string]string{"atWork": "0"})
}

func TestAnAgentThatWaitsForAUsageLimitIsNotAtWork(t *testing.T) {
	t.Parallel()
	now := time.Now()
	later := now.Add(time.Hour)
	news := newWorkNews()
	news.presences.look([]string{workshop}, []string{workshop}, nil, now)
	for name, session := range map[string]store.AgentSession{
		"held":       {NodeID: workshop, State: stateStarting, Continues: continuesLimit, ContinueAt: &later},
		"unlaunched": {NodeID: workshop, State: stateStarting, BegunBy: "plan", Run: 1},
	} {
		if news.presences.countsAsAtWork(session, now) {
			t.Errorf("a session that is %s counts as at work", name)
		}
	}
	if !news.presences.countsAsAtWork(store.AgentSession{NodeID: workshop, State: stateWorking}, now) {
		t.Error("a session that works does not count")
	}
}
