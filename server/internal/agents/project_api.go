package agents

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
)

type AgentProject struct {
	ID         string        `json:"id" format:"uuid"`
	Kind       string        `json:"kind" enum:"repository,folder,session" doc:"A Git repository, a folder without one, or a single session in a folder with several repositories. Nothing can be moved to the last"`
	Name       string        `json:"name" doc:"The name that the owner gave, or else that of the repository, the folder or the session"`
	Repository string        `json:"repository,omitempty" doc:"The remote address of the repository, without a login"`
	Pinned     bool          `json:"pinned,omitempty" doc:"On top of the list, because one of its sessions is pinned"`
	Hidden     bool          `json:"hidden,omitempty" doc:"Not in the list, until the owner starts a session in it or shows it again"`
	Manager    *AgentSession `json:"manager,omitempty" doc:"The session that the owner talks to. Missing when all sessions of the project are archived"`
	Saying     string        `json:"saying,omitempty" doc:"The beginning of the last thing the manager said"`
	Waiting    int64         `json:"waiting,omitempty" doc:"How many requests of the manager, the workers and the other sessions wait for the owner"`
	Todos      int64         `json:"todos,omitempty" doc:"How many entries its sessions left for the owner that are open now"`
	Workers    AgentCount    `json:"workers" doc:"The sessions that work for the manager"`
	Others     AgentCount    `json:"others" doc:"The sessions that are neither the manager nor a worker"`
	UpdatedAt  time.Time     `json:"updatedAt" doc:"When a session of the project changed last"`

	Computers []AgentProjectComputer `json:"computers" nullable:"false" doc:"Where the sessions of the project work, those with an agent at work first"`
}

type AgentCount struct {
	Total  int64 `json:"total" doc:"Without the archived ones"`
	AtWork int64 `json:"atWork" doc:"How many of them work now, wait for an answer, or go on by themselves"`
	Unseen int64 `json:"unseen,omitempty" doc:"How many of the others rest and did something since a device of the owner showed them last"`
}

type AgentProjectComputer struct {
	NodeID    string    `json:"nodeId"`
	Folders   []string  `json:"folders" nullable:"false" doc:"The folders of the project there"`
	Agents    int64     `json:"agents" doc:"How many sessions the project has there"`
	AtWork    int64     `json:"atWork" doc:"How many of them work now"`
	UpdatedAt time.Time `json:"updatedAt" doc:"When a session there changed last"`
}

type ProjectsInput struct {
	core.PageInput
	Hidden bool `query:"hidden" doc:"Only the hidden projects. Without this they are left out"`
}

type ProjectPathInput struct {
	ProjectID string `path:"projectId" format:"uuid"`
}

type ChangeProjectInput struct {
	ProjectPathInput
	Body struct {
		Name      *string `json:"name,omitempty" maxLength:"200" doc:"Empty gives back the name of the repository or the folder"`
		Pinned    *bool   `json:"pinned,omitempty" doc:"Pins the manager. False takes the pin of every session of the project away"`
		Hidden    *bool   `json:"hidden,omitempty"`
		ManagerID *string `json:"managerId,omitempty" format:"uuid" doc:"The session of the project that becomes its manager. The one before stays as another conversation"`
	}
}

type MergeProjectInput struct {
	ProjectPathInput
	Body struct {
		Into string `json:"into" format:"uuid" doc:"The project that stays, with its name and its manager"`
	}
}

func (s *Service) registerProjects(api huma.API) {
	huma.Register(api, core.Operation("list-agent-projects", http.MethodGet, "/agent-projects", tag, "List the projects that agents work on, the pinned ones first and then the last changed", http.StatusOK), s.listProjects)
	huma.Register(api, core.Operation("get-agent-project", http.MethodGet, "/agent-projects/{projectId}", tag, "Read a project", http.StatusOK), s.getProject)
	huma.Register(api, core.Operation("change-agent-project", http.MethodPatch, "/agent-projects/{projectId}", tag, "Rename or hide a project, or choose its manager", http.StatusOK), s.changeProject)
	huma.Register(api, core.Operation("make-agent-project", http.MethodPost, "/agent-projects", tag, "Make a project in a folder of a computer, before the first session works there", http.StatusCreated), s.makeProject)
	huma.Register(api, core.Operation("clone-agent-projects", http.MethodPost, "/agent-clones", tag, "Clone projects on another computer from their Git address, with the login that Git has there", http.StatusAccepted), s.cloneProjects)
	huma.Register(api, core.Operation("list-agent-clones", http.MethodGet, "/agent-clones", tag, "List the projects that computers clone now or did in the last day", http.StatusOK), s.listClones)
	huma.Register(api, core.Operation("merge-agent-project", http.MethodPost, "/agent-projects/{projectId}/merge", tag, "Join a project with another one, which gets its sessions and folders", http.StatusOK), s.mergeProject)
}

