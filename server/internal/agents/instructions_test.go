package agents

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"reflect"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const instructionsOfApp = "/agent-instructions?nodeId=" + workshop + "&directory=%2Fwork%2Fapp"

func TestInstructionsAreReadFromTheComputer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.fixture.Nodes.Handlers[nodelink.MethodAgentInstructions] = func(_ string, parameters any) (any, error) {
		if parameters != (nodelink.AgentInstructionsWanted{Directory: "/work/app"}) {
			t.Errorf("the node was asked for %+v", parameters)
		}
		return nodelink.AgentInstructions{Files: []nodelink.AgentInstructionFile{
			{Name: "CLAUDE.md", Path: "/work/app/CLAUDE.md", Text: "Use tabs.", Version: "one"},
			{Name: "AGENTS.md", Personal: true, Path: "/home/me/AGENTS.md", Obstacle: "a reason of tomorrow"},
			{Name: "id_ed25519", Path: "/home/me/id_ed25519", Text: "private"},
		}}, nil
	}
	response := b.phone.Get(instructionsOfApp)
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if kept := response.Header().Get("Cache-Control"); kept != privateAnswer {
		t.Fatalf("the answer may be kept: %q", kept)
	}
	want := []AgentInstructionFile{
		{Name: "CLAUDE.md", Path: "/work/app/CLAUDE.md", Text: "Use tabs.", Version: "one"},
		{Name: "AGENTS.md", Personal: true, Path: "/home/me/AGENTS.md", Obstacle: "unreadable"},
	}
	if list := coretest.Decode[AgentInstructionList](t, response.Body.Bytes()); !reflect.DeepEqual(list.Items, want) {
		t.Fatalf("the phone received %+v", list.Items)
	}
}

func TestInstructionsAreSavedOnlyAsTheyWereRead(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	saved, failure := true, error(nil)
	var asked any
	b.fixture.Nodes.Handlers[nodelink.MethodAgentSaveInstructions] = func(_ string, parameters any) (any, error) {
		asked = parameters
		return nodelink.AgentInstructionsSaved{Saved: saved}, failure
	}
	change := map[string]any{"nodeId": workshop, "directory": "/work/app", "name": "CLAUDE.md", "version": "one", "text": "Use spaces."}
	coretest.WantStatus(t, b.phone.Put("/agent-instructions", change).Code, http.StatusNoContent)
	if asked != (nodelink.AgentInstructionsChange{Directory: "/work/app", Name: "CLAUDE.md", Version: "one", Text: "Use spaces."}) {
		t.Fatalf("the node was asked for %+v", asked)
	}
	saved = false
	coretest.WantStatus(t, b.phone.Put("/agent-instructions", change).Code, http.StatusPreconditionFailed)
	failure = nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown")
	coretest.WantStatus(t, b.phone.Put("/agent-instructions", change).Code, http.StatusConflict)
	failure = errors.New("broken")
	change["name"] = ".env"
	coretest.WantStatus(t, b.phone.Put("/agent-instructions", change).Code, http.StatusUnprocessableEntity)
}

func TestALateAnswerIsNotedAsOneThatMayHaveSavedInstructions(t *testing.T) {
	t.Parallel()
	for name, known := range map[string]struct {
		saved bool
		err   error
		want  core.Outcome
	}{
		"saved":          {saved: true, want: core.Succeeded},
		"changed since":  {want: core.Failed},
		"refused":        {err: nodelink.Errorf(nodelink.CodeInternal, "no room"), want: core.Failed},
		"never sent":     {err: nodelink.ErrNeverSent, want: core.Failed},
		"gone meanwhile": {err: nodelink.ErrDisconnected, want: core.Unanswered},
		"too late":       {err: context.DeadlineExceeded, want: core.Unanswered},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			b.fixture.Nodes.Handlers[nodelink.MethodAgentSaveInstructions] = func(string, any) (any, error) {
				return nodelink.AgentInstructionsSaved{Saved: known.saved}, known.err
			}
			b.phone.Put("/agent-instructions", map[string]any{"nodeId": workshop, "name": "CLAUDE.md", "text": "Use tabs."})
			want := []coretest.AuditEntry{{Action: instructionsAction, Target: workshop, Outcome: known.want}}
			if entries := b.fixture.Audit.Entries(); !reflect.DeepEqual(entries, want) {
				t.Fatalf("the audit log holds %+v, want %+v", entries, want)
			}
		})
	}
}

func TestInstructionsBelongToAPerson(t *testing.T) {
	t.Parallel()
	nobody := coretest.Serve(t, newBench(t).service, identity.Caller{DeviceID: "tagged"})
	coretest.WantStatus(t, nobody.Get("/agent-instructions?nodeId="+url.QueryEscape(workshop)).Code, http.StatusForbidden)
	coretest.WantStatus(t, nobody.Put("/agent-instructions", map[string]any{"nodeId": workshop, "name": "CLAUDE.md", "text": ""}).Code, http.StatusForbidden)
}
