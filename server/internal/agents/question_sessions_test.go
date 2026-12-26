package agents

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const questionFolder = "/settings/agents/questions/"

type answeringNode struct {
	mutex   sync.Mutex
	started []nodelink.AgentStart
}

func (b *bench) answersQuestions() *answeringNode {
	node := &answeringNode{}
	b.connected(workshop)
	b.fixture.Nodes.Handlers[nodelink.MethodAgentStartQuestion] = func(_ string, parameters any) (any, error) {
		asked, _ := parameters.(nodelink.AgentStart)
		node.mutex.Lock()
		defer node.mutex.Unlock()
		node.started = append(node.started, asked)
		return nodelink.AgentStarted{Instance: instance, Directory: questionFolder + asked.SessionID}, nil
	}
	return node
}

func (b *bench) askQuestion(prompt string, headers ...any) *httptest.ResponseRecorder {
	question := map[string]any{"nodeId": workshop, "provider": "claude", "effort": "low", "question": true}
	return b.phone.Post("/agent-sessions", append([]any{map[string]any{"prompt": prompt, "targets": []map[string]any{question}}}, headers...)...)
}

func (b *bench) question(prompt string) AgentSession {
	b.t.Helper()
	response := b.askQuestion(prompt)
	coretest.WantStatus(b.t, response.Code, http.StatusCreated)
	return coretest.Decode[AgentSessionList](b.t, response.Body.Bytes()).Items[0]
}

func TestAQuestionNeedsNoFolderAndNoProject(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	node := b.answersQuestions()
	b.service.UseDeviceTools(&fakeDeviceTools{})
	b.fixture.Settings.Values.AgentPolicies = map[string]string{"claude": "auto"}
	asked := b.question("Is the desktop on?\nIf not, wake it")
	if !asked.Question || asked.Directory != "" || asked.ProjectID != "" || asked.Role != "" || asked.Title != "Is the desktop on? If not, wake it" ||
		asked.ApprovalPolicy != askPolicy || asked.Effort != "low" {
		t.Errorf("the question is %+v", asked)
	}
	if start := node.started[0]; !start.Question || start.Directory != "" || start.Crew != nodelink.CrewNone || !start.Devices || start.ApprovalPolicy != askPolicy || start.Worktree != nil {
		t.Errorf("the computer was asked for %+v", start)
	}
	if stored, err := b.service.findNamed(t.Context(), asked.ID); err != nil || stored.Directory != questionFolder+asked.ID {
		t.Errorf("the folder is %q, %v", stored.Directory, err)
	}
	b.places()
	other := b.startOne()
	if projects := b.phone.Get("/agent-projects"); len(coretest.Decode[core.Page[AgentProject]](t, projects.Body.Bytes()).Items) != 1 {
		t.Errorf("the projects are %s", projects.Body)
	}
	if found := b.listed("&question=true"); !slices.Equal(found, []string{asked.ID}) || len(b.listed("")) != 2 {
		t.Errorf("the questions are %q beside %s", found, other.ID)
	}
	b.organized(asked.ID, map[string]any{"projectId": other.ProjectID}, http.StatusConflict)
	b.organized(asked.ID, map[string]any{"role": roleManager}, http.StatusConflict)
	b.organized(asked.ID, map[string]any{"projectId": ""}, http.StatusConflict)
	if b.organize(asked.ID, map[string]any{"title": "Desktop"}).Title != "Desktop" || b.organize(asked.ID, map[string]any{"title": ""}).Title != asked.Title {
		t.Error("the name of the question does not come back")
	}
}

func TestAQuestionStaysInItsFolder(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	node := b.answersQuestions()
	b.fixture.Settings.Values.AgentPolicies = map[string]string{"claude": "read_only"}
	id := b.question("What is new?").ID
	b.deliver(id, state(1, 1, stateWorking), state(2, 1, stateStopped))
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/messages", map[string]any{"text": "And now?"}).Code, http.StatusAccepted)
	if again := node.started[1]; !again.Question || again.ResumeToken != "token" || again.SessionID != id || again.ApprovalPolicy != readOnlyPolicy {
		t.Errorf("the question went on with %+v", again)
	}
	if len(b.node.started) != 0 {
		t.Errorf("the computer was asked for a session in a folder: %+v", b.node.started)
	}
}

