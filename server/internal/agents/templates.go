package agents

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
)

const (
	saveTemplateAction   = "agent.template.save"
	removeTemplateAction = "agent.template.remove"

	templatesAtMost = 100
)

var (
	errUnknownTemplate = huma.Error404NotFound("the template does not exist")
	errManyTemplates   = huma.Error409Conflict(fmt.Sprintf("there are %d templates already, delete one first", templatesAtMost))
	errEmptyTemplate   = huma.Error422UnprocessableEntity("a template needs a text or a folder")
)

type AgentTemplateTarget struct {
	NodeID       string `json:"nodeId" minLength:"1" maxLength:"64"`
	Provider     string `json:"provider" minLength:"1" maxLength:"40"`
	Directory    string `json:"directory" minLength:"1" maxLength:"1000"`
	Model        string `json:"model,omitempty" maxLength:"100"`
	Effort       string `json:"effort,omitempty" pattern:"^[a-z][a-z0-9_-]{0,39}$"`
	WorktreeFrom string `json:"worktreeFrom,omitempty" maxLength:"250" doc:"The branch from which each session begins in a new Git worktree"`
}

type AgentTemplateContent struct {
	Name           string                `json:"name" minLength:"1" maxLength:"100" doc:"No two templates have the same name. Capital and small letters count as the same"`
	Prompt         string                `json:"prompt,omitempty" maxLength:"100000"`
	ApprovalPolicy string                `json:"approvalPolicy,omitempty" enum:"ask,read_only,edit,auto" doc:"Missing when each session gets what the settings say for its node or its agent"`
	PlanFirst      bool                  `json:"planFirst,omitempty"`
	Targets        []AgentTemplateTarget `json:"targets" nullable:"false" maxItems:"20" doc:"Where the sessions start. A computer among them can be gone by now"`
}

type AgentTemplate struct {
	ID string `json:"id" format:"uuid"`
	AgentTemplateContent
	ChangedAt time.Time `json:"changedAt"`
}

type AgentTemplateList struct {
	Items []AgentTemplate `json:"items" nullable:"false" doc:"Sorted by name"`
}

type TemplatePathInput struct {
	TemplateID string `path:"templateId" format:"uuid"`
}

type SaveTemplateInput struct {
	Body AgentTemplateContent
}

func (s *Service) registerTemplates(api huma.API) {
	huma.Register(api, core.Operation("list-agent-templates", http.MethodGet, "/agent-templates", tag, "List the templates for new sessions", http.StatusOK), s.listTemplates)
	huma.Register(api, core.Operation("save-agent-template", http.MethodPost, "/agent-templates", tag, "Save a template for new sessions. It replaces the one with the same name. Nothing starts", http.StatusOK), s.saveTemplate)
	huma.Register(api, core.Operation("remove-agent-template", http.MethodDelete, "/agent-templates/{templateId}", tag, "Delete a template for new sessions", http.StatusNoContent), s.removeTemplate)
}

func (s *Service) listTemplates(ctx context.Context, _ *struct{}) (*core.Output[AgentTemplateList], error) {
	rows, err := s.queries.ListAgentTemplates(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the templates: %w", err)
	}
	list := AgentTemplateList{Items: make([]AgentTemplate, 0, len(rows))}
	for _, row := range rows {
		template, err := toTemplate(row)
		if err != nil {
			return nil, err
		}
		list.Items = append(list.Items, template)
	}
	return &core.Output[AgentTemplateList]{Body: list}, nil
}

func (s *Service) saveTemplate(ctx context.Context, input *SaveTemplateInput) (*core.Output[AgentTemplate], error) {
	name, prompt := strings.TrimSpace(storable(input.Body.Name)), storable(input.Body.Prompt)
	switch {
	case name == "":
		return nil, blank("body.name")
	case strings.TrimSpace(prompt) == "" && len(input.Body.Targets) == 0:
		return nil, errEmptyTemplate
	case input.Body.PlanFirst && input.Body.ApprovalPolicy == readOnlyPolicy:
		return nil, problem(errNothingToPlan)
	}
	targets, err := encodeTargets(input.Body.Targets)
	if err != nil {
		return nil, err
	}
	others, err := s.queries.CountOtherAgentTemplates(ctx, name)
	if err != nil {
		return nil, fmt.Errorf("count the templates: %w", err)
	}
	if others >= templatesAtMost {
		return nil, errManyTemplates
	}
	now := s.now()
	row, err := s.queries.SaveAgentTemplate(ctx, store.SaveAgentTemplateParams{
		ID: core.IDAt(now), Name: name, Prompt: prompt, ApprovalPolicy: input.Body.ApprovalPolicy, PlanFirst: input.Body.PlanFirst, Targets: targets, ChangedAt: now,
	})
	if err != nil {
		return nil, fmt.Errorf("save a template: %w", err)
	}
	s.record(ctx, saveTemplateAction, row.ID.String(), core.Succeeded)
	template, err := toTemplate(row)
	if err != nil {
		return nil, err
	}
	return &core.Output[AgentTemplate]{Body: template}, nil
}

func (s *Service) removeTemplate(ctx context.Context, input *TemplatePathInput) (*core.Empty, error) {
	id, err := uuid.Parse(input.TemplateID)
	if err != nil {
		return nil, errUnknownTemplate
	}
	removed, err := s.queries.RemoveAgentTemplate(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("delete a template: %w", err)
	}
	if removed == 0 {
		return nil, errUnknownTemplate
	}
	s.record(ctx, removeTemplateAction, id.String(), core.Succeeded)
	return &core.Empty{}, nil
}

func encodeTargets(targets []AgentTemplateTarget) ([]byte, error) {
	kept := make([]AgentTemplateTarget, 0, len(targets))
	for _, target := range targets {
		kept = append(kept, AgentTemplateTarget{
			NodeID: storable(target.NodeID), Provider: storable(target.Provider), Directory: storable(target.Directory),
			Model: storable(target.Model), Effort: target.Effort, WorktreeFrom: storable(target.WorktreeFrom),
		})
	}
	encoded, err := json.Marshal(kept)
	if err != nil {
		return nil, fmt.Errorf("encode the folders of a template: %w", err)
	}
	return encoded, nil
}

func toTemplate(row store.AgentTemplate) (AgentTemplate, error) {
	template := AgentTemplate{
		ID: row.ID.String(), ChangedAt: row.ChangedAt.UTC(),
		AgentTemplateContent: AgentTemplateContent{Name: row.Name, Prompt: row.Prompt, ApprovalPolicy: row.ApprovalPolicy, PlanFirst: row.PlanFirst},
	}
	if err := json.Unmarshal(row.Targets, &template.Targets); err != nil {
		return AgentTemplate{}, fmt.Errorf("read the folders of a template: %w", err)
	}
	return template, nil
}
