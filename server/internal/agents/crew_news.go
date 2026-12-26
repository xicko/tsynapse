package agents

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const newsAtOnce = 12

func (c *change) noteForManager(ctx context.Context) error {
	kind := c.newsKind()
	if kind == "" || !c.session.IsWorker || c.session.ProjectID == nil {
		return nil
	}
	if err := c.queries.OvertakeAgentCrewNotes(ctx, store.OvertakeAgentCrewNotesParams{WorkerID: c.session.ID, At: c.now}); err != nil {
		return fmt.Errorf("replace what a manager was not told yet: %w", err)
	}
	id, err := newNoteID()
	if err != nil {
		return err
	}
	note := store.AddAgentCrewNoteParams{ID: id, WorkerID: c.session.ID, Kind: kind, At: c.now}
	switch kind {
	case noteEnded:
		note.ToldAt = &c.now
	case noteFailed:
		note.Body = c.session.Failure
	}
	if err := c.queries.AddAgentCrewNote(ctx, note); err != nil {
		return fmt.Errorf("keep news for a manager: %w", err)
	}
	c.noted = true
	return nil
}

func (c *change) newsKind() string {
	switch {
	case c.byManager:
		return noteEnded
	case c.outcome.unanswered != "":
		return noteUnanswered
	case c.outcome.text == finishedOutcome:
		return noteFinished
	case c.outcome.text == stoppedOutcome:
		return noteStopped
	case c.outcome.text == failedOutcome:
		return noteFailed
	case c.paused:
		return notePaused
	case c.limited:
		return noteLimit
	default:
		return ""
	}
}

func (s *Service) announceCrew(made *change) {
	if made.session.ProjectID == nil || !made.session.IsWorker || !made.touched {
		return
	}
	s.crew.ring(*made.session.ProjectID)
	if made.noted {
		s.expectDeliveries()
	}
}

func (s *Service) newsOf(ctx context.Context, projectID uuid.UUID) (text string, told []uuid.UUID, err error) {
	news, err := s.queries.ListAgentCrewNews(ctx, store.ListAgentCrewNewsParams{ProjectID: projectID, RowLimit: newsAtOnce})
	if err != nil {
		return "", nil, fmt.Errorf("list the news of workers: %w", err)
	}
	if len(news) == 0 {
		return "", nil, nil
	}
	limit := min(max(crewTotalLimit/len(news), leastSaid), crewSaidLimit)
	parts := []string{newsOpening}
	for _, item := range news {
		part, err := s.newsLine(ctx, item.AgentCrewNote, item.AgentSession, limit)
		if err != nil {
			return "", nil, err
		}
		parts = append(parts, part)
		told = append(told, item.AgentCrewNote.ID)
	}
	return strings.Join(parts, "\n\n"), told, nil
}

func (s *Service) newsLine(ctx context.Context, note store.AgentCrewNote, worker store.AgentSession, limit int) (string, error) {
	name := s.named(worker, s.computer(ctx, worker.NodeID))
	switch note.Kind {
	case noteMessage:
		return name + " writes to you:\n\n" + quoted(clipped(note.Body, limit)), nil
	case noteFailed:
		name += " failed: " + oneLine(note.Body, detailLimit) + "."
	case noteStopped:
		return name + " was stopped by the owner.", nil
	case notePaused:
		return "The owner stopped the turn of " + name + ". It rests.", nil
	case noteLimit:
		return name + " reached its usage limit and " + s.doing(worker, false) + ".", nil
	case noteUnanswered:
		name += " stopped its turn, because the owner did not answer its request."
	default:
		name += " ended its turn."
	}
	if worker.WorktreeBranch != "" {
		name += " Its branch is " + worker.WorktreeBranch + "."
	}
	left, err := s.queries.ListOpenAgentTodos(ctx, worker.ID)
	if err != nil {
		return "", fmt.Errorf("list what a worker left for the owner: %w", err)
	}
	if len(left) > 0 {
		name += fmt.Sprintf(" Open entries that it left for the owner: %d.", len(left))
	}
	said, err := s.lastSaid(ctx, worker.ID, 1)
	if err != nil || len(said) == 0 {
		return name, err
	}
	return name + " Its last message:\n\n" + quoted(clipped(said[0], limit)), nil
}

func (s *Service) noteTold(ctx context.Context, told []uuid.UUID) error {
	if err := s.queries.NoteToldAgentCrewNews(ctx, store.NoteToldAgentCrewNewsParams{Ids: told, At: s.now()}); err != nil {
		return fmt.Errorf("note what a manager was told: %w", err)
	}
	return nil
}

