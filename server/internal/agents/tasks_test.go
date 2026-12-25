package agents

import (
	"net/http"
	"reflect"
	"strconv"
	"testing"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func listed(number int64, isWhole bool, items ...nodelink.AgentTask) nodelink.AgentEvent {
	return nodelink.AgentEvent{Number: number, Run: 1, Kind: "state", Tasks: &nodelink.AgentTasks{Whole: isWhole, Items: items}}
}

func (b *bench) wantTasks(id string, want *AgentTasks) {
	b.t.Helper()
	if got := b.session(id).Tasks; !reflect.DeepEqual(got, want) {
		b.t.Fatalf("the tasks are %+v, want %+v", got, want)
	}
}

func TestTheTasksOfAnAgentAreCounted(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.work()
	before := len(b.events(id))
	b.wantTasks(id, nil)
	b.deliver(id,
		listed(4, false, nodelink.AgentTask{ID: "1", Text: "Look\naround", State: nodelink.TaskPending}),
		listed(5, false, nodelink.AgentTask{ID: "2", Text: "Fix it"}, nodelink.AgentTask{ID: "3", Text: "Forget it"}),
		listed(6, false, nodelink.AgentTask{ID: "1", State: nodelink.TaskDone}, nodelink.AgentTask{ID: "2", Text: "Fix all", State: nodelink.TaskWorking}),
		listed(7, false, nodelink.AgentTask{ID: "3", State: nodelink.TaskRemoved}, nodelink.AgentTask{ID: "9", State: nodelink.TaskDone}),
		nodelink.AgentEvent{Number: 8, Run: 1, Kind: "tool", Tool: "TaskUpdate", IsTask: true},
		nodelink.AgentEvent{Number: 9, Run: 1, Kind: "result", Tool: "TaskUpdate", IsTask: true},
	)
	b.wantTasks(id, &AgentTasks{Done: 1, Total: 2, Now: "Fix all", Items: []AgentTask{{Text: "Look around", State: "done"}, {Text: "Fix all", State: "working"}}})
	if added := b.events(id)[before:]; len(added) != 0 {
		t.Fatalf("the timeline got %q", outline(added))
	}
	list := coretest.Decode[AgentSessionList](t, b.phone.Get("/agent-sessions").Body.Bytes()).Items
	if short := (&AgentTasks{Done: 1, Total: 2, Now: "Fix all"}); len(list) != 1 || !reflect.DeepEqual(list[0].Tasks, short) {
		t.Fatalf("the list has %+v", list)
	}
}

func TestAStepThatTheNodeDidNotUnderstandIsShownAndTheListStays(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.work()
	before := len(b.events(id))
	b.deliver(id,
		listed(4, true, nodelink.AgentTask{ID: "1", Text: "Look around", State: nodelink.TaskWorking}),
		nodelink.AgentEvent{Number: 5, Run: 1, Kind: "tool", Tool: "TaskUpdate", Call: "a"},
		nodelink.AgentEvent{Number: 6, Run: 1, Kind: "result", Tool: "TaskUpdate", Call: "a", Text: "Words that nobody knows"},
		listed(7, false, nodelink.AgentTask{ID: "\x00\xff", Text: "\x00\xff", State: "dreaming"}, nodelink.AgentTask{ID: "1", State: "dreaming"}),
	)
	if added := b.events(id)[before:]; len(added) != 2 || added[0].Tool != "TaskUpdate" || added[1].Text != "Words that nobody knows" {
		t.Fatalf("the timeline got %q", outline(added))
	}
	if tasks := b.session(id).Tasks; tasks == nil || tasks.Now != "Look around" || tasks.Items[0] != (AgentTask{Text: "Look around", State: "working"}) {
		t.Fatalf("the tasks are %+v", tasks)
	}
}

func TestKeptTasksThatCannotBeReadStopNothing(t *testing.T) {
	t.Parallel()
	for _, kept := range []string{``, `{}`, `"words"`, `[1]`} {
		row := store.AgentSession{Tasks: []byte(kept)}
		if tasks := tasksOf(row, true); tasks != nil {
			t.Fatalf("%q is read as %+v", kept, tasks)
		}
		made := &change{session: row}
		if err := made.takeTasks(&nodelink.AgentTasks{Items: []nodelink.AgentTask{{Text: "Look around"}}}); err != nil {
			t.Fatal(err)
		}
		if tasks := tasksOf(made.session, false); tasks == nil || tasks.Total != 1 {
			t.Fatalf("after %q the tasks are %+v", kept, tasks)
		}
	}
}

func TestAFinishedListIsGoneWithTheNextTurn(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.work()
	b.deliver(id, listed(4, true, nodelink.AgentTask{Text: "Look around", State: nodelink.TaskDone}, nodelink.AgentTask{Text: "Fix it", State: nodelink.TaskPending}), state(5, 1, stateIdle), state(6, 1, stateWorking))
	b.wantTasks(id, &AgentTasks{Done: 1, Total: 2, Items: []AgentTask{{Text: "Look around", State: "done"}, {Text: "Fix it", State: "pending"}}})
	b.deliver(id, listed(7, true, nodelink.AgentTask{Text: "Fix it", State: nodelink.TaskDone}), state(8, 1, stateIdle))
	b.wantTasks(id, &AgentTasks{Done: 1, Total: 1, Items: []AgentTask{{Text: "Fix it", State: "done"}}})
	b.deliver(id, state(9, 1, stateWorking))
	b.wantTasks(id, nil)
	b.deliver(id, listed(10, true, nodelink.AgentTask{Text: "Test it"}), listed(11, true))
	b.wantTasks(id, nil)
}

func TestANewTaskAfterAFinishedListBeginsANewOne(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.work()
	b.deliver(id,
		listed(4, false, nodelink.AgentTask{ID: "1", Text: "Look around", State: nodelink.TaskDone}),
		listed(5, false, nodelink.AgentTask{ID: "2", Text: "Fix it", State: "dreaming"}),
	)
	b.wantTasks(id, &AgentTasks{Total: 1, Items: []AgentTask{{Text: "Fix it", State: "pending"}}})
}

func TestOnlyChangedTasksAreAnnouncedAndTheirNumberIsBounded(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.work()
	many := make([]nodelink.AgentTask, 2*mostTasks)
	for index := range many {
		many[index] = nodelink.AgentTask{ID: strconv.Itoa(index), Text: "Task", State: nodelink.TaskWorking}
	}
	told := func() (count int) {
		for _, published := range b.fixture.Events.Published() {
			if published == events.AgentSessionUpdated {
				count++
			}
		}
		return count
	}
	before := told()
	b.deliver(id, listed(4, true, many...))
	if tasks := b.session(id).Tasks; tasks.Total != mostTasks || len(tasks.Items) != mostTasks {
		t.Fatalf("%d tasks are kept", tasks.Total)
	}
	b.deliver(id, listed(5, true, many...))
	if got := told() - before; got != 1 {
		t.Fatalf("the clients were told %d times", got)
	}
}

func (b *bench) runOf(id string) int64 {
	b.t.Helper()
	session, err := b.service.find(b.t.Context(), uuid.MustParse(id))
	if err != nil {
		b.t.Fatal(err)
	}
	return session.Run
}

func TestTheTaskListFollowsTheTurnsOfTheQueue(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.inTurn()
	b.queue(b.phone, id, "first")
	b.queue(b.phone, id, "second")
	b.deliver(id, listed(2, true, nodelink.AgentTask{Text: "Look around", State: nodelink.TaskDone}), state(3, 1, stateIdle))
	finished := &AgentTasks{Done: 1, Total: 1, Items: []AgentTask{{Text: "Look around", State: "done"}}}
	b.wantTasks(id, finished)

	b.refuseNext(nodelink.Errorf(nodelink.CodeNotFound, "not running"))
	b.node.startErr = func(string) error { return nodelink.Errorf(nodelink.CodeInvalid, "no such folder") }
	b.deliverAll()
	b.wantHeld(id, heldRefused)
	b.wantTasks(id, finished)

	b.refuseNext(nil)
	b.node.startErr = nil
	b.sendNow(id, b.waiting(id)[0], http.StatusAccepted)
	b.deliver(id, nodelink.AgentEvent{Number: 4, Run: b.runOf(id), Kind: "state", State: stateWorking})
	b.wantTasks(id, nil)
	b.deliver(id,
		nodelink.AgentEvent{Number: 5, Run: b.runOf(id), Kind: "state", Tasks: &nodelink.AgentTasks{Whole: true, Items: []nodelink.AgentTask{{Text: "Fix it", State: nodelink.TaskPending}}}},
		nodelink.AgentEvent{Number: 6, Run: b.runOf(id), Kind: "state", State: stateIdle},
	)
	b.deliverAll()
	b.deliver(id, nodelink.AgentEvent{Number: 7, Run: b.runOf(id), Kind: "state", State: stateWorking})
	b.wantTasks(id, &AgentTasks{Total: 1, Items: []AgentTask{{Text: "Fix it", State: "pending"}}})
}
