//go:build darwin || linux

package agents_test

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (s *system) waitForMessage(id, text string) {
	s.t.Helper()
	until.True(s.t, "the agent says "+text, func() bool {
		said := messages(s.timeline(id))
		return len(said) > 0 && said[len(said)-1] == text
	})
}

func TestAChangeOfTheSettingsOutlivesTheAgent(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	for provider, wanted := range map[string]string{
		"claude": "opus high acceptEdits",
		"codex":  "opus high on-request workspace-write",
	} {
		id := s.start("say ready", target("workshop", provider, computer.Folder(provider)))[0].ID
		s.waitForState(id, "idle")
		var changed agents.AgentSession
		change := map[string]any{"model": "opus", "effort": "high", "approvalPolicy": "edit"}
		coretest.WantStatus(t, s.request(http.MethodPatch, "/agent-sessions/"+id+"/settings", change, &changed), http.StatusOK)
		if changed.Model != "opus" || changed.Effort != "high" || changed.ApprovalPolicy != "edit" || changed.BegunPolicy != "ask" {
			t.Fatalf("%s: the session is %+v", provider, changed)
		}
		coretest.WantStatus(t, s.say(id, "settings"), http.StatusAccepted)
		s.waitForMessage(id, wanted)
		until.True(t, provider+" names what it runs", func() bool {
			session := s.waitForState(id, "idle")
			return session.RunningModel == "opus" && session.RunningEffort == "high"
		})
		if !slices.ContainsFunc(s.timeline(id), func(event agents.AgentEvent) bool {
			return event.Detail == "changed to opus, high effort, changes files on its own"
		}) {
			t.Fatalf("%s: the change does not show", provider)
		}
		coretest.WantStatus(t, s.request(http.MethodPost, "/agent-sessions/"+id+"/stop", nil, nil), http.StatusAccepted)
		s.waitForState(id, "stopped")
		coretest.WantStatus(t, s.say(id, "settings\nsay again"), http.StatusAccepted)
		s.waitForMessage(id, "again")
		if said := messages(s.timeline(id)); said[len(said)-2] != wanted {
			t.Fatalf("%s: started again it has %q", provider, said)
		}
	}
}

func TestAPhoneSeesTheRoomTheCommandsAndTheFiles(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	parts := map[string]agents.AgentRoomParts{"codex": {Parts: []agents.AgentRoomPart{}}, "claude": {Size: agenttest.RoomSize, Parts: []agents.AgentRoomPart{
		{Kind: "messages", Tokens: 110_000}, {Kind: "results", Tokens: 31_000}, {Kind: "files", Tokens: 9_000}, {Kind: "memory", Tokens: 4_000},
		{Kind: "tools", Tokens: 13_000}, {Kind: "instructions", Tokens: 3_000}, {Kind: "other", Tokens: 500}, {Kind: "reserve", Tokens: 33_000},
	}}}
	for provider, mention := range map[string]string{"claude": "@secret-plan.md", "codex": "secret-plan.md"} {
		folder := computer.Folder(provider)
		if err := os.WriteFile(filepath.Join(folder, "secret-plan.md"), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		id := s.start("spend 150000", target("workshop", provider, folder))[0].ID
		if room := s.waitForState(id, "idle").Room; room == nil || room.Used != 150_000 || room.Size != agenttest.RoomSize {
			t.Fatalf("%s: the room is %+v", provider, room)
		}
		var filled agents.AgentRoomParts
		coretest.WantStatus(t, s.get("/agent-sessions/"+id+"/room", &filled), http.StatusOK)
		if !reflect.DeepEqual(filled, parts[provider]) {
			t.Fatalf("%s: the room is filled with %+v", provider, filled)
		}
		coretest.WantStatus(t, s.say(id, "/compact"), http.StatusAccepted)
		until.True(t, provider+" made room", func() bool {
			session := s.waitForState(id, "idle")
			return session.Room != nil && session.Room.Used < 10_000
		})
		var commands agents.AgentCommandList
		coretest.WantStatus(t, s.get("/agent-sessions/"+id+"/commands", &commands), http.StatusOK)
		if !slices.ContainsFunc(commands.Items, func(command agents.AgentCommand) bool { return command.Name == "only-"+provider }) {
			t.Fatalf("%s: the commands are %+v", provider, commands.Items)
		}
		var files agents.AgentFileList
		coretest.WantStatus(t, s.get("/agent-sessions/"+id+"/files?query=plan", &files), http.StatusOK)
		if len(files.Items) != 1 || files.Items[0].Path != "secret-plan.md" || files.Items[0].Insert != mention {
			t.Fatalf("%s: the files are %+v", provider, files.Items)
		}
	}
	if strings.Contains(s.log.String(), "secret") {
		t.Fatal("the log names a file")
	}
}

type speechlessExecutor struct {
	node.Executor

	changed chan struct{}
	once    *sync.Once
}

func (e speechlessExecutor) Handlers(caller node.Caller) map[string]nodelink.Handler {
	handlers := e.Executor.Handlers(caller)
	adjust := handlers[nodelink.MethodAgentAdjust]
	handlers[nodelink.MethodAgentAdjust] = func(ctx context.Context, body json.RawMessage, stream *nodelink.Stream) (any, error) {
		answer, err := adjust(ctx, body, stream)
		e.once.Do(func() {
			close(e.changed)
			<-ctx.Done()
		})
		return answer, err
	}
	return handlers
}

func TestAChangeWhoseAnswerIsLostShowsAfterTheLinkIsBack(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	for provider, want := range map[string]string{"claude": "opus high acceptEdits", "codex": "opus high on-request workspace-write"} {
		t.Run(provider, func(t *testing.T) {
			s := newSystem(t)
			changed := make(chan struct{})
			s.adapt = func(executor node.Executor) node.Executor {
				return speechlessExecutor{Executor: executor, changed: changed, once: &sync.Once{}}
			}
			computer := agenttest.Install(t)
			s.startNode("workshop", computer)
			id := s.start("say ready", target("workshop", provider, computer.Folder("app")))[0].ID
			s.waitForState(id, "idle")
			stopped := make(chan struct{})
			go func() {
				defer close(stopped)
				<-changed
				s.stopHub()
			}()
			change := map[string]any{"model": "opus", "effort": "high", "approvalPolicy": "edit"}
			if status := s.request(http.MethodPatch, "/agent-sessions/"+id+"/settings", change, nil); status < http.StatusInternalServerError {
				t.Fatalf("the hub answered %d without an answer of the computer", status)
			}
			until.Received(t, stopped)
			s.startHub()
			until.True(t, "the hub shows what the agent may do", func() bool {
				session := s.waitForState(id, "idle")
				return session.ApprovalPolicy == "edit" && session.Model == "opus" && session.Effort == "high"
			})
			if !slices.ContainsFunc(s.timeline(id), func(event agents.AgentEvent) bool { return strings.HasPrefix(event.Detail, "changed to opus") }) {
				t.Fatal("the change does not show in the timeline")
			}
			coretest.WantStatus(t, s.say(id, "settings"), http.StatusAccepted)
			s.waitForMessage(id, want)
		})
	}
}