func (s *Service) waitForWorkers(ctx context.Context, asking seat, wanted nodelink.CrewWait) (string, error) {
	patience := nodelink.LongestCrewWait
	if wanted.Seconds > 0 {
		patience = min(patience, time.Duration(wanted.Seconds)*time.Second)
	}
	over := time.NewTimer(patience)
	defer over.Stop()
	for {
		bell := s.crew.bell(asking.project.ID)
		count, err := s.crewCount(ctx, asking.project.ID, asking.session.ID)
		if err != nil {
			return "", err
		}
		text, told, err := s.newsOf(ctx, asking.project.ID)
		switch {
		case err != nil:
			return "", err
		case len(told) > 0:
			return text, s.noteTold(ctx, told)
		case count.AtWork == 0:
			return "There are no news, and no worker is at work.", nil
		case count.Busy == 0:
			return "There are no news. Every worker that is at work waits for the owner or for a usage limit. End your turn, the news come to you by themselves.", nil
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-over.C:
			return "There are no news yet. End your turn if you have nothing else to do. The news come to you by themselves, and you go on then.", nil
		case <-bell:
		}
	}
}

func (s *Service) tellManagers(ctx context.Context) error {
	managers, err := s.queries.ListAgentManagersWithNews(ctx)
	if err != nil {
		return fmt.Errorf("list the managers with news: %w", err)
	}
	group := errgroup.Group{}
	group.SetLimit(deliveriesAtOnce)
	for _, manager := range managers {
		if !s.isLinked(manager.NodeID) {
			continue
		}
		group.Go(func() error {
			if err := s.tellManager(context.WithoutCancel(ctx), manager.ID); err != nil && !errors.Is(err, errUnknownSession) {
				return fmt.Errorf("tell the manager %s about its workers: %w", manager.ID, err)
			}
			return nil
		})
	}
	return group.Wait()
}

func (s *Service) tellManager(ctx context.Context, sessionID uuid.UUID) error {
	release, err := s.locks.acquire(ctx, sessionID)
	if err != nil {
		return err
	}
	defer release()
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return err
	}
	leading, err := s.seatFor(ctx, session)
	if err != nil || leading.role != nodelink.CrewManager || session.State != stateIdle || session.QueueHeld != "" || session.Continues != "" || !s.isStillWanted(session) {
		return err
	}
	waiting, err := s.queries.ListWaitingAgentMessages(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("list waiting agent messages: %w", err)
	}
	if len(waiting) > 0 {
		return nil
	}
	text, told, err := s.newsOf(ctx, leading.project.ID)
	if err != nil || len(told) == 0 {
		return err
	}
	refusal := s.pass(ctx, session, request{text: text, messageID: newsID(told)})
	if refusal != nil && (isAway(refusal) || mayWorkLater(refusal)) {
		return nil
	}
	if refusal != nil {
		s.logger.Warn("a manager cannot hear of its workers", "session", sessionID, "error", refusal)
	}
	return s.noteTold(ctx, told)
}

func newsID(told []uuid.UUID) string {
	written := make([]string, 0, len(told))
	for _, id := range told {
		written = append(written, id.String())
	}
	slices.Sort(written)
	return uuid.NewSHA1(told[0], []byte(strings.Join(written, " "))).String()
}

func (s *Service) isHeardByManager(ctx context.Context, session store.AgentSession) bool {
	if !session.IsWorker {
		return false
	}
	taken, err := s.seatFor(ctx, session)
	if err != nil || taken.project.ManagerID == nil {
		return false
	}
	manager, err := s.find(ctx, *taken.project.ManagerID)
	return err == nil && hears(manager) && manager.QueueHeld == "" && manager.Continues == "" && s.isStillWanted(manager) && s.isLinked(manager.NodeID)
}

func (s *Service) goesOnWithWorkers(ctx context.Context, session store.AgentSession, ended outcome) bool {
	if ended.text != finishedOutcome || ended.unanswered != "" || session.IsWorker {
		return false
	}
	leading, err := s.seatFor(ctx, session)
	if err != nil || leading.role != nodelink.CrewManager {
		return false
	}
	isNews, err := s.queries.WasAgentPromptedByCrew(ctx, session.ID)
	if err != nil || !isNews {
		return false
	}
	count, err := s.crewCount(ctx, leading.project.ID, session.ID)
	return err == nil && count.Busy > 0
}
