package agents

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	newsAtOnce = 12

	newsWhole = 1_500
	newsFirst = 400
	newsLast  = 800
)

func (c *change) noteForManager(ctx context.Context) error {
	kind := c.newsKind()
	if kind == "" || !c.session.IsWorker || c.session.ProjectID == nil {
		return nil
	}
	if c.isQuietStop {
		return c.noteQuietStop(ctx)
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
		if c.session.IsOverloaded {
			note.Body = overloadedAsked
		}
	}
	if err := c.queries.AddAgentCrewNote(ctx, note); err != nil {
		return fmt.Errorf("keep news for a manager: %w", err)
	}
	c.noted = true
	return nil
}

func (c *change) noteQuietStop(ctx context.Context) error {
	id, err := newNoteID()
	if err != nil {
		return err
	}
	note := store.AddAgentCrewNoteParams{ID: id, WorkerID: c.session.ID, Kind: noteStopped, At: c.now, ToldAt: &c.now}
	if err := c.queries.AddAgentCrewNote(ctx, note); err != nil {
		return fmt.Errorf("note that the owner stopped a worker with all others: %w", err)
	}
	return nil
}

func (c *change) newsKind() string {
	switch {
	case c.isQuietStop:
		return noteStopped
	case c.byManager:
		return noteEnded
	case c.byAllowance:
		return noteAllowance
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
	unstarted, err := s.queries.ListUntoldAgentWorkerStarts(ctx, store.ListUntoldAgentWorkerStartsParams{ProjectID: projectID, RowLimit: newsAtOnce})
	if err != nil {
		return "", nil, fmt.Errorf("list the workers that did not start: %w", err)
	}
	if len(news)+len(unstarted) == 0 {
		return "", nil, nil
	}
	limit := min(max(crewTotalLimit/max(len(news), 1), leastSaid), crewSaidLimit)
	parts := []string{newsOpening}
	for _, item := range news {
		part, isCut, err := s.newsLine(ctx, item.AgentCrewNote, item.AgentSession, limit)
		if err != nil {
			return "", nil, err
		}
		if isCut {
			parts[0] = newsOpening + newsShortened
		}
		parts = append(parts, part)
		told = append(told, item.AgentCrewNote.ID)
	}
	for _, start := range unstarted {
		parts = append(parts, start.Outcome)
		told = append(told, start.ID)
	}
	return strings.Join(parts, "\n\n"), told, nil
}

func (s *Service) newsLine(ctx context.Context, note store.AgentCrewNote, worker store.AgentSession, limit int) (line string, isCut bool, err error) {
	name := s.named(worker, s.computer(ctx, worker.NodeID))
	switch note.Kind {
	case noteMessage:
		return name + newsWrote + "\n\n" + quoted(shorten.Counted(note.Body, limit)), false, nil
	case noteFailed:
		name += newsFailed + shorten.Line(note.Body, detailLimit) + "."
	case noteUndelivered:
		return name + newsMissed + shorten.Line(note.Body, detailLimit) + ".", false, nil
	case noteStopped:
		return name + newsStopped, false, nil
	case noteAllowance:
		return name + newsAllowance, false, nil
	case notePaused:
		return newsPaused + name + newsRests, false, nil
	case noteLimit:
		return name + newsLimit + s.doing(worker, "") + ".", false, nil
	case noteBegun:
		return name + newsBegun + branchOf(worker), false, nil
	case noteUnanswered:
		name += newsUnanswered
	default:
		name += newsEnded
	}
	name += branchOf(worker)
	left, err := s.queries.ListOpenAgentTodos(ctx, worker.ID)
	if err != nil {
		return "", false, fmt.Errorf("list what a worker left for the owner: %w", err)
	}
	if len(left) > 0 {
		name += newsLeft + strconv.Itoa(len(left)) + "."
	}
	said, err := s.lastSaid(ctx, worker.ID, 1)
	if err != nil || len(said) == 0 {
		return name, false, err
	}
	short, isCut := shorten.Ends(said[0], newsWhole, newsFirst, newsLast)
	return name + newsSaid + "\n\n" + quoted(short), isCut, nil
}

func branchOf(worker store.AgentSession) string {
	if worker.WorktreeBranch == "" {
		return ""
	}
	return newsBranch + worker.WorktreeBranch + "."
}

func (s *Service) noteTold(ctx context.Context, told []uuid.UUID) error {
	if err := s.queries.NoteToldAgentCrewNews(ctx, store.NoteToldAgentCrewNewsParams{Ids: told, At: s.now()}); err != nil {
		return fmt.Errorf("note what a manager was told: %w", err)
	}
	if err := s.queries.NoteToldAgentWorkerStarts(ctx, store.NoteToldAgentWorkerStartsParams{Ids: told, At: s.now()}); err != nil {
		return fmt.Errorf("note that a manager knows which workers did not start: %w", err)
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
		if err := s.stillLeads(ctx, asking); err != nil {
			return "", err
		}
		count, err := s.crewCount(ctx, asking.project.ID, asking.session.ID)
		if err != nil {
			return "", err
		}
		waiting, err := s.waitingStarts(ctx, asking.project.ID)
		if err != nil {
			return "", err
		}
		text, told, err := s.newsOf(ctx, asking.project.ID)
		switch {
		case err != nil:
			return "", err
		case len(told) > 0:
			return text, s.noteTold(ctx, told)
		case count.Busy == 0 && len(waiting) > 0:
			return "There are no news. " + strings.Join(waiting, ". ") + ". End your turn, the news come to you by themselves.", nil
		case count.AtWork == 0:
			return "There are no news, and no worker is at work.", nil
		case count.Busy == 0:
			return "There are no news. Every worker that is at work waits for the owner or for a usage limit. End your turn, the news come to you by themselves.", nil
		}
		away, isAnyHere, err := s.workersAway(ctx, asking.project)
		switch {
		case err != nil:
			return "", err
		case len(away) > 0 && !isAnyHere:
			return "There are no news." + awaySays(away) + " End your turn, the news come to you by themselves.", nil
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-over.C:
			return "There are no news yet." + awaySays(away) + " End your turn if you have nothing else to do. The news come to you by themselves, and you go on then.", nil
		case <-bell:
		}
	}
}

func (s *Service) stillLeads(ctx context.Context, asking seat) error {
	session, err := s.find(ctx, asking.session.ID)
	if err != nil {
		return err
	}
	now, err := s.seatFor(ctx, session)
	if err != nil {
		return err
	}
	if now.role != nodelink.CrewManager || now.project.ID != asking.project.ID || session.Run != asking.session.Run || !isActive(session.State) {
		return errNotLeading
	}
	return nil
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
	if refusal != nil && (isAway(refusal) || mayWorkLater(refusal) || errors.Is(refusal, errAllowanceUsed)) {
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
