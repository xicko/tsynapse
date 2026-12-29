//go:build darwin || linux

package agents_test

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func TestATemplateIsKeptReplacedAndDeleted(t *testing.T) {
	s := newSystem(t)
	review := agents.AgentTemplateContent{
		Name: "Review", Prompt: "Read the last changes", ApprovalPolicy: "ask", PlanFirst: true,
		Targets: []agents.AgentTemplateTarget{{NodeID: "a-computer-that-is-gone", Provider: "claude", Directory: "/code/shop", Model: "opus", Effort: "high", WorktreeFrom: "main"}},
	}
	coretest.WantStatus(t, s.request(http.MethodPost, "/agent-templates", review, nil), http.StatusOK)
	coretest.WantStatus(t, s.request(http.MethodPost, "/agent-templates", agents.AgentTemplateContent{Name: "Adjust", Prompt: "Look", Targets: []agents.AgentTemplateTarget{}}, nil), http.StatusOK)

	listed := func() []agents.AgentTemplate {
		t.Helper()
		var list agents.AgentTemplateList
		coretest.WantStatus(t, s.get("/agent-templates", &list), http.StatusOK)
		return list.Items
	}
	if kept := listed(); len(kept) != 2 || kept[0].Name != "Adjust" || !reflect.DeepEqual(kept[1].AgentTemplateContent, review) {
		t.Fatalf("the templates are %+v", kept)
	}

	review.Name, review.Prompt, review.PlanFirst, review.ApprovalPolicy = "review", "", false, ""
	coretest.WantStatus(t, s.request(http.MethodPost, "/agent-templates", review, nil), http.StatusOK)
	if kept := listed(); len(kept) != 2 || !reflect.DeepEqual(kept[1].AgentTemplateContent, review) {
		t.Fatalf("after the change the templates are %+v", kept)
	}

	path := "/agent-templates/" + listed()[1].ID
	coretest.WantStatus(t, s.request(http.MethodDelete, path, nil, nil), http.StatusNoContent)
	coretest.WantStatus(t, s.request(http.MethodDelete, path, nil, nil), http.StatusNotFound)
	if kept := listed(); len(kept) != 1 {
		t.Fatalf("the deleted template is still there: %+v", kept)
	}
}

func TestATemplateThatCannotBeUsedIsRefused(t *testing.T) {
	s := newSystem(t)
	named := func(name string) agents.AgentTemplateContent {
		return agents.AgentTemplateContent{Name: name, Prompt: "Look", Targets: []agents.AgentTemplateTarget{}}
	}
	empty, unplanned := named("Empty"), named("Plan")
	empty.Prompt = " "
	unplanned.PlanFirst, unplanned.ApprovalPolicy = true, "read_only"
	for what, body := range map[string]agents.AgentTemplateContent{
		"a blank name":                  named("  "),
		"neither a text nor a folder":   empty,
		"a plan of one that only reads": unplanned,
	} {
		if status := s.request(http.MethodPost, "/agent-templates", body, nil); status != http.StatusUnprocessableEntity {
			t.Errorf("%s was answered with %d", what, status)
		}
	}
}
