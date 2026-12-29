package agents

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func (b *bench) machine() humatest.TestAPI {
	b.t.Helper()
	b.fixture.Dependencies.Config.AllowedTags = coretest.Machine.Tags
	b.serve()
	return coretest.Serve(b.t, b.service, coretest.Machine)
}

func TestAMachineStartsAndLoosensNoAgent(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	machine := b.machine()
	b.linked(workshop)
	id := b.startOne().ID
	auto := target(workshop)
	auto["approvalPolicy"] = autoPolicy

	for _, chosen := range []map[string]any{target(workshop), auto} {
		coretest.WantStatus(t, machine.Post("/agent-sessions", map[string]any{"prompt": "fix it", "targets": []map[string]any{chosen}}).Code, http.StatusForbidden)
	}
	coretest.WantStatus(t, machine.Post("/agent-sessions/"+id+"/messages", map[string]any{"text": "go on"}).Code, http.StatusForbidden)
	coretest.WantStatus(t, machine.Patch("/agent-sessions/"+id+"/settings", map[string]any{"approvalPolicy": "edit"}).Code, http.StatusForbidden)
	if got := b.session(id); len(b.starts()) != 1 || len(b.node.sent) != 0 || got.ApprovalPolicy != "ask" {
		t.Fatalf("a machine changed something: %d starts, %d messages, policy %s", len(b.starts()), len(b.node.sent), got.ApprovalPolicy)
	}
	coretest.WantStatus(t, machine.Get("/agent-sessions/"+id).Code, http.StatusOK)
	coretest.WantStatus(t, machine.Post("/agent-sessions/"+id+"/stop").Code, http.StatusAccepted)
}

func TestAMachineMayOnlySayNo(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	machine := b.machine()
	b.linked(workshop)
	asked := b.ask(b.startOne().ID)
	decision := "/agent-approvals/" + asked.id + "/decision"

	coretest.WantStatus(t, machine.Get("/agent-approvals/"+asked.id).Code, http.StatusOK)
	for _, yes := range []map[string]any{{"decision": "allow"}, {"decision": "allow", "keep": true}, {"decision": "allow", "forSession": true}} {
		coretest.WantStatus(t, machine.Post(decision, yes).Code, http.StatusForbidden)
	}
	coretest.WantStatus(t, machine.Post(decision, map[string]any{"decision": "deny"}).Code, http.StatusOK)
	if got := <-asked.result; got.Allowed {
		t.Fatalf("the computer got %+v", got)
	}
}

func TestEveryOtherChangeOfAnAgentNeedsAPerson(t *testing.T) {
	t.Parallel()
	machine := newBench(t).machine()
	open := slices.Clone(openToMachines)
	for path, item := range machine.OpenAPI().Paths {
		for method, operation := range map[string]*huma.Operation{http.MethodPost: item.Post, http.MethodPut: item.Put, http.MethodPatch: item.Patch, http.MethodDelete: item.Delete} {
			if operation == nil {
				continue
			}
			if index := slices.Index(open, operation.OperationID); index >= 0 {
				open = slices.Delete(open, index, index+1)
				continue
			}
			filled := strings.NewReplacer("{", "", "}", "").Replace(path)
			if got := machine.Do(method, filled).Code; got != http.StatusForbidden {
				t.Errorf("%s %s answered a machine with %d", method, path, got)
			}
		}
	}
	if len(open) > 0 {
		t.Errorf("no route has the names %v", open)
	}
}
