package agents

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	projectOfRepository = "repository"
	projectOfFolder     = "folder"
	projectOfSession    = "session"

	placeGuessed = "guessed"

	remoteKey = "remote:"
	folderKey = "folder:"

	worktreesInside = "/.worktrees/"
)

type site struct {
	nodeID    string
	directory string
	kind      string
	main      string
	remote    string
	isApart   bool
	toldAt    *time.Time
}

type arrangement struct {
	queries *store.Queries
	now     time.Time
	changed map[uuid.UUID]bool
}

func (s *Service) arrange(ctx context.Context, work func(ctx context.Context, made *arrangement) error) error {
	ctx, cancel := context.WithTimeout(ctx, finishTimeout)
	defer cancel()
	made := &arrangement{now: s.now(), changed: map[uuid.UUID]bool{}}
	err := pgx.BeginFunc(ctx, s.database, func(tx pgx.Tx) error {
		made.queries = s.queries.WithTx(tx)
		if err := made.queries.LockAgentProjects(ctx); err != nil {
			return fmt.Errorf("wait for the projects: %w", err)
		}
		if err := made.queries.SettleNewAgentFolders(ctx); err != nil {
			return fmt.Errorf("note where agents worked: %w", err)
		}
		if err := work(ctx, made); err != nil {
			return err
		}
		return made.finish(ctx)
	})
	if err != nil {
		return err
	}
	s.announceProjects(made)
	return nil
}

func (s *Service) rearrange(ctx context.Context) error {
	return s.arrange(ctx, func(context.Context, *arrangement) error { return nil })
}

func (s *Service) announceProjects(made *arrangement) {
	if len(made.changed) > 0 {
		s.expectDeliveries()
	}
	for id := range made.changed {
		s.crew.ring(id)
		s.events.Publish(events.AgentProjectUpdated, events.AgentProjectData{ProjectID: id.String()})
	}
}

func (a *arrangement) finish(ctx context.Context) error {
	if err := a.elect(ctx); err != nil {
		return err
	}
	return wrapped(a.queries.RemoveEmptyAgentProjects(ctx), "remove projects without a session")
}

func (a *arrangement) elect(ctx context.Context) error {
	followed, err := a.queries.FollowAgentChains(ctx)
	if err != nil {
		return fmt.Errorf("follow the tasks of managers: %w", err)
	}
	elected, err := a.queries.ElectAgentManagers(ctx)
	if err != nil {
		return fmt.Errorf("choose the managers of projects: %w", err)
	}
	for _, id := range slices.Concat(followed, elected) {
		a.changed[id] = true
	}
	return nil
}

