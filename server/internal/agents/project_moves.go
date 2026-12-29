package agents

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	placeAction         = "agent.place"
	changeProjectAction = "agent.project.change"
	mergeProjectAction  = "agent.project.merge"

	roleManager = "manager"
	roleWorker  = "worker"
	roleNone    = "none"
)

var (
	errUnknownProject = errors.New("the project does not exist")
	errOneSession     = errors.New("this session belongs to no project, so nothing can be moved to it")
	errSameProject    = errors.New("a project cannot be joined with itself")
	errNeedsManager   = errors.New("the project needs a manager first, choose another one")
	errStaysManager   = errors.New("choose the next manager instead")
	errNotInProject   = errors.New("this session belongs to another project")
	errNoProjectYet   = errors.New("the project of this session is not known yet, try again")
)

func (w wishes) leads() bool {
	return w.role != nil && *w.role == roleManager
}

func samePlace(left, right store.AgentSession) bool {
	return left.ProjectID == right.ProjectID || left.ProjectID != nil && right.ProjectID != nil && *left.ProjectID == *right.ProjectID
}

func (a *arrangement) project(ctx context.Context, id uuid.UUID) (store.AgentProject, error) {
	project, err := a.queries.GetAgentProject(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.AgentProject{}, errUnknownProject
	}
	if err != nil {
		return store.AgentProject{}, fmt.Errorf("read a project: %w", err)
	}
	return project, nil
}

func (a *arrangement) begin(ctx context.Context, session store.AgentSession, found site, order order) (store.AgentSession, error) {
	if session.IsQuestion {
		return session, nil
	}
	if err := a.settle(ctx, found); err != nil {
		return store.AgentSession{}, err
	}
	placed, err := a.queries.GetAgentSession(ctx, session.ID)
	if err != nil {
		return store.AgentSession{}, fmt.Errorf("read a new agent session: %w", err)
	}
	if order.manager != nil {
		return a.hire(ctx, placed, *order.manager)
	}
	if placed.ProjectID == nil || order.begunBy == begunBySchedule || order.begunBy == begunByRepair || order.judges != nil {
		return placed, nil
	}
	if err := a.queries.ShowAgentProject(ctx, *placed.ProjectID); err != nil {
		return store.AgentSession{}, fmt.Errorf("show a project: %w", err)
	}
	if order.asManager {
		return placed, a.lead(ctx, placed)
	}
	if order.fork.source != nil {
		return placed, nil
	}
	return placed, wrapped(a.queries.SucceedAgentManager(ctx, store.SucceedAgentManagerParams{ID: *placed.ProjectID, Next: placed.ID}), "replace an ended manager")
}

func (a *arrangement) lead(ctx context.Context, session store.AgentSession) error {
	a.changed[*session.ProjectID] = true
	return wrapped(a.queries.ChooseAgentManager(ctx, store.ChooseAgentManagerParams{ID: *session.ProjectID, Manager: session.ID}), "choose a manager")
}

func (a *arrangement) move(ctx context.Context, session store.AgentSession, wanted wishes) (store.AgentSession, error) {
	if session.IsQuestion && (wanted.project != nil || wanted.role != nil) {
		return store.AgentSession{}, errQuestionApart
	}
	if wanted.project != nil {
		if err := a.moveTo(ctx, session, *wanted.project, wanted.mayLead); err != nil {
			return store.AgentSession{}, err
		}
	}
	if wanted.newProject != "" {
		if err := a.makeFor(ctx, session, wanted); err != nil {
			return store.AgentSession{}, err
		}
	}
	moved, err := a.queries.GetAgentSession(ctx, session.ID)
	if err != nil {
		return store.AgentSession{}, fmt.Errorf("read a moved agent session: %w", err)
	}
	if wanted.role != nil {
		if err := a.give(ctx, moved, *wanted.role, wanted.mayLead || wanted.leads()); err != nil {
			return store.AgentSession{}, err
		}
		moved.IsWorker = *wanted.role == roleWorker
	}
	for _, place := range []*uuid.UUID{session.ProjectID, moved.ProjectID} {
		if place != nil && !samePlace(session, moved) {
			a.changed[*place] = true
		}
	}
	return moved, nil
}