func projectIDFrom(text string) (uuid.UUID, error) {
	id, err := uuid.Parse(text)
	if err != nil {
		return uuid.UUID{}, problem(errUnknownProject)
	}
	return id, nil
}

func (s *Service) listProjects(ctx context.Context, input *ProjectsInput) (*core.Output[core.Page[AgentProject]], error) {
	before, err := core.DecodeCursor(input.Cursor)
	if err != nil {
		return nil, err
	}
	rows, err := s.queries.ListAgentProjects(ctx, store.ListAgentProjectsParams{Before: before, Hidden: input.Hidden, RowLimit: int64(input.Limit) + 1})
	if err != nil {
		return nil, fmt.Errorf("list the projects of agents: %w", err)
	}
	projects := make([]store.AgentProject, 0, len(rows))
	for _, row := range rows {
		projects = append(projects, row.AgentProject)
	}
	known, err := s.describeProjects(ctx, projects...)
	if err != nil {
		return nil, err
	}
	page := core.NewPage(projects, input.Limit, known.project, func(row store.AgentProject) uuid.UUID { return row.ID })
	return &core.Output[core.Page[AgentProject]]{Body: page}, nil
}

func (s *Service) getProject(ctx context.Context, input *ProjectPathInput) (*core.Output[AgentProject], error) {
	projectID, err := projectIDFrom(input.ProjectID)
	if err != nil {
		return nil, err
	}
	return s.answerWithProject(ctx, projectID)
}

func (s *Service) changeProject(ctx context.Context, input *ChangeProjectInput) (*core.Output[AgentProject], error) {
	projectID, err := projectIDFrom(input.ProjectID)
	if err != nil {
		return nil, err
	}
	wanted := projectWishes{title: input.Body.Name, hidden: input.Body.Hidden, pinned: input.Body.Pinned}
	if input.Body.ManagerID != nil {
		managerID, err := sessionIDFrom(&PathInput{SessionID: *input.Body.ManagerID})
		if err != nil {
			return nil, err
		}
		if err := s.needPhoneToLead(ctx, managerID); err != nil {
			return nil, problem(err)
		}
		wanted.manager = &managerID
	}
	err = s.reshape(ctx, projectID, wanted)
	s.recordProject(ctx, changeProjectAction, projectID, err)
	if err != nil {
		return nil, problem(err)
	}
	return s.answerWithProject(ctx, projectID)
}

func (s *Service) mergeProject(ctx context.Context, input *MergeProjectInput) (*core.Output[AgentProject], error) {
	from, err := projectIDFrom(input.ProjectID)
	if err != nil {
		return nil, err
	}
	into, err := projectIDFrom(input.Body.Into)
	if err != nil {
		return nil, err
	}
	err = s.merge(ctx, from, into)
	s.recordProject(ctx, mergeProjectAction, from, err)
	if err != nil {
		return nil, problem(err)
	}
	return s.answerWithProject(ctx, into)
}

func (s *Service) recordProject(ctx context.Context, action string, projectID uuid.UUID, err error) {
	switch {
	case err == nil:
		s.record(ctx, action, projectID.String(), core.Succeeded)
	case !errors.Is(err, errUnknownProject):
		s.record(ctx, action, projectID.String(), core.Failed)
	}
}

func (s *Service) answerWithProject(ctx context.Context, projectID uuid.UUID) (*core.Output[AgentProject], error) {
	rows, err := s.queries.FindAgentProjects(ctx, []uuid.UUID{projectID})
	if err != nil {
		return nil, fmt.Errorf("read a project: %w", err)
	}
	if len(rows) == 0 {
		return nil, problem(errUnknownProject)
	}
	known, err := s.describeProjects(ctx, rows[0])
	if err != nil {
		return nil, err
	}
	return &core.Output[AgentProject]{Body: known.project(rows[0])}, nil
}
