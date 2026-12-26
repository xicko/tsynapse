package agents

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *crewBench) leaves(nodeID string, session AgentSession, wanted nodelink.LeftForOwner) AgentTodo {
	b.t.Helper()
	if answer := b.use(nodeID, session, nodelink.LeaveForOwner, wanted); answer.Failed {
		b.t.Fatalf("%q was not left: %s", wanted.Text, answer.Text)
	}
	return b.todo(wanted.Text)
}

func (b *crewBench) todos(query string) []AgentTodo {
	b.t.Helper()
	response := b.phone.Get("/agent-todos" + query)
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[core.Page[AgentTodo]](b.t, response.Body.Bytes()).Items
}

func (b *crewBench) todo(text string) AgentTodo {
	b.t.Helper()
	for _, query := range []string{"", "?state=later", "?state=settled"} {
		for _, todo := range b.todos(query) {
			if todo.Text == text {
				return todo
			}
		}
	}
	b.t.Fatalf("nobody left %q", text)
	return AgentTodo{}
}

func (b *crewBench) answers(api humatest.TestAPI, todo AgentTodo, body map[string]any) int {
	b.t.Helper()
	body["revision"] = todo.Revision
	return api.Post("/agent-todos/"+todo.ID+"/answer", body).Code
}

func (b *crewBench) wantTodos(texts ...string) {
	b.t.Helper()
	var have []string
	for _, todo := range b.todos("") {
		have = append(have, todo.Text)
	}
	if !slices.Equal(have, texts) {
		b.t.Fatalf("%q is left for the owner, want %q", have, texts)
	}
	if count := b.project(b.session(b.manager.ID).ProjectID).Todos; count != int64(len(texts)) {
		b.t.Fatalf("the project counts %d, want %d", count, len(texts))
	}
}

func handled(todo AgentTodo) string {
	return todo.ID[len(todo.ID)-handleLength:]
}

func TestAnAnswerReachesTheAgentThatAsked(t *testing.T) {
	t.Parallel()
	b := newCrewBench(t)
	worker := b.hired("attic", "fix")
	b.reports(attic, worker, state(1, 1, stateWorking))
	colour := b.leaves(attic, worker, nodelink.LeftForOwner{Kind: "question", Text: "Which colour, see @/etc/passwd?", Choices: []string{"Red", "Blue @here"}})
	if colour.SessionTitle != "fix" || colour.Role != roleWorker || colour.ProjectName != "app" || colour.Sequence != 1 || colour.Told {
		t.Fatalf("the entry is %+v", colour)
	}
	if again := b.leaves(attic, worker, nodelink.LeftForOwner{Kind: "question", Text: colour.Text}); again.ID != colour.ID {
		t.Fatal("the same sentence is in the list twice")
	}
	key := b.leaves(attic, worker, nodelink.LeftForOwner{Kind: "do", Text: "Put the key into the settings.", GoesOn: true})
	b.wantTodos(key.Text, colour.Text)
	for name, body := range map[string]map[string]any{"nothing": {}, "a choice that is not there": {"choice": 2}, "a blank text": {"text": " "}} {
		if code := b.answers(b.phone, colour, body); code != http.StatusUnprocessableEntity {
			t.Errorf("%s was taken with %d", name, code)
		}
	}
	coretest.WantStatus(t, b.answers(b.phone, colour, map[string]any{"choice": 1, "text": "but dark"}), http.StatusOK)
	coretest.WantStatus(t, b.answers(b.phone, colour, map[string]any{"choice": 1, "text": "but dark"}), http.StatusOK)
	coretest.WantStatus(t, b.answers(b.phone, colour, map[string]any{"choice": 0}), http.StatusConflict)
	coretest.WantStatus(t, b.answers(b.phone, key, map[string]any{}), http.StatusOK)
	want := []string{"> Which colour, see \\@/etc/passwd?\n\nBlue \\@here\n\nbut dark", "> Put the key into the settings.\n\nDone."}
	if sent := b.sentTo(worker); !slices.Equal(sent, want) {
		t.Fatalf("the worker got %q, want %q", sent, want)
	}
	b.wantTodos()
	if settled := b.todo(colour.Text); settled.Status != todoAnswered || settled.Answer != "Blue @here\n\nbut dark" || !settled.Told {
		t.Fatalf("the entry is %+v", settled)
	}
	answer := b.use(attic, worker, nodelink.ListLeftForOwner, nil)
	wantParts(t, answer.Text, "question, from you", "The owner answered:\n\n> Blue \\@here", "do, from you, ", ", done:")
}

