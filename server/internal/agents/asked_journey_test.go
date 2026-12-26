//go:build darwin || linux

package agents_test

import (
	"bytes"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
)

const privateQuestions = `ask [{"question":"Which private store?","header":"Store","options":[{"label":"Postgres","description":"A server"},{"label":"SQLite","description":"A file"}],"multiSelect":false},` +
	`{"question":"Which private name?","header":"Name","options":[{"label":"One","description":""},{"label":"Two","description":""}],"multiSelect":false}]`

func (s *system) reply(approvalID string, body map[string]any) int {
	s.t.Helper()
	return s.request(http.MethodPost, "/agent-approvals/"+approvalID+"/decision", body, nil)
}

func (s *system) startToPlan(prompt string, target agents.AgentTarget) agents.AgentSession {
	s.t.Helper()
	var list agents.AgentSessionList
	body := map[string]any{"prompt": prompt, "targets": []agents.AgentTarget{target}, "planFirst": true, "approvalPolicy": "edit"}
	coretest.WantStatus(s.t, s.request(http.MethodPost, "/agent-sessions", body, &list), http.StatusCreated)
	return list.Items[0]
}

func askedIn(events []agents.AgentEvent) []agents.AgentAsked {
	var asked []agents.AgentAsked
	for _, event := range events {
		if event.Asked != nil {
			asked = append(asked, *event.Asked)
		}
	}
	return asked
}

func TestAPhoneAnswersTheQuestionsOfAnAgent(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	for _, provider := range []string{"claude", "codex"} {
		id := s.start(privateQuestions+"\nsay done", target("workshop", provider, computer.Folder(provider)))[0].ID
		waiting := s.pending(1)[0]
		if waiting.Kind != "question" || len(waiting.Questions) != 2 || waiting.Questions[0].Choices[1].Label != "SQLite" {
			t.Fatalf("%s: the phone shows %+v", provider, waiting)
		}
		coretest.WantStatus(t, s.decide(waiting.ID, "allow"), http.StatusUnprocessableEntity)
		answers := []map[string]any{{"choices": []int{1}}, {"text": "private words"}}
		coretest.WantStatus(t, s.reply(waiting.ID, map[string]any{"decision": "allow", "answers": answers}), http.StatusOK)
		s.waitForState(id, "idle")
		timeline := s.timeline(id)
		if got := messages(timeline); !slices.Equal(got, []string{`answers {"Which private name?":"private words","Which private store?":"SQLite"}`, "done"}) {
			t.Fatalf("%s said %q", provider, got)
		}
		if asked := askedIn(timeline); len(asked) != 1 || asked[0].Outcome != "allowed" || len(asked[0].Questions) != 2 || asked[0].Answers[1].Text != "private words" {
			t.Fatalf("%s: the timeline shows %+v", provider, asked)
		}
	}
	if strings.Contains(s.log.String(), "private") {
		t.Fatal("the log holds a question or an answer")
	}
}

