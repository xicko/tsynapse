package agents

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type forkingNode struct {
	mutex    sync.Mutex
	checked  []nodelink.AgentForkCheck
	started  []nodelink.AgentStart
	obstacle string
}

func (b *bench) forks() *forkingNode {
	node := &forkingNode{}
	b.fixture.Nodes.Handlers[nodelink.MethodAgentCheckFork] = func(_ string, parameters any) (any, error) {
		asked, _ := parameters.(nodelink.AgentForkCheck)
		node.mutex.Lock()
		defer node.mutex.Unlock()
		node.checked = append(node.checked, asked)
		return nodelink.AgentForkChecked{Obstacle: node.obstacle}, nil
	}
	b.fixture.Nodes.Handlers[nodelink.MethodAgentStartForked] = func(_ string, parameters any) (any, error) {
		asked, _ := parameters.(nodelink.AgentStart)
		node.mutex.Lock()
		defer node.mutex.Unlock()
		node.started = append(node.started, asked)
		started := nodelink.AgentStarted{Instance: instance}
		if asked.Worktree != nil {
			started.Worktree = &nodelink.AgentWorktree{Directory: apartFolder + "9", Branch: "agent-fix-9"}
		}
		return started, nil
	}
	return node
}

func answered(number int64, conversation, at string) nodelink.AgentEvent {
	event := state(number, 1, stateIdle)
	if at != "" {
		event.Place = &nodelink.AgentAnswerPlace{Conversation: conversation, At: at}
	}
	return event
}

func (b *bench) twoAnswers(id string) (first, second int64) {
	b.t.Helper()
	b.deliver(id,
		nodelink.AgentEvent{Number: 1, Run: 1, Kind: kindPrompt, Text: "begin"}, state(2, 1, stateWorking), said(3, "apple"), answered(4, "talk", "one"),
		nodelink.AgentEvent{Number: 5, Run: 1, Kind: kindPrompt, Text: "go on"}, state(6, 1, stateWorking), said(7, "banana"), answered(8, "", ""),
	)
	for _, event := range b.events(id) {
		if event.Kind == kindMessage {
			first, second = second, event.Sequence
		}
	}
	return first, second
}

func (b *bench) forkFrom(id string, sequence int64, prompt string, headers ...any) *httptest.ResponseRecorder {
	return b.phone.Post("/agent-sessions/"+id+"/forks", append([]any{map[string]any{"sequence": sequence, "prompt": prompt}}, headers...)...)
}

func (b *bench) forkPoint(id string, sequence int64) AgentForkPoint {
	b.t.Helper()
	response := b.phone.Get("/agent-sessions/" + id + "/fork-points/" + strconv.FormatInt(sequence, 10))
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentForkPoint](b.t, response.Body.Bytes())
}

func (b *bench) count() int {
	b.t.Helper()
	response := b.phone.Get("/agent-sessions")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return len(coretest.Decode[AgentSessionList](b.t, response.Body.Bytes()).Items)
}

func TestANewSessionGoesOnFromAnAnswer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.makesWorktrees()
	node := b.forks()
	wanted := apart()
	wanted["model"], wanted["effort"] = "opus", "high"
	response := b.laptop.Post("/agent-sessions", map[string]any{"prompt": "fix it", "title": "Fix", "approvalPolicy": "edit", "targets": []map[string]any{wanted}})
	coretest.WantStatus(t, response.Code, http.StatusCreated)
	source := coretest.Decode[AgentSessionList](t, response.Body.Bytes()).Items[0]
	first, second := b.twoAnswers(source.ID)
	before := outline(b.events(source.ID))

	answer := b.forkFrom(source.ID, first, "another way", "Idempotency-Key: one-new-session")
	coretest.WantStatus(t, answer.Code, http.StatusCreated)
	made := coretest.Decode[AgentSession](t, answer.Body.Bytes())
	if made.Model != "opus" || made.Effort != "high" || made.ApprovalPolicy != "edit" || made.Directory != source.Directory || made.NodeID != workshop ||
		made.Provider != "claude" || made.Title != "Fix" || made.Prompt != "another way" || made.CreatedBy != phone.DeviceID {
		t.Errorf("the new session is %+v", made)
	}
	if made.ForkedFrom == nil || *made.ForkedFrom != (AgentForkLink{SessionID: source.ID, Sequence: first, Title: "Fix"}) {
		t.Errorf("the new session comes from %+v", made.ForkedFrom)
	}
	if made.ProjectID != source.ProjectID || made.Role != "" {
		t.Errorf("the new session is %q in %s instead of %s", made.Role, made.ProjectID, source.ProjectID)
	}
	b.wantManager(source.ProjectID, source.ID)
	start := node.started[0]
	if *start.Fork != (nodelink.AgentFork{SessionID: source.ID, Conversation: "talk", At: "one"}) || start.ResumeToken != "" || start.Prompt != "another way" ||
		*start.Worktree != (nodelink.AgentWorktreeWish{Name: "Fix", From: "agent-fix-12345678", Of: source.ID}) {
		t.Errorf("the node was asked for %+v from %+v in %+v", start, start.Fork, start.Worktree)
	}
	if !node.checked[0].Worktree || node.checked[0].Fork != *start.Fork {
		t.Errorf("the node checked %+v", node.checked[0])
	}
	old := b.session(source.ID)
	if len(old.Forks) != 1 || old.Forks[0] != (AgentForkLink{SessionID: made.ID, Sequence: first, Title: "Fix"}) || old.ForkedFrom != nil || old.State != stateIdle {
		t.Errorf("the old session shows %+v and is %s", old.Forks, old.State)
	}
	if after := outline(b.events(source.ID)); len(after) != len(before) {
		t.Errorf("the old session changed to %q", after)
	}

	again := b.forkFrom(source.ID, first, "another way", "Idempotency-Key: one-new-session")
	coretest.WantStatus(t, again.Code, http.StatusCreated)
	if coretest.Decode[AgentSession](t, again.Body.Bytes()).ID != made.ID || len(node.started) != 1 {
		t.Error("the same request started a second session")
	}
	coretest.WantStatus(t, b.forkFrom(source.ID, second, "another way", "Idempotency-Key: one-new-session").Code, http.StatusConflict)

	coretest.WantStatus(t, b.forkFrom(source.ID, second, "go on").Code, http.StatusCreated)
	if newest := *node.started[1].Fork; newest != (nodelink.AgentFork{SessionID: source.ID, Conversation: "token", Newest: true}) {
		t.Errorf("the newest answer of an older computer is %+v", newest)
	}

	b.deliver(made.ID, state(1, 1, stateIdle), state(2, 1, stateStopped))
	b.deliver(source.ID, state(9, 1, stateStopped))
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+made.ID+"/messages", map[string]any{"text": "more"}).Code, http.StatusAccepted)
	if late := b.session(made.ID); late.ForkedFrom == nil || len(node.started) != 2 {
		t.Errorf("a later run began from the answer again: %+v", node.started)
	}
	b.ends(made.ID)
	coretest.WantStatus(t, b.phone.Delete("/agent-sessions/"+source.ID).Code, http.StatusNoContent)
	if orphan := b.session(made.ID); orphan.ForkedFrom != nil {
		t.Errorf("the new session leads to a deleted one: %+v", orphan.ForkedFrom)
	}
}