func TestAQuestionThatIsAskedTwiceStartsOnce(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	node := b.answersQuestions()
	const key = "Idempotency-Key: one-question"
	var ids []string
	for range 2 {
		response := b.askQuestion("Is it on?", key)
		coretest.WantStatus(t, response.Code, http.StatusCreated)
		ids = append(ids, coretest.Decode[AgentSessionList](t, response.Body.Bytes()).Items[0].ID)
	}
	b.connected()
	response := b.askQuestion("Is it on?", key)
	coretest.WantStatus(t, response.Code, http.StatusCreated)
	ids = append(ids, coretest.Decode[AgentSessionList](t, response.Body.Bytes()).Items[0].ID)
	if ids[0] != ids[1] || ids[0] != ids[2] || len(node.started) != 1 {
		t.Errorf("one question became %q in %d starts", ids, len(node.started))
	}
	coretest.WantStatus(t, b.askQuestion("Is it off?", key).Code, http.StatusConflict)
}

func TestNobodyIsAskedWhenTheComputerWentAway(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	node := b.answersQuestions()
	b.answering("n7 claude")
	b.wantOrder("", "n7 claude")
	b.connected()
	const key = "Idempotency-Key: one-question"
	coretest.WantStatus(t, b.askQuestion("Is it on?", key).Code, http.StatusServiceUnavailable)
	if len(b.listed("")) != 0 || len(node.started) != 0 {
		t.Fatal("a question to a computer that is away left a session")
	}
	b.connected(workshop)
	coretest.WantStatus(t, b.askQuestion("Is it on?", key).Code, http.StatusCreated)
}

func TestAnOlderComputerDoesNotAnswerInAWrongFolder(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.connected(workshop)
	b.fixture.Nodes.Handlers[nodelink.MethodAgentStartQuestion] = func(string, any) (any, error) {
		return nil, nodelink.Errorf(nodelink.CodeUnknownMethod, "the method is not known")
	}
	if asked := b.question("Is it on?"); asked.State != stateFailed || asked.Failure != errNoQuestions.Error() || len(b.node.started) != 0 {
		t.Errorf("the question is %+v", asked)
	}
}

func TestATargetHasAFolderOrIsAQuestion(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.connected(workshop)
	for name, target := range map[string]map[string]any{
		"no folder":              {},
		"a question in one":      {"question": true, "directory": "/work/app"},
		"a question on a branch": {"question": true, "worktreeFrom": "main"},
	} {
		target["nodeId"], target["provider"] = workshop, "claude"
		response := b.phone.Post("/agent-sessions", map[string]any{"prompt": "go", "targets": []map[string]any{target}})
		if response.Code != http.StatusUnprocessableEntity {
			t.Errorf("%s was answered with %d", name, response.Code)
		}
	}
}

func TestAnotherAgentAnswersAQuestionInAFolderOfItsOwn(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	node := b.answersQuestions()
	b.offers(nodelink.AgentProvider{Name: "claude"}, nodelink.AgentProvider{Name: "codex"})
	b.handsOver("claude", nil)
	asked := b.question("What is new?")
	b.compared(asked.ID)
	b.deliver(asked.ID, state(1, 1, stateWorking), said(2, "Much."), limited(3, stateIdle, b.reset()))
	b.handOver()
	told := b.session(asked.ID).HandOver
	if told == nil || told.ToID == "" {
		t.Fatalf("the question says %+v", told)
	}
	heir := b.session(told.ToID)
	if !heir.Question || heir.ProjectID != "" || heir.Directory != "" || heir.Title != asked.Title || heir.Provider != "codex" {
		t.Errorf("the next session is %+v", heir)
	}
	if last := node.started[len(node.started)-1]; last.SessionID != heir.ID || !last.Question || last.Directory != "" {
		t.Errorf("the computer was asked for %+v", last)
	}
}

func TestQuestionsLeaveTheListAfterAWeek(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.answersQuestions()
	old, pinned, works, project := b.question("old").ID, b.question("pinned").ID, b.question("works").ID, b.startOne().ID
	for _, id := range []string{old, pinned, project} {
		b.deliver(id, state(1, 1, stateWorking), state(2, 1, stateIdle))
	}
	b.deliver(works, state(1, 1, stateWorking))
	b.organize(pinned, map[string]any{"pinned": true})
	b.clock.advance(questionsListedFor - time.Hour)
	recent := b.question("recent").ID
	b.deliver(recent, state(1, 1, stateIdle))
	archive := func() {
		t.Helper()
		if err := b.service.archiveQuestions(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	archive()
	if archived := b.listed("&archived=true"); len(archived) != 0 {
		t.Fatalf("%q went to the archive too early", archived)
	}
	b.clock.advance(2 * time.Hour)
	archive()
	if archived := b.listed("&archived=true"); !slices.Equal(archived, []string{old}) {
		t.Errorf("the archive holds %q, want %s", archived, old)
	}
}