func (a *arrangement) moveTo(ctx context.Context, session store.AgentSession, wanted string, mayLead bool) error {
	if wanted == "" {
		if err := a.queries.LetGoOfAgentSession(ctx, store.LetGoOfAgentSessionParams{ID: session.ID, MayLead: mayLead}); err != nil {
			return fmt.Errorf("give a session back to its folder: %w", err)
		}
		return a.settle(ctx, site{nodeID: session.NodeID, directory: session.Directory})
	}
	id, err := uuid.Parse(wanted)
	if err != nil {
		return errUnknownProject
	}
	if session.ProjectID != nil && *session.ProjectID == id {
		return nil
	}
	project, err := a.project(ctx, id)
	if err != nil {
		return err
	}
	if project.Kind == projectOfSession {
		return errOneSession
	}
	return wrapped(a.queries.PlaceAgentSession(ctx, store.PlaceAgentSessionParams{ID: session.ID, ProjectID: id, ProjectChosen: true, MayLead: mayLead}), "move a session")
}

func (a *arrangement) give(ctx context.Context, session store.AgentSession, role string, mayLead bool) error {
	if session.ProjectID == nil {
		return errNoProjectYet
	}
	project, err := a.project(ctx, *session.ProjectID)
	if err != nil {
		return err
	}
	leads := project.ManagerID != nil && *project.ManagerID == session.ID
	if role == roleNone && leads {
		return errStaysManager
	}
	err = a.queries.PlaceAgentSession(ctx, store.PlaceAgentSessionParams{
		ID: session.ID, ProjectID: project.ID, ProjectChosen: session.ProjectChosen, IsWorker: role == roleWorker, MayLead: mayLead,
	})
	if err != nil {
		return fmt.Errorf("give a session its role: %w", err)
	}
	a.changed[project.ID] = true
	if role == roleManager {
		return a.lead(ctx, session)
	}
	if role != roleWorker {
		return nil
	}
	if err := a.elect(ctx); err != nil {
		return err
	}
	if project, err = a.project(ctx, project.ID); err != nil {
		return err
	}
	if project.ManagerID == nil {
		return errNeedsManager
	}
	return nil
}

type projectWishes struct {
	title   *string
	hidden  *bool
	pinned  *bool
	manager *uuid.UUID
}

func (s *Service) reshape(ctx context.Context, id uuid.UUID, wanted projectWishes) error {
	return s.arrange(ctx, func(ctx context.Context, made *arrangement) error {
		project, err := made.project(ctx, id)
		if err != nil {
			return err
		}
		shaped := project
		if wanted.title != nil {
			shaped.Title = shorten.Line(*wanted.title, titleLimit)
		}
		if wanted.hidden != nil {
			shaped.Hidden = *wanted.hidden
		}
		if err := made.save(ctx, project, shaped); err != nil {
			return err
		}
		if wanted.manager != nil {
			if err := made.appoint(ctx, shaped, *wanted.manager); err != nil {
				return err
			}
			shaped.ManagerID = wanted.manager
		}
		if wanted.pinned != nil {
			return made.pin(ctx, shaped, *wanted.pinned)
		}
		return nil
	})
}

func (a *arrangement) appoint(ctx context.Context, project store.AgentProject, sessionID uuid.UUID) error {
	session, err := lockSession(ctx, a.queries, sessionID)
	if err != nil {
		return err
	}
	if session.ProjectID == nil || *session.ProjectID != project.ID {
		return errNotInProject
	}
	if _, err := a.queries.OrganizeAgentSession(ctx, wishes{role: new(roleManager)}.in(session)); err != nil {
		return fmt.Errorf("take a manager from the archive: %w", err)
	}
	return a.give(ctx, session, roleManager, true)
}

func (a *arrangement) pin(ctx context.Context, project store.AgentProject, pinned bool) error {
	a.changed[project.ID] = true
	if !pinned {
		return wrapped(a.queries.UnpinAgentProject(ctx, project.ID), "unpin a project")
	}
	if project.ManagerID == nil {
		return errNeedsManager
	}
	manager, err := lockSession(ctx, a.queries, *project.ManagerID)
	if err != nil {
		return err
	}
	_, err = a.queries.OrganizeAgentSession(ctx, wishes{pinned: &pinned}.in(manager))
	return wrapped(err, "pin a manager")
}

func (s *Service) merge(ctx context.Context, from, into uuid.UUID) error {
	if from == into {
		return errSameProject
	}
	return s.arrange(ctx, func(ctx context.Context, made *arrangement) error {
		source, err := made.project(ctx, from)
		if err != nil {
			return err
		}
		target, err := made.project(ctx, into)
		if err != nil {
			return err
		}
		if target.Kind == projectOfSession {
			return errOneSession
		}
		if err := made.join(ctx, source, target); err != nil {
			return err
		}
		joined := target
		if target.Repository == "" && source.Repository != "" && target.Kind != projectOfRepository {
			joined.Kind, joined.Repository = source.Kind, source.Repository
		}
		return made.save(ctx, target, joined)
	})
}