func TestNothingStartsWhenNoSessionCanGoOn(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	node := b.forks()
	source := b.startOne()
	first, second := b.twoAnswers(source.ID)
	refused := func(sequence int64, obstacle string) {
		t.Helper()
		if point := b.forkPoint(source.ID, sequence); point.Obstacle != obstacle {
			t.Errorf("answer %d has the obstacle %q, want %q", sequence, point.Obstacle, obstacle)
		}
		if answer := b.forkFrom(source.ID, sequence, "go on"); answer.Code != http.StatusConflict ||
			coretest.Decode[struct{ Type string }](t, answer.Body.Bytes()).Type != "urn:tsynapse:"+cannotFork {
			t.Errorf("%s: the answer is %d %s", obstacle, answer.Code, answer.Body.Bytes())
		}
	}
	for _, obstacle := range []string{nodelink.ForkObstacleGone, nodelink.ForkObstacleNewest, nodelink.ForkObstacleProgram, nodelink.ForkObstacleRemoved} {
		node.obstacle = obstacle
		refused(first, obstacle)
	}
	node.obstacle = "something new"
	refused(first, forkUnknown)
	node.obstacle = ""

	b.deliver(source.ID, nodelink.AgentEvent{Number: 9, Run: 1, Kind: kindPrompt, Text: "more"}, state(10, 1, stateWorking), said(11, "cherry"))
	third := b.session(source.ID).LastSequence
	refused(third, forkWorking)
	refused(second, forkUnknown)
	if point := b.forkPoint(source.ID, first); point.Obstacle != "" {
		t.Errorf("an earlier answer waits for the turn: %+v", point)
	}
	stopped := state(12, 1, stateIdle)
	stopped.Interrupted, stopped.Detail = true, "stopped"
	b.deliver(source.ID, stopped)
	refused(third, forkUnknown)

	for _, sequence := range []int64{first - 1, 999} {
		coretest.WantStatus(t, b.forkFrom(source.ID, sequence, "go on").Code, http.StatusNotFound)
	}
	coretest.WantStatus(t, b.forkFrom(source.ID, first, "  ").Code, http.StatusUnprocessableEntity)
	delete(b.fixture.Nodes.Handlers, nodelink.MethodAgentCheckFork)
	b.answerWith(nodelink.MethodAgentCheckFork, nil, nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown"))
	if answer := b.forkFrom(source.ID, first, "go on"); answer.Code != http.StatusConflict || coretest.Decode[struct{ Type string }](t, answer.Body.Bytes()).Type != "urn:tsynapse:"+olderNode {
		t.Errorf("an older computer answers %d %s", answer.Code, answer.Body.Bytes())
	}
	b.answerWith(nodelink.MethodAgentCheckFork, nil, nodelink.ErrDisconnected)
	coretest.WantStatus(t, b.forkFrom(source.ID, first, "go on").Code, http.StatusServiceUnavailable)
	if b.count() != 1 || len(node.started) != 0 {
		t.Errorf("there are %d sessions, and the node started %+v", b.count(), node.started)
	}
}