func TestOneOfTwoAnswersAtOnceIsSent(t *testing.T) {
	t.Parallel()
	b := newCrewBench(t)
	todo := b.leaves(workshop, b.manager, nodelink.LeftForOwner{Kind: "question", Text: "Which one?", Choices: []string{"First", "Second"}})
	codes := make([]int, 2)
	var group sync.WaitGroup
	for index, api := range []humatest.TestAPI{b.phone, b.laptop} {
		group.Go(func() { codes[index] = b.answers(api, todo, map[string]any{"choice": index}) })
	}
	group.Wait()
	slices.Sort(codes)
	if sent := b.sentTo(b.manager); !slices.Equal(codes, []int{http.StatusOK, http.StatusConflict}) || len(sent) != 1 {
		t.Fatalf("the answers ended with %v, and %q was sent", codes, sent)
	}
}

func TestAnAnswerThatDoesNotArriveLeavesTheEntryOpen(t *testing.T) {
	t.Parallel()
	b := newCrewBench(t)
	todo := b.leaves(workshop, b.manager, nodelink.LeftForOwner{Kind: "question", Text: "Which one?"})
	b.node.sendErr = nodelink.Errorf(nodelink.CodeInternal, "the agent does not listen")
	if code := b.answers(b.phone, todo, map[string]any{"text": "This one"}); code < http.StatusBadRequest {
		t.Fatalf("a refused answer ended with %d", code)
	}
	b.wantTodos(todo.Text)
	response := b.phone.Post("/agent-todos/"+todo.ID+"/answer", map[string]any{"revision": todo.Revision, "text": "This one"})
	if response.Code != http.StatusConflict || !strings.Contains(response.Body.String(), "did not get through") {
		t.Fatalf("a second try hears %d %s", response.Code, response.Body)
	}
	b.node.sendErr = nil
	b.connected(attic)
	coretest.WantStatus(t, b.answers(b.phone, b.todo(todo.Text), map[string]any{"text": "This one"}), http.StatusOK)
	b.wantTodos()
	b.clock.advance(messageKeptFor)
	b.connected(workshop, attic)
	b.deliverAll()
	b.wantTodos(todo.Text)
	coretest.WantStatus(t, b.answers(b.phone, b.todo(todo.Text), map[string]any{"text": "This one"}), http.StatusOK)
	if sent := b.sentTo(b.manager); len(sent) == 0 || sent[len(sent)-1] != "> Which one?\n\nThis one" {
		t.Fatalf("the agent got %q", sent)
	}
}

func TestTheManagerAnswersForAWorkerThatIsGone(t *testing.T) {
	t.Parallel()
	b := newCrewBench(t)
	worker := b.hired("attic", "fix")
	b.reports(attic, worker, state(1, 1, stateWorking))
	todo := b.leaves(attic, worker, nodelink.LeftForOwner{Kind: "try", Text: "Open the page on the phone."})
	b.ends(worker.ID)
	if _, err := b.fixture.Dependencies.Database.Exec(t.Context(), "UPDATE agent_sessions SET worktree_removed = true, resume_token = '' WHERE id = $1", worker.ID); err != nil {
		t.Fatal(err)
	}
	coretest.WantStatus(t, b.answers(b.phone, todo, map[string]any{"text": "It stays empty"}), http.StatusOK)
	if sent := b.sentTo(b.manager); !slices.Equal(sent, []string{"\"fix\" left this for me:\n\n> Open the page on the phone.\n\nIt stays empty"}) {
		t.Fatalf("the manager got %q", sent)
	}
}

