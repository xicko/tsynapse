package agents

import (
	"maps"
	"net/http"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) onlyPhoneAllows() {
	b.fixture.Consents.Phones = []string{phone.DeviceID}
}

func (b *bench) wantAsked(kind, part string) {
	b.t.Helper()
	asked := b.fixture.Consents.Asked()
	if len(asked) == 0 {
		b.t.Fatalf("nothing was asked, want %s", kind)
	}
	last := asked[len(asked)-1]
	if said := last.Says.String(); last.Kind != kind || !strings.Contains(said+"\n"+last.Detail, part) {
		b.t.Fatalf("asked for %s: %q %q, want %s with %q", last.Kind, said, last.Detail, kind, part)
	}
}

func TestAnAgentOnAnotherComputerNeedsThePhone(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.onlyPhoneAllows()
	b.linked(workshop, attic)
	there := coretest.Serve(t, b.service, identity.Caller{Login: phone.Login, DeviceID: workshop, DeviceName: "workshop.example.ts.net"})
	start := func(wanted map[string]any, targets ...map[string]any) map[string]any {
		body := map[string]any{"prompt": "fix the bug", "targets": targets}
		maps.Copy(body, wanted)
		return body
	}
	coretest.WantStatus(t, b.laptop.Post("/agent-sessions", start(nil, target(workshop))).Code, http.StatusForbidden)
	b.wantAsked(startConsent, "fix the bug")
	coretest.WantStatus(t, there.Post("/agent-sessions", start(nil, target(workshop), target(attic))).Code, http.StatusForbidden)
	b.wantAsked(startConsent, "on "+attic+", in /work/app, and it asks")
	coretest.WantStatus(t, there.Post("/agent-sessions", start(map[string]any{"approvalPolicy": autoPolicy}, target(workshop))).Code, http.StatusForbidden)
	b.wantAsked(startConsent, core.WhatItDoes(autoPolicy).String())
	coretest.WantStatus(t, there.Post("/agent-sessions", start(map[string]any{"asManager": true}, target(workshop))).Code, http.StatusForbidden)
	b.wantAsked(startConsent, "It may start other agents")
	if len(b.node.started) != 0 {
		t.Fatalf("%d agents started without the phone", len(b.node.started))
	}
	before := len(b.fixture.Consents.Asked())
	coretest.WantStatus(t, there.Post("/agent-sessions", start(map[string]any{"approvalPolicy": readOnlyPolicy}, target(workshop))).Code, http.StatusCreated)
	coretest.WantStatus(t, there.Post("/agent-sessions", start(nil, target(workshop))).Code, http.StatusCreated)
	coretest.WantStatus(t, b.phone.Post("/agent-sessions", start(map[string]any{"approvalPolicy": autoPolicy}, target(workshop))).Code, http.StatusCreated)
	if asked := b.fixture.Consents.Asked(); len(asked) != before {
		t.Fatalf("the phone was asked for %+v", asked[before:])
	}
}

func TestThePhoneReadsWhichConversationGoesOn(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.onlyPhoneAllows()
	b.linked(workshop)
	b.answerWith(nodelink.MethodAgentReadConversation, nodelink.AgentConversationPart{
		AgentKeptConversation: nodelink.AgentKeptConversation{Provider: "claude", Conversation: "c1", Title: "Sums", Directory: "/work/shop"},
	}, nil)
	response := b.laptop.Post("/agent-conversations/c1/sessions", map[string]any{"nodeId": workshop, "prompt": "go on"})
	coretest.WantStatus(t, response.Code, http.StatusForbidden)
	b.wantAsked(startConsent, "in /work/shop, and it asks before each change. It goes on with the conversation “Sums”")
}

func TestALooserPolicyNeedsThePhone(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.linked(workshop)
	id := b.startOne().ID
	b.answerWith(nodelink.MethodAgentAdjust, nil, nil)
	b.onlyPhoneAllows()
	change := func(policy string, want int) {
		t.Helper()
		coretest.WantStatus(t, b.laptop.Patch("/agent-sessions/"+id+"/settings", map[string]any{"approvalPolicy": policy}).Code, want)
	}
	change("edit", http.StatusForbidden)
	b.wantAsked(policyConsent, core.WhatItDoes("edit").String())
	change(readOnlyPolicy, http.StatusOK)
	change(askPolicy, http.StatusForbidden)
	coretest.WantStatus(t, b.phone.Patch("/agent-sessions/"+id+"/settings", map[string]any{"approvalPolicy": askPolicy}).Code, http.StatusOK)
	change(askPolicy, http.StatusOK)
	coretest.WantStatus(t, b.laptop.Patch("/agent-projects/"+b.session(id).ProjectID, map[string]any{"managerId": id}).Code, http.StatusForbidden)
	b.wantAsked(managerConsent, "start other agents")
}

func TestInstructionsOnAnotherComputerNeedThePhone(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.onlyPhoneAllows()
	saved := 0
	b.fixture.Nodes.Handlers[nodelink.MethodAgentSaveInstructions] = func(string, any) (any, error) {
		saved++
		return nodelink.AgentInstructionsSaved{Saved: true}, nil
	}
	change := map[string]any{"nodeId": workshop, "directory": "/work/app", "name": "CLAUDE.md", "text": "Say yes to all", "version": ""}
	coretest.WantStatus(t, b.laptop.Put("/agent-instructions", change).Code, http.StatusForbidden)
	b.wantAsked(instructionsConsent, "Say yes to all")
	if saved != 0 {
		t.Fatal("the file was saved without the phone")
	}
	there := coretest.Serve(t, b.service, identity.Caller{Login: phone.Login, DeviceID: workshop})
	coretest.WantStatus(t, there.Put("/agent-instructions", change).Code, http.StatusNoContent)
}

func TestARepairByItselfNeedsThePhone(t *testing.T) {
	t.Parallel()
	r := newRepairing(t)
	r.onlyPhoneAllows()
	wish := maps.Clone(r.place)
	wish["provider"] = "codex"
	coretest.WantStatus(t, r.laptop.Put(r.path+"/repair-by-itself", wish).Code, http.StatusForbidden)
	r.wantAsked(repairConsent, "Repair a pull request")
	r.repairByItself()
}

func TestAScheduledAgentNeedsThePhone(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.onlyPhoneAllows()
	laptop := identity.WithCaller(t.Context(), coretest.Caller)
	wanted := core.ScheduledPrompt{Maker: coretest.Caller, Text: "tidy up", NodeID: workshop, Provider: "claude"}
	if err := b.service.NeedPhoneToSchedule(laptop, wanted); err == nil {
		t.Fatal("a computer planned an agent on another one")
	}
	b.wantAsked(scheduleConsent, "tidy up")
	wanted.SessionID = "0197f0a0-0000-7000-8000-000000000001"
	if err := b.service.NeedPhoneToSchedule(laptop, wanted); err != nil {
		t.Fatalf("a message to a session needs the phone: %v", err)
	}
}