func guessSite(nodeID, directory string) site {
	main := directory
	if inside, _, isWorktree := strings.Cut(strings.ReplaceAll(directory, `\`, "/"), worktreesInside); isWorktree && inside != "" {
		main = directory[:len(inside)]
	}
	return site{nodeID: nodeID, directory: directory, kind: placeGuessed, main: main, isApart: main != directory}
}

func (p site) keys() []string {
	var keys []string
	if p.remote != "" {
		keys = append(keys, remoteKey+strings.ToLower(p.remote))
	}
	return append(keys, folderKey+p.nodeID+":"+folderPath(p.main))
}

func (p site) name() string {
	folder := path.Base(strings.ReplaceAll(cmp.Or(p.remote, p.main), `\`, "/"))
	return shorten.Line(strings.TrimSuffix(folder, ".git"), titleLimit)
}

func (p site) projectKind() string {
	if p.kind == nodelink.PlaceRepository {
		return projectOfRepository
	}
	return projectOfFolder
}

func (a *arrangement) settle(ctx context.Context, found site) error {
	known, err := a.queries.GetAgentProjectFolder(ctx, store.GetAgentProjectFolderParams{NodeID: found.nodeID, Directory: found.directory})
	isKnown := err == nil
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("read where a folder belongs: %w", err)
	}
	if found.kind == nodelink.PlaceGone {
		if err := a.loseNewFolder(ctx, found); err != nil {
			return err
		}
	}
	if isKnown && found.addsNothingTo(known) {
		return a.keepPlace(ctx, known, found.toldAt)
	}
	switch found.kind {
	case nodelink.PlaceSeveral:
		return a.setApart(ctx, found)
	case nodelink.PlaceGone, "":
		toldAt := found.toldAt
		found = guessSite(found.nodeID, found.directory)
		found.toldAt = toldAt
	}
	project, err := a.projectOf(ctx, found)
	if err != nil {
		return err
	}
	if err := a.keepFolder(ctx, found, &project.ID); err != nil {
		return err
	}
	return wrapped(a.queries.PlaceAgentSessions(ctx, store.PlaceAgentSessionsParams{ProjectID: project.ID, NodeID: found.nodeID, Directory: found.directory}), "place the sessions of a folder")
}

func (p site) addsNothingTo(known store.AgentProjectFolder) bool {
	switch {
	case p.kind == "":
		return true
	case known.ToldAt == nil:
		return false
	default:
		return p.toldAt == nil || p.kind == nodelink.PlaceGone || p.kind == nodelink.PlaceSeveral && known.Kind == nodelink.PlaceFolder
	}
}

func wrapped(err error, what string) error {
	if err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	return nil
}

func (a *arrangement) keepPlace(ctx context.Context, known store.AgentProjectFolder, toldAt *time.Time) error {
	if toldAt != nil {
		if err := a.queries.NoteToldAgentProjectFolder(ctx, store.NoteToldAgentProjectFolderParams{NodeID: known.NodeID, Directory: known.Directory, ToldAt: *toldAt}); err != nil {
			return fmt.Errorf("note that a computer told a folder: %w", err)
		}
	}
	if known.ProjectID == nil {
		return a.setSessionsApart(ctx, known.NodeID, known.Directory)
	}
	return wrapped(a.queries.PlaceAgentSessions(ctx, store.PlaceAgentSessionsParams{ProjectID: *known.ProjectID, NodeID: known.NodeID, Directory: known.Directory}), "place the sessions of a folder")
}

func (a *arrangement) keepFolder(ctx context.Context, found site, projectID *uuid.UUID) error {
	return wrapped(a.queries.KeepAgentProjectFolder(ctx, store.KeepAgentProjectFolderParams{
		NodeID: found.nodeID, Directory: found.directory, Kind: found.kind, ProjectID: projectID, Main: found.main, Apart: found.isApart, ToldAt: found.toldAt,
	}), "keep where a folder belongs")
}

func (a *arrangement) projectOf(ctx context.Context, found site) (store.AgentProject, error) {
	keys := found.keys()
	rows, err := a.queries.FindAgentProjectKeys(ctx, keys)
	if err != nil {
		return store.AgentProject{}, fmt.Errorf("look for a project: %w", err)
	}
	owners := map[string]uuid.UUID{}
	for _, row := range rows {
		owners[row.Key] = row.ProjectID
	}
	var project store.AgentProject
	for _, key := range keys {
		if id, isKnown := owners[key]; isKnown {
			if project, err = a.queries.GetAgentProject(ctx, id); err != nil {
				return store.AgentProject{}, fmt.Errorf("read a project: %w", err)
			}
			break
		}
	}
	if project.ID == uuid.Nil {
		project, err = a.create(ctx, found.projectKind(), found.name(), found.remote)
	} else {
		project, err = a.learn(ctx, project, found)
	}
	if err != nil {
		return store.AgentProject{}, err
	}
	for _, key := range keys {
		owner, isKnown := owners[key]
		if isKnown && owner == project.ID {
			continue
		}
		if err := a.queries.KeepAgentProjectKey(ctx, store.KeepAgentProjectKeyParams{Key: key, ProjectID: project.ID}); err != nil {
			return store.AgentProject{}, fmt.Errorf("keep how a project is recognised: %w", err)
		}
		if isKnown {
			if project, err = a.absorbWithoutKeys(ctx, owner, project); err != nil {
				return store.AgentProject{}, err
			}
		}
	}
	return project, nil
}

func (a *arrangement) create(ctx context.Context, kind, name, repository string) (store.AgentProject, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return store.AgentProject{}, fmt.Errorf("create a project id: %w", err)
	}
	project, err := a.queries.CreateAgentProject(ctx, store.CreateAgentProjectParams{ID: id, Kind: kind, Name: name, Repository: repository, CreatedAt: a.now})
	if err != nil {
		return store.AgentProject{}, fmt.Errorf("store a project: %w", err)
	}
	a.changed[id] = true
	return project, nil
}

func (a *arrangement) learn(ctx context.Context, project store.AgentProject, found site) (store.AgentProject, error) {
	learnt := project
	if found.kind == nodelink.PlaceRepository {
		learnt.Kind = projectOfRepository
	}
	if found.remote != "" && project.Repository == "" {
		learnt.Repository, learnt.Name = found.remote, found.name()
	}
	return learnt, a.save(ctx, project, learnt)
}

func (a *arrangement) save(ctx context.Context, before, after store.AgentProject) error {
	if before == after {
		return nil
	}
	a.changed[after.ID] = true
	return wrapped(a.queries.SaveAgentProject(ctx, store.SaveAgentProjectParams{
		ID: after.ID, Kind: after.Kind, Name: after.Name, Title: after.Title, Repository: after.Repository, Hidden: after.Hidden, ManagerID: after.ManagerID, ManagerChosen: after.ManagerChosen,
	}), "save a project")
}

func (a *arrangement) absorbWithoutKeys(ctx context.Context, other uuid.UUID, project store.AgentProject) (store.AgentProject, error) {
	left, err := a.queries.CountAgentProjectKeys(ctx, other)
	if err != nil {
		return project, fmt.Errorf("count how a project is recognised: %w", err)
	}
	if left > 0 {
		return project, nil
	}
	absorbed, err := a.queries.GetAgentProject(ctx, other)
	if err != nil {
		return project, fmt.Errorf("read a project: %w", err)
	}
	joined := project
	joined.Title, joined.Hidden = cmp.Or(project.Title, absorbed.Title), project.Hidden && absorbed.Hidden
	if !project.ManagerChosen {
		joined.ManagerID, joined.ManagerChosen = nil, absorbed.ManagerChosen
	}
	if absorbed.ManagerChosen && !project.ManagerChosen {
		joined.ManagerID = absorbed.ManagerID
	}
	if err := a.join(ctx, absorbed, project); err != nil {
		return project, err
	}
	return joined, a.save(ctx, project, joined)
}

func (a *arrangement) join(ctx context.Context, from, into store.AgentProject) error {
	a.changed[from.ID], a.changed[into.ID] = true, true
	if err := a.queries.MoveAgentProjectKeys(ctx, store.MoveAgentProjectKeysParams{From: from.ID, Into: into.ID}); err != nil {
		return fmt.Errorf("join how two projects are recognised: %w", err)
	}
	if err := a.queries.MoveAgentProjectFolders(ctx, store.MoveAgentProjectFoldersParams{From: from.ID, Into: into.ID}); err != nil {
		return fmt.Errorf("join the folders of two projects: %w", err)
	}
	if err := a.queries.MoveAgentSessions(ctx, store.MoveAgentSessionsParams{From: from.ID, Into: into.ID, Chosen: from.Kind == projectOfSession}); err != nil {
		return fmt.Errorf("join the sessions of two projects: %w", err)
	}
	return wrapped(a.queries.DeleteAgentProject(ctx, from.ID), "remove a joined project")
}

func (a *arrangement) setApart(ctx context.Context, found site) error {
	if err := a.keepFolder(ctx, found, nil); err != nil {
		return err
	}
	return a.setSessionsApart(ctx, found.nodeID, found.directory)
}

func (a *arrangement) setSessionsApart(ctx context.Context, nodeID, directory string) error {
	sessions, err := a.queries.ListAgentSessionsToSetApart(ctx, store.ListAgentSessionsToSetApartParams{NodeID: nodeID, Directory: directory})
	if err != nil {
		return fmt.Errorf("list the sessions of a folder: %w", err)
	}
	for _, id := range sessions {
		project, err := a.create(ctx, projectOfSession, "", "")
		if err != nil {
			return err
		}
		if err := a.queries.PlaceAgentSession(ctx, store.PlaceAgentSessionParams{ID: id, ProjectID: project.ID}); err != nil {
			return fmt.Errorf("give a session a place of its own: %w", err)
		}
	}
	return nil
}

func (s *Service) ProjectsOf(ctx context.Context, sessionIDs []uuid.UUID) (map[uuid.UUID]uuid.UUID, error) {
	rows, err := s.queries.ListProjectsOfAgentSessions(ctx, sessionIDs)
	if err != nil {
		return nil, fmt.Errorf("list the projects of sessions: %w", err)
	}
	projectIDs := make(map[uuid.UUID]uuid.UUID, len(rows))
	for _, row := range rows {
		projectIDs[row.ID] = row.ProjectID
	}
	return projectIDs, nil
}