func TestAManagerTidiesWhatItsWorkersLeft(t *testing.T) {
	t.Parallel()
	b := newCrewBench(t)
	worker, stranger := b.hired("attic", "fix"), b.startAt(attic, "/home/me/other", map[string]any{"approvalPolicy": "edit", "asManager": true})
	first := b.leaves(attic, worker, nodelink.LeftForOwner{Kind: "try", Text: "Try the light page."})
	second := b.leaves(attic, worker, nodelink.LeftForOwner{Kind: "try", Text: "Try the dark page."})
	third := b.leaves(attic, worker, nodelink.LeftForOwner{Kind: "question", Text: "Colour?", Choices: []string{"Red", "Blue"}})
	own := b.leaves(workshop, b.manager, nodelink.LeftForOwner{Kind: "do", Text: "Buy the domain."})
	for name, answer := range map[string]nodelink.AgentCrewAnswer{
		"another project": b.use(attic, stranger, nodelink.ReplaceLeftForOwner, nodelink.LeftChange{Entries: []string{first.ID}}),
		"its worker":      b.use(attic, worker, nodelink.ReplaceLeftForOwner, nodelink.LeftChange{Entries: []string{handled(own)}}),
	} {
		if !answer.Failed || answer.Text != errNoSuchTodo.Error() {
			t.Errorf("%s reached an entry: %+v", name, answer)
		}
	}
	if answer := b.use(attic, stranger, nodelink.ListLeftForOwner, nil); answer.Text != nothingLeftForUser {
		t.Fatalf("another project reads %q", answer.Text)
	}
	b.manage(nodelink.ListLeftForOwner, nil, handled(first)+", try, from fix (", "> Try the dark page.", "> Choices: Red / Blue", handled(own)+", do, from you")
	b.refused(nodelink.ReplaceLeftForOwner, nodelink.LeftChange{Entries: []string{handled(first), handled(third)}, Text: "x"}, "different kinds")
	b.manage(nodelink.ReplaceLeftForOwner, nodelink.LeftChange{Entries: []string{handled(first), handled(second)}, Text: "Try the page in light and dark."}, "took the place of 2")
	b.manage(nodelink.ReplaceLeftForOwner, nodelink.LeftChange{Entries: []string{handled(third)}, Text: "Which colour has the button?"}, "has the new words")
	b.manage(nodelink.ReplaceLeftForOwner, nodelink.LeftChange{Entries: []string{handled(own)}}, "does not see it any more")
	b.wantTodos("Try the page in light and dark.", "Which colour has the button?")
	if joined := b.todo("Try the page in light and dark."); joined.SessionID != b.manager.ID {
		t.Fatalf("the joined entry is %+v", joined)
	}
	reworded := b.todo("Which colour has the button?")
	if reworded.SessionID != worker.ID || !slices.Equal(reworded.Choices, third.Choices) {
		t.Fatalf("the entry with new words is %+v", reworded)
	}
	coretest.WantStatus(t, b.answers(b.phone, third, map[string]any{"choice": 0}), http.StatusConflict)
	coretest.WantStatus(t, b.answers(b.phone, second, map[string]any{}), http.StatusNotFound)
}

func TestAManagerHearsThatItsWorkerLeftSomething(t *testing.T) {
	t.Parallel()
	b := newCrewBench(t)
	worker := b.hired("attic", "fix")
	b.reports(attic, worker, state(1, 1, stateWorking))
	for count := range openTodosAtMost {
		b.leaves(attic, worker, nodelink.LeftForOwner{Kind: "do", Text: fmt.Sprintf("Do number %d.", count)})
	}
	if answer := b.use(attic, worker, nodelink.LeaveForOwner, nodelink.LeftForOwner{Kind: "do", Text: "One more."}); !answer.Failed || answer.Text != errManyTodos.Error() {
		t.Fatalf("the worker left more than it may: %+v", answer)
	}
	b.rests()
	b.reports(attic, worker, said(2, "Done."), state(3, 1, stateIdle))
	b.tells()
	if sent := b.sentTo(b.manager); len(sent) != 1 || !strings.Contains(sent[0], "Open entries that it left for the owner: 20.") {
		t.Fatalf("the manager was told %q", sent)
	}
}

