package agents

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const sayingLimit = 400

type roles struct {
	managers map[uuid.UUID]bool
}

func (s *Service) rolesOf(ctx context.Context, rows ...store.AgentSession) (roles, error) {
	known := roles{managers: map[uuid.UUID]bool{}}
	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	if len(ids) == 0 {
		return known, nil
	}
	managers, err := s.queries.ListAgentManagers(ctx, ids)
	if err != nil {
		return known, fmt.Errorf("look for the managers of projects: %w", err)
	}
	for _, id := range managers {
		known.managers[id] = true
	}
	return known, nil
}

func (r roles) of(session store.AgentSession) (projectID, role string) {
	if session.ProjectID == nil {
		return "", ""
	}
	switch {
	case r.managers[session.ID]:
		role = roleManager
	case session.IsWorker:
		role = roleWorker
	}
	return session.ProjectID.String(), role
}

type askers struct {
	sessions map[uuid.UUID]store.AgentSession
	roles    roles
}

func (s *Service) askersOf(ctx context.Context, rows ...store.AgentApproval) (askers, error) {
	var ids []uuid.UUID
	for _, row := range rows {
		ids = append(ids, row.SessionID)
	}
	return s.askersNamed(ctx, ids)
}

func (s *Service) askersNamed(ctx context.Context, ids []uuid.UUID) (askers, error) {
	known := askers{sessions: map[uuid.UUID]store.AgentSession{}}
	if len(ids) == 0 {
		return known, nil
	}
	sessions, err := s.queries.ListNamedAgentSessions(ctx, ids)
	if err != nil {
		return known, fmt.Errorf("list the sessions that ask: %w", err)
	}
	for _, session := range sessions {
		known.sessions[session.ID] = session
	}
	known.roles, err = s.rolesOf(ctx, sessions...)
	return known, err
}

func (a askers) approval(row store.AgentApproval) (AgentApproval, error) {
	approval, err := toApproval(row)
	approval.ProjectID, approval.Role = a.roles.of(a.sessions[row.SessionID])
	return approval, err
}

type describedProjects struct {
	managers map[uuid.UUID]AgentSession
	saying   map[uuid.UUID]string
	waiting  map[uuid.UUID]int64
	todos    map[uuid.UUID]int64
	pinned   map[uuid.UUID]bool
	counts   map[uuid.UUID][]store.CountAgentProjectSessionsRow
	folders  map[uuid.UUID][]store.ListAgentProjectFoldersRow
}

func (s *Service) describeProjects(ctx context.Context, projects ...store.AgentProject) (describedProjects, error) {
	known := describedProjects{
		managers: map[uuid.UUID]AgentSession{}, saying: map[uuid.UUID]string{}, waiting: map[uuid.UUID]int64{}, todos: map[uuid.UUID]int64{}, pinned: map[uuid.UUID]bool{},
		counts: map[uuid.UUID][]store.CountAgentProjectSessionsRow{}, folders: map[uuid.UUID][]store.ListAgentProjectFoldersRow{},
	}
	if len(projects) == 0 {
		return known, nil
	}
	var ids, managers []uuid.UUID
	for _, project := range projects {
		ids = append(ids, project.ID)
		if project.ManagerID != nil {
			managers = append(managers, *project.ManagerID)
		}
	}
	if err := s.describeManagers(ctx, known, managers); err != nil {
		return known, err
	}
	waiting, err := s.queries.CountWaitingAgentProjects(ctx, ids)
	if err != nil {
		return known, fmt.Errorf("count what waits in projects: %w", err)
	}
	for _, row := range waiting {
		known.waiting[row.ProjectID] = row.Waiting
	}
	todos, err := s.queries.CountOpenAgentTodos(ctx, store.CountOpenAgentTodosParams{Now: s.now(), ProjectIds: ids})
	if err != nil {
		return known, fmt.Errorf("count what is left for the owner in projects: %w", err)
	}
	for _, row := range todos {
		known.todos[row.ProjectID] = row.Open
	}
	pinned, err := s.queries.ListPinnedAgentProjects(ctx, ids)
	if err != nil {
		return known, fmt.Errorf("list the pinned projects: %w", err)
	}
	for _, id := range pinned {
		known.pinned[id] = true
	}
	counts, err := s.queries.CountAgentProjectSessions(ctx, ids)
	if err != nil {
		return known, fmt.Errorf("count the sessions of projects: %w", err)
	}
	for _, row := range counts {
		known.counts[row.ProjectID] = append(known.counts[row.ProjectID], row)
	}
	folders, err := s.queries.ListAgentProjectFolders(ctx, ids)
	if err != nil {
		return known, fmt.Errorf("list the folders of projects: %w", err)
	}
	for _, row := range folders {
		known.folders[row.ProjectID] = append(known.folders[row.ProjectID], row)
	}
	return known, nil
}

func (s *Service) describeManagers(ctx context.Context, known describedProjects, ids []uuid.UUID) error {
	if len(ids) == 0 {
		return nil
	}
	rows, err := s.queries.ListNamedAgentSessions(ctx, ids)
	if err != nil {
		return fmt.Errorf("list the managers of projects: %w", err)
	}
	described, err := s.describeSessions(ctx, rows...)
	if err != nil {
		return err
	}
	for _, row := range rows {
		known.managers[row.ID] = described.listed(row)
	}
	messages, err := s.queries.ListLastAgentMessages(ctx, ids)
	if err != nil {
		return fmt.Errorf("list what managers said last: %w", err)
	}
	for _, message := range messages {
		known.saying[message.ID] = shorten.Line(message.Body, sayingLimit)
	}
	return nil
}

func (d describedProjects) project(row store.AgentProject) AgentProject {
	project := AgentProject{
		ID: row.ID.String(), Kind: row.Kind, Name: cmp.Or(row.Title, row.Name), Repository: row.Repository, Hidden: row.Hidden, Pinned: d.pinned[row.ID],
		Waiting: d.waiting[row.ID], Todos: d.todos[row.ID], UpdatedAt: row.CreatedAt, Computers: []AgentProjectComputer{},
	}
	if row.ManagerID != nil {
		if manager, isKnown := d.managers[*row.ManagerID]; isKnown {
			project.Manager, project.Saying = &manager, d.saying[*row.ManagerID]
			project.Name = cmp.Or(project.Name, manager.Title)
		}
	}
	for index, count := range d.counts[row.ID] {
		if index == 0 || count.ChangedAt.After(project.UpdatedAt) {
			project.UpdatedAt = count.ChangedAt
		}
		project.Workers.Total += count.Workers
		project.Workers.AtWork += count.WorkersAtWork
		project.Others.Total += count.Others
		project.Others.AtWork += count.OthersAtWork
		project.Others.Unseen += count.OthersUnseen
		computer := AgentProjectComputer{NodeID: count.NodeID, Folders: []string{}, Agents: count.Agents, AtWork: count.AtWork, UpdatedAt: count.ChangedAt}
		for _, folder := range d.folders[row.ID] {
			if folder.NodeID == count.NodeID {
				computer.Folders = append(computer.Folders, folder.Main)
			}
		}
		project.Computers = append(project.Computers, computer)
	}
	slices.SortStableFunc(project.Computers, func(left, right AgentProjectComputer) int {
		return cmp.Or(cmp.Compare(min(right.AtWork, 1), min(left.AtWork, 1)), right.UpdatedAt.Compare(left.UpdatedAt))
	})
	return project
}
