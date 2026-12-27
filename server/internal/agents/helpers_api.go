package agents

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var errUnknownHelper = errors.New("the helper does not exist")

type AgentHelper struct {
	ID             string           `json:"id" format:"uuid"`
	ParentID       string           `json:"parentId,omitempty" format:"uuid" doc:"The helper that started this one. Missing when the agent itself did"`
	Description    string           `json:"description,omitempty" doc:"What the agent called the work, in a few words"`
	Kind           string           `json:"kind,omitempty" doc:"The kind of helper, when the agent named one"`
	Task           string           `json:"task,omitempty" doc:"What the agent told the helper to do. Only when one helper is read"`
	State          string           `json:"state" enum:"working,finished,failed,stopped" doc:"stopped also when its end is not known, because the program of the agent ended before it"`
	Reason         string           `json:"reason,omitempty" doc:"Why it failed or stopped" translate:"yes"`
	Steps          int64            `json:"steps" doc:"How many steps it did, also those that are not kept"`
	Newest         *AgentHelperStep `json:"newest,omitempty" doc:"The step that it began last"`
	LastSequence   int64            `json:"lastSequence" doc:"The sequence of its newest event, 0 before the first one"`
	RemovedThrough int64            `json:"removedThrough,omitempty" doc:"Its events up to this sequence are not kept, to save room"`
	Revision       int64            `json:"revision" doc:"Goes up in the whole session with every change of a helper"`
	StartedAt      time.Time        `json:"startedAt" doc:"When it began, or went on with another task"`
	EndedAt        *time.Time       `json:"endedAt,omitempty"`
}

type AgentHelperStep struct {
	Action string `json:"action,omitempty" enum:"run,read,edit,search,fetch,task,other"`
	Tool   string `json:"tool,omitempty"`
	About  string `json:"about,omitempty"`
}

type AgentHelperList struct {
	Items []AgentHelper `json:"items" nullable:"false"`
}

type HelpersInput struct {
	PathInput
	After int64 `query:"after" minimum:"0" doc:"Return helpers that changed after this revision"`
	Limit int   `query:"limit" minimum:"1" maximum:"500" default:"200"`
}

type HelperPathInput struct {
	PathInput
	HelperID string `path:"helperId" format:"uuid"`
}

type HelperEventsInput struct {
	HelperPathInput
	After int64 `query:"after" minimum:"0" doc:"Return events after this sequence"`
	Limit int   `query:"limit" minimum:"1" maximum:"500" default:"200"`
	StepsInput
}

func (s *Service) registerHelpers(api huma.API) {
	huma.Register(api, core.Operation("list-agent-helpers", http.MethodGet, "/agent-sessions/{sessionId}/helpers", tag, "List the helpers that an agent started, the one that changed last at the end", http.StatusOK), s.listHelpers)
	huma.Register(api, core.Operation("get-agent-helper", http.MethodGet, "/agent-sessions/{sessionId}/helpers/{helperId}", tag, "Read a helper with its task", http.StatusOK), s.getHelper)
	huma.Register(api, core.Operation("list-agent-helper-events", http.MethodGet, "/agent-sessions/{sessionId}/helpers/{helperId}/events", tag, "List what a helper did, oldest first. A prompt is another task from the agent, and the last message of a finished helper is its answer", http.StatusOK), s.listHelperEvents)
}

func (s *Service) listHelpers(ctx context.Context, input *HelpersInput) (*core.Output[AgentHelperList], error) {
	sessionID, err := sessionIDFrom(&input.PathInput)
	if err != nil {
		return nil, err
	}
	if _, err := s.find(ctx, sessionID); err != nil {
		return nil, problem(err)
	}
	rows, err := s.queries.ListAgentHelpers(ctx, store.ListAgentHelpersParams{SessionID: sessionID, After: input.After, RowLimit: int64(input.Limit)})
	if err != nil {
		return nil, fmt.Errorf("list the helpers of an agent: %w", err)
	}
	list := AgentHelperList{Items: make([]AgentHelper, 0, len(rows))}
	for _, row := range rows {
		list.Items = append(list.Items, toHelper(row))
	}
	return &core.Output[AgentHelperList]{Body: list}, nil
}

func (s *Service) findHelper(ctx context.Context, input *HelperPathInput) (store.AgentHelper, error) {
	sessionID, err := sessionIDFrom(&input.PathInput)
	if err != nil {
		return store.AgentHelper{}, err
	}
	helperID, err := uuid.Parse(input.HelperID)
	if err != nil {
		return store.AgentHelper{}, problem(errUnknownHelper)
	}
	row, err := s.queries.GetAgentHelper(ctx, store.GetAgentHelperParams{SessionID: sessionID, ID: helperID})
	if errors.Is(err, pgx.ErrNoRows) {
		return store.AgentHelper{}, problem(errUnknownHelper)
	}
	if err != nil {
		return store.AgentHelper{}, fmt.Errorf("read a helper of an agent: %w", err)
	}
	return row, nil
}

func (s *Service) getHelper(ctx context.Context, input *HelperPathInput) (*core.Output[AgentHelper], error) {
	row, err := s.findHelper(ctx, input)
	if err != nil {
		return nil, err
	}
	helper := toHelper(row)
	helper.Task = row.Task
	return &core.Output[AgentHelper]{Body: helper}, nil
}

func (s *Service) listHelperEvents(ctx context.Context, input *HelperEventsInput) (*core.Output[AgentEventList], error) {
	helper, err := s.findHelper(ctx, &input.HelperPathInput)
	if err != nil {
		return nil, err
	}
	rows, err := s.queries.ListAgentHelperEvents(ctx, store.ListAgentHelperEventsParams{HelperID: helper.ID, After: input.After, RowLimit: int64(input.Limit)})
	if err != nil {
		return nil, fmt.Errorf("list what a helper did: %w", err)
	}
	items, err := toHelperEvents(rows)
	if err != nil {
		return nil, err
	}
	return &core.Output[AgentEventList]{Body: AgentEventList{Items: input.apply(items)}}, nil
}

func toHelper(row store.AgentHelper) AgentHelper {
	helper := AgentHelper{
		ID: row.ID.String(), Description: row.Description, Kind: row.Kind, State: row.State, Reason: row.Reason, Steps: row.Steps,
		LastSequence: row.LastSequence, RemovedThrough: row.RemovedThrough, Revision: row.Revision, StartedAt: row.StartedAt, EndedAt: row.EndedAt,
	}
	if row.ParentID != nil {
		helper.ParentID = row.ParentID.String()
	}
	if row.NewestTool != "" || row.NewestAction != "" {
		helper.Newest = &AgentHelperStep{Action: known(row.NewestAction, stepActions, otherAction), Tool: row.NewestTool, About: row.NewestAbout}
	}
	if row.State == nodelink.HelperFinished {
		helper.Reason = ""
	}
	return helper
}