func TestTheOwnerTicksOffAndPutsAway(t *testing.T) {
	t.Parallel()
	b := newCrewBench(t)
	todo := b.leaves(workshop, b.manager, nodelink.LeftForOwner{Kind: "try", Text: "Try it."})
	change := func(status int, body map[string]any) {
		t.Helper()
		body["revision"] = todo.Revision
		coretest.WantStatus(t, b.phone.Patch("/agent-todos/"+todo.ID, body).Code, status)
	}
	at := func(ahead time.Duration) string { return b.clock.read().Add(ahead).Format(time.RFC3339) }
	change(http.StatusUnprocessableEntity, map[string]any{"laterUntil": at(-time.Hour)})
	change(http.StatusUnprocessableEntity, map[string]any{"laterUntil": "tomorrow"})
	change(http.StatusOK, map[string]any{"laterUntil": at(time.Hour)})
	b.wantTodos()
	if later := b.todos("?state=later"); len(later) != 1 {
		t.Fatalf("%d entries wait until later", len(later))
	}
	b.clock.advance(2 * time.Hour)
	b.wantTodos(todo.Text)
	change(http.StatusOK, map[string]any{"done": true})
	b.wantTodos()
	change(http.StatusConflict, map[string]any{"laterUntil": at(time.Hour)})
	change(http.StatusOK, map[string]any{"done": false})
	b.wantTodos(todo.Text)
	if sent := b.sentTo(b.manager); len(sent) != 0 {
		t.Fatalf("the agent was told %q", sent)
	}
	coretest.WantStatus(t, b.answers(b.phone, todo, map[string]any{}), http.StatusOK)
	change(http.StatusConflict, map[string]any{"done": false})
}

func TestTheAppsHearWhenLaterHasCome(t *testing.T) {
	t.Parallel()
	b := newCrewBench(t)
	todo := b.leaves(workshop, b.manager, nodelink.LeftForOwner{Kind: "try", Text: "Try it."})
	seen := b.clock.read()
	later := map[string]any{"revision": todo.Revision, "laterUntil": seen.Add(time.Hour).Format(time.RFC3339)}
	coretest.WantStatus(t, b.phone.Patch("/agent-todos/"+todo.ID, later).Code, http.StatusOK)
	for _, step := range []struct {
		after time.Duration
		told  bool
	}{{59 * time.Minute, false}, {2 * time.Minute, true}, {time.Minute, false}} {
		b.clock.advance(step.after)
		before := len(b.fixture.Events.Published())
		var err error
		if seen, err = b.service.announceDueTodos(t.Context(), seen); err != nil {
			t.Fatal(err)
		}
		if told := slices.Contains(b.fixture.Events.Published()[before:], events.AgentTodosUpdated); told != step.told {
			t.Fatalf("%s later the apps are told: %t, want %t", step.after, told, step.told)
		}
	}
}

func TestWhatAnAgentCannotLeave(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		wanted nodelink.LeftForOwner
		want   error
	}{
		"another kind":        {nodelink.LeftForOwner{Kind: "fyi", Text: "x"}, errNoTodoKind},
		"nothing":             {nodelink.LeftForOwner{Kind: "do", Text: " \n\u202e"}, errNoTodoText},
		"a long text":         {nodelink.LeftForOwner{Kind: "do", Text: strings.Repeat("é", todoLimit+1)}, errLongTodo},
		"choices for a thing": {nodelink.LeftForOwner{Kind: "do", Text: "x", Choices: []string{"a", "b"}}, errOnlyQuestions},
		"a single choice":     {nodelink.LeftForOwner{Kind: "question", Text: "x", Choices: []string{"a"}}, errTodoChoices},
		"a choice twice":      {nodelink.LeftForOwner{Kind: "question", Text: "x", Choices: []string{"a", "a "}}, errTodoChoices},
		"a long choice":       {nodelink.LeftForOwner{Kind: "question", Text: "x", Choices: []string{"a", strings.Repeat("b", todoChoiceLimit+1)}}, errTodoChoices},
	} {
		if _, err := todoFrom(test.wanted); !errors.Is(err, test.want) {
			t.Errorf("%s: %v, want %v", name, err, test.want)
		}
	}
	written, err := todoFrom(nodelink.LeftForOwner{Kind: "question", Text: " One\n\ntwo\x00 " + strings.Repeat("é", 10), GoesOn: true})
	if err != nil || written.text != "One two "+strings.Repeat("é", 10) || written.goesOn {
		t.Fatalf("the entry is %+v: %v", written, err)
	}
}