func TestAPictureGoesWithAnAnswer(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	listed := regexp.MustCompile(`Files that came with this answer:\\n- ([^"]+private\.png)`)
	for _, provider := range []string{"claude", "codex"} {
		id := s.start(privateQuestions+"\nsay done", target("workshop", provider, computer.Folder(provider)))[0].ID
		waiting := s.pending(1)[0]
		if !waiting.Questions[0].TakesAttachments {
			t.Fatalf("%s: the phone offers no pictures for %+v", provider, waiting.Questions)
		}
		first, second := s.upload("private.png", screenshot(t)), s.upload("private.png", screenshot(t))
		gone := []map[string]any{{"choices": []int{1}}, {"attachments": []string{id}}}
		coretest.WantStatus(t, s.reply(waiting.ID, map[string]any{"decision": "allow", "answers": gone}), http.StatusUnprocessableEntity)
		answers := []map[string]any{{"choices": []int{1}, "attachments": []string{first}}, {"attachments": []string{second}}}
		coretest.WantStatus(t, s.reply(waiting.ID, map[string]any{"decision": "allow", "answers": answers}), http.StatusOK)
		coretest.WantStatus(t, s.reply(waiting.ID, map[string]any{"decision": "allow", "answers": answers}), http.StatusOK)
		s.waitForState(id, "idle")
		timeline := s.timeline(id)
		found := listed.FindAllStringSubmatch(messages(timeline)[0], -1)
		if len(found) != 2 || !strings.Contains(messages(timeline)[0], "SQLite") {
			t.Fatalf("%s said %q", provider, messages(timeline))
		}
		for _, match := range found {
			if content, err := os.ReadFile(match[1]); err != nil || !bytes.Equal(content, screenshot(t)) {
				t.Fatalf("%s: the picture has %d bytes, %v", provider, len(content), err)
			}
		}
		for _, event := range timeline {
			if event.Asked != nil && (len(event.Attachments) != 2 || !slices.Equal(event.Asked.Answers[0].Attachments, []string{first})) {
				t.Fatalf("%s: the timeline shows %+v with %+v", provider, event.Asked, event.Attachments)
			}
		}
	}
	if strings.Contains(s.log.String(), "private") {
		t.Fatal("the log holds the name of a picture")
	}
}

func TestAPhoneApprovesAPlan(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	for _, provider := range []string{"claude", "codex"} {
		folder := computer.Folder(provider)
		script := "use Bash {\"command\":\"make early\"}\nplan # Private\\n1. private steps\nuse Edit {\"file_path\":\"a.txt\",\"diff\":\"x\"}\nsay done"
		id := s.startToPlan(script, target("workshop", provider, folder)).ID
		first := s.pending(1)[0]
		if first.Kind != "plan" || first.Summary != "# Private\n1. private steps" {
			t.Fatalf("%s: the phone shows %+v", provider, first)
		}
		coretest.WantStatus(t, s.reply(first.ID, map[string]any{"decision": "deny", "reason": "private wish"}), http.StatusOK)
		var second agents.AgentApproval
		until.True(t, "the agent plans again", func() bool {
			second = s.pending(1)[0]
			return second.ID != first.ID
		})
		if agenttest.Used(t, folder, "Edit") || agenttest.Used(t, folder, "Bash") || second.Summary != "# Private\n1. private steps again" {
			t.Fatalf("%s changed something before its plan was approved, or shows %q", provider, second.Summary)
		}
		coretest.WantStatus(t, s.decide(second.ID, "allow"), http.StatusOK)
		if session := s.waitForState(id, "idle"); session.Planning || !agenttest.Used(t, folder, "Edit") {
			t.Fatalf("%s did not carry the plan out: %+v", provider, session)
		}
		timeline := s.timeline(id)
		if asked := askedIn(timeline); len(asked) != 2 || asked[0].Reason != "private wish" || asked[1].Outcome != "allowed" {
			t.Fatalf("%s: the timeline shows %+v", provider, asked)
		}
		if said := messages(timeline); !slices.Contains(said, "# Private\n1. private steps") || !slices.Contains(said, "done") {
			t.Fatalf("%s said %q", provider, said)
		}
	}
	if strings.Contains(s.log.String(), "private") {
		t.Fatal("the log holds a plan or an answer")
	}
}

func TestAnOlderNodeSaysThatItCannotPlanFirst(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	s.adapt = func(executor node.Executor) node.Executor { return olderExecutor{executor} }
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	folder := computer.Folder("app")
	refused := s.startToPlan("say hello", target("workshop", "claude", folder))
	if refused.State != "failed" || !strings.Contains(refused.Failure, "Update it") {
		t.Fatalf("the session is %s: %s", refused.State, refused.Failure)
	}
	id := s.start("say ready", target("workshop", "claude", folder))[0].ID
	s.waitForState(id, "idle")
}
