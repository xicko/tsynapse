package agents

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	tokensLookBack = 8 * 24 * time.Hour
	longestToday   = 48 * time.Hour
)

type AgentTokens struct {
	Input      int64 `json:"input" doc:"Read for the first time and not put into the cache"`
	CacheWrite int64 `json:"cacheWrite" doc:"Read for the first time and put into the cache. With Claude Code that is nearly all of the new input"`
	CacheRead  int64 `json:"cacheRead" doc:"Read again from the cache, with every request of the agent. Most of all tokens, and it costs a small part of the others"`
	Output     int64 `json:"output" doc:"Written by the model, also what it thought"`
}

type AgentTokenUse struct {
	Items []ProjectTokenUse `json:"items" nullable:"false" doc:"The projects whose agents used tokens in the last days, or worked on a computer that did not tell it"`
}

type ProjectTokenUse struct {
	ProjectID string       `json:"projectId" format:"uuid"`
	Today     AgentTokens  `json:"today"`
	Week      *AgentTokens `json:"week,omitempty" doc:"Since the weekly limit of the account began anew, for each session the one of its own account. Missing when that is not known for all of them"`
	WeekBegan *time.Time   `json:"weekBegan,omitempty" doc:"Missing also when the accounts of the project began at different times"`
	Uncounted []string     `json:"uncounted" nullable:"false" doc:"The ids of the computers where the project worked in the last days and that did not tell the tokens of all sessions, because they are away or run an older version of tsyn"`
}

type tokenUseInput struct {
	Today time.Time `query:"today" required:"true" doc:"When the day of the owner began"`
}

func (s *Service) registerTokens(api huma.API) {
	huma.Register(api, core.Operation("get-agent-token-use", http.MethodGet, "/agent-token-use", tag, "Sum what the agents of each project used today and since the weekly limit began anew", http.StatusOK), s.readTokenUse)
	huma.Register(api, core.Operation("list-agent-token-days", http.MethodGet, "/agent-token-days", tag, "Sum what the agents of each project used on each day", http.StatusOK), s.tokenDays)
}

func (t AgentTokens) plus(more store.SumTokensOfAgentProjectsRow) AgentTokens {
	return AgentTokens{Input: t.Input + more.Input, CacheWrite: t.CacheWrite + more.CacheWrite, CacheRead: t.CacheRead + more.CacheRead, Output: t.Output + more.Output}
}

func (s *Service) readTokenUse(ctx context.Context, input *tokenUseInput) (*core.Output[AgentTokenUse], error) {
	now := s.now()
	if age := now.Sub(input.Today); age < -longestToday || age > longestToday {
		return nil, huma.Error422UnprocessableEntity("today did not begin at that time")
	}
	weeks, err := s.knownWeeks(ctx)
	if err != nil {
		return nil, err
	}
	since := now.Add(-tokensLookBack)
	asked := store.SumTokensOfAgentProjectsParams{Today: input.Today, Since: since}
	for place, began := range weeks {
		asked.NodeIds, asked.Providers, asked.Begans = append(asked.NodeIds, place.NodeID), append(asked.Providers, place.Provider), append(asked.Begans, began)
	}
	rows, err := s.queries.SumTokensOfAgentProjects(ctx, asked)
	if err != nil {
		return nil, fmt.Errorf("sum the tokens of projects: %w", err)
	}
	uncounted, err := s.queries.ListUncountedAgentProjects(ctx, since)
	if err != nil {
		return nil, fmt.Errorf("list the computers that did not tell tokens: %w", err)
	}
	use := tokenSums{places: map[uuid.UUID]int{}}
	for _, row := range rows {
		began, isKnown := weeks[core.AgentPlace{NodeID: row.NodeID, Provider: row.Provider}]
		use.add(row, began, isKnown)
	}
	for _, row := range uncounted {
		project := use.of(row.ProjectID)
		project.Uncounted = append(project.Uncounted, row.NodeID)
	}
	return &core.Output[AgentTokenUse]{Body: use.shown()}, nil
}

func (s *Service) knownWeeks(ctx context.Context) (map[core.AgentPlace]time.Time, error) {
	if s.weeks == nil {
		return map[core.AgentPlace]time.Time{}, nil
	}
	weeks, err := s.weeks.WeeksBegan(ctx)
	if err != nil {
		return nil, fmt.Errorf("read when the weekly limits began: %w", err)
	}
	for place, began := range weeks {
		weeks[place] = began.UTC().Round(nodelink.TokenSpan)
	}
	return weeks, nil
}

type tokenSums struct {
	places   map[uuid.UUID]int
	projects []projectSum
}

type projectSum struct {
	ProjectTokenUse
	week        AgentTokens
	began       time.Time
	hasNoWeek   bool
	hasTwoWeeks bool
}

func (t *tokenSums) of(id uuid.UUID) *projectSum {
	place, isKnown := t.places[id]
	if !isKnown {
		place = len(t.projects)
		t.places[id] = place
		t.projects = append(t.projects, projectSum{ProjectTokenUse: ProjectTokenUse{ProjectID: id.String(), Uncounted: []string{}}})
	}
	return &t.projects[place]
}

func (t *tokenSums) add(row store.SumTokensOfAgentProjectsRow, began time.Time, hasWeek bool) {
	project := t.of(row.ProjectID)
	if row.IsToday {
		project.Today = project.Today.plus(row)
	}
	if row.IsThisWeek {
		project.week = project.week.plus(row)
	}
	project.hasNoWeek = project.hasNoWeek || !hasWeek
	project.hasTwoWeeks = project.hasTwoWeeks || !project.began.IsZero() && !project.began.Equal(began)
	project.began = began
}

func (t *tokenSums) shown() AgentTokenUse {
	use := AgentTokenUse{Items: make([]ProjectTokenUse, 0, len(t.projects))}
	for _, project := range t.projects {
		if !project.hasNoWeek && !project.began.IsZero() {
			week, began := project.week, project.began
			project.Week = &week
			if !project.hasTwoWeeks {
				project.WeekBegan = &began
			}
		}
		use.Items = append(use.Items, project.ProjectTokenUse)
	}
	return use
}
