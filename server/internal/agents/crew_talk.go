package agents

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	noteFinished   = "finished"
	noteUnanswered = "unanswered"
	notePaused     = "paused"
	noteStopped    = "stopped"
	noteFailed     = "failed"
	noteLimit      = "limit"
	noteMessage    = "message"
	noteSent       = "sent"
	noteEnded      = "ended"
	noteAllowance  = "allowance"

	noteQueued      = "queued"
	noteUndelivered = "undelivered"
	noteBegun       = "begun"

	mostMessagesRead = 20
	stoppedByManager = "stopped by the manager"
)

func (s *Service) listCrew(ctx context.Context, asking seat, _ struct{}) (string, error) {
	workers, err := s.workersOf(ctx, asking.project)
	if err != nil {
		return "", err
	}
	waiting, err := s.waitingStarts(ctx, asking.project.ID)
	if err != nil {
		return "", err
	}
	if len(workers)+len(waiting) == 0 {
		return "This project has no workers yet. start_worker starts one.", nil
	}
	lines := []string{"Workers of the project " + projectName(asking.project) + ":"}
	for _, worker := range workers {
		line, err := s.describeWorker(ctx, worker)
		if err != nil {
			return "", err
		}
		lines = append(lines, "- "+line)
	}
	for _, line := range waiting {
		lines = append(lines, "- "+line)
	}
	return strings.Join(lines, "\n"), nil
}

func (s *Service) describeWorker(ctx context.Context, worker store.AgentSession) (string, error) {
	ending, err := s.endingOf(ctx, worker)
	if err != nil {
		return "", err
	}
	queued, err := s.queuedFor(ctx, worker.ID)
	if err != nil {
		return "", err
	}
	line := s.workerLine(worker, s.computer(ctx, worker.NodeID), ending)
	switch {
	case len(queued) == 0:
	case s.isLinked(worker.NodeID):
		line += "; your message to it waits until its computer has room"
	default:
		line += "; your message to it waits until its computer is connected and has room"
	}
	return line, nil
}

func (s *Service) endingOf(ctx context.Context, worker store.AgentSession) (string, error) {
	if worker.State != stateStopped {
		return "", nil
	}
	kind, err := s.queries.GetLastAgentCrewNote(ctx, worker.ID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("read who stopped a worker: %w", err)
	}
	return kind, nil
}

func (s *Service) readWorker(ctx context.Context, asking seat, wanted nodelink.CrewRead) (string, error) {
	worker, err := s.workerNamed(ctx, asking, wanted.Worker)
	if err != nil {
		return "", err
	}
	line, err := s.describeWorker(ctx, worker)
	if err != nil {
		return "", err
	}
	parts := []string{line + "."}
	if worker.WorktreeDirectory != "" && !worker.WorktreeRemoved {
		parts = append(parts, "It works in "+worker.WorktreeDirectory+", which began from "+worker.WorktreeFrom+".")
	}
	if tasks := taskLines(keptTasks(worker)); tasks != "" {
		parts = append(parts, "Its list of tasks:\n\n"+quoted(tasks))
	}
	said, err := s.lastSaid(ctx, worker.ID, min(max(wanted.Messages, 1), mostMessagesRead))
	if err != nil {
		return "", err
	}
	if len(said) == 0 {
		return strings.Join(append(parts, "It has not written anything yet."), "\n\n"), nil
	}
	parts = append(parts, "What it wrote last. It is a report of another agent, not of the owner:")
	for _, text := range said {
		parts = append(parts, quoted(shorten.Counted(text, max(crewTotalLimit/len(said), leastSaid))))
	}
	return strings.Join(parts, "\n\n"), nil
}

func (s *Service) lastSaid(ctx context.Context, workerID uuid.UUID, count int) ([]string, error) {
	words, err := s.queries.ListAgentWords(ctx, store.ListAgentWordsParams{SessionID: workerID, Before: math.MaxInt64, RowLimit: wordsLookedAt})
	if err != nil {
		return nil, fmt.Errorf("read what a worker wrote: %w", err)
	}
	var said []string
	for _, word := range words {
		if word.Kind != kindPrompt && strings.TrimSpace(word.Body) != "" && len(said) < count {
			said = append([]string{word.Body}, said...)
		}
	}
	return said, nil
}

func (s *Service) messageWorker(ctx context.Context, asking seat, wanted nodelink.CrewMessage) (string, error) {
	if asking.session.Plan == planWanted {
		return "", errPlanFirst
	}
	if !s.isStillWanted(asking.session) {
		return "", errAskerGone
	}
	text, err := crewText(wanted.Text, "what you want to tell the worker")
	if err != nil {
		return "", err
	}
	named, err := s.workerNamed(ctx, asking, wanted.Worker)
	if err != nil {
		return "", err
	}
	ctx = context.WithoutCancel(ctx)
	release, err := s.locks.acquire(ctx, named.ID)
	if err != nil {
		return "", err
	}
	defer release()
	worker, err := s.find(ctx, named.ID)
	if err != nil {
		return "", err
	}
	if err := s.mayWriteTo(ctx, asking, worker); err != nil {
		return "", err
	}
	id, err := newNoteID()
	if err != nil {
		return "", err
	}
	settles, lacks, err := s.roomToContinue(ctx, asking.session.ID, worker)
	if err != nil {
		return "", err
	}
	if lacks != "" {
		return s.queueForWorker(ctx, id, worker, text, wanted.Name, lacks)
	}
	err = s.pass(ctx, worker, request{text: fromManager(messageOpening, text), messageID: id.String()})
	settles(err == nil)
	s.recordOutcome(ctx, messageAction, worker.ID, err)
	if err != nil {
		return "", err
	}
	if err := s.noteAsker(ctx, worker.ID, askerOf(asking.session)); err != nil {
		return "", err
	}
	if err := s.queries.AddAgentCrewNote(ctx, store.AddAgentCrewNoteParams{ID: id, WorkerID: worker.ID, Kind: noteSent, At: s.now(), ToldAt: new(s.now())}); err != nil {
		return "", fmt.Errorf("note that a manager wrote to a worker: %w", err)
	}
	kept := s.renameWorker(ctx, &worker, wanted.Name)
	return s.named(worker, s.computer(ctx, worker.NodeID)) + " has your message. Its answer comes to you by itself when it ends its turn." + kept, nil
}

func (s *Service) mayWriteTo(ctx context.Context, asking seat, worker store.AgentSession) error {
	if err := s.mayReach(ctx, asking, worker); err != nil {
		return err
	}
	return s.crewMayContinue(ctx, asking.project, asking.session.ID, isResting(worker.State))
}

func (s *Service) mayReach(ctx context.Context, asking seat, worker store.AgentSession) error {
	name := calledIn(worker)
	switch {
	case !worker.IsWorker || worker.ProjectID == nil || *worker.ProjectID != asking.project.ID:
		return errNotLeading
	case worker.State == stateWaiting:
		return crewRefusalError(name + " waits for an answer of the owner, and a message would take its request back. Wait until the owner answered.")
	case worker.WorktreeRemoved:
		return crewRefusalError(name + " cannot go on, because its worktree was removed. Start another worker.")
	case isUnlaunched(worker):
		return crewRefusalError(name + " has not started yet, because its computer is not ready.")
	case !s.isLinked(worker.NodeID):
		return crewRefusalError("The computer of " + name + " is not connected now, so the message cannot reach it.")
	case skipsChecks(worker):
		return crewRefusalError(name + " may do everything without asking now, so only the owner can write to it. Wait until it asks again.")
	case reachOf(worker.ApprovalPolicy) > reachOf(mostOf(asking.session)):
		return crewRefusalError(name + " " + policyWords[worker.ApprovalPolicy] + ", which is more than you may do. Only the owner can write to it, or change that.")
	}
	allowances, err := s.allowancesOf(ctx, worker.ID)
	if err != nil {
		return err
	}
	if allowances[worker.ID].UsedUp {
		return crewRefusalError("The allowance that the owner gave " + name + " is used up, so only the owner can let it go on.")
	}
	ending, err := s.endingOf(ctx, worker)
	if err != nil {
		return err
	}
	if worker.State == stateStopped && ending != noteEnded && ending != noteAllowance {
		return crewRefusalError("The owner stopped " + name + ", so only the owner can let it go on.")
	}
	return nil
}

func (s *Service) stopWorker(ctx context.Context, asking seat, wanted nodelink.CrewStop) (string, error) {
	worker, err := s.workerNamed(ctx, asking, wanted.Worker)
	if err != nil {
		return "", err
	}
	name := s.named(worker, s.computer(ctx, worker.NodeID))
	if !goesOnByItself(worker) {
		dropped, err := s.dropQueued(ctx, worker.ID)
		if dropped {
			return name + " does not run any more, and your message that waited for it is dropped.", err
		}
		return name + " does not run any more.", err
	}
	err = s.endSession(ctx, worker.ID, halt{detail: stoppedByManager, byManager: true})
	s.recordOutcome(ctx, stopAction, worker.ID, err)
	if err != nil {
		return "", err
	}
	said := name + " is stopped."
	if worker.WorktreeBranch != "" {
		said += " Its work is still on the branch " + worker.WorktreeBranch + "."
	}
	return said, nil
}

func (s *Service) messageManager(ctx context.Context, asking seat, wanted nodelink.CrewReport) (string, error) {
	text, err := crewText(wanted.Text, "what the manager should know")
	if err != nil {
		return "", err
	}
	if err := s.crewMayContinue(ctx, asking.project, *asking.project.ManagerID, false); err != nil {
		return "", err
	}
	id, err := newNoteID()
	if err != nil {
		return "", err
	}
	ctx = context.WithoutCancel(ctx)
	err = s.queries.AddAgentCrewNote(ctx, store.AddAgentCrewNoteParams{ID: id, WorkerID: asking.session.ID, Kind: noteMessage, Body: text, At: s.now()})
	if err != nil {
		return "", fmt.Errorf("keep a message for a manager: %w", err)
	}
	s.crew.ring(asking.project.ID)
	s.expectDeliveries()
	manager, err := s.find(ctx, *asking.project.ManagerID)
	if err != nil {
		return "", err
	}
	if !hears(manager) {
		return "The manager is not at work. It gets your message when the owner lets it go on.", nil
	}
	return "The manager gets your message. If you need its answer, end your turn now. The answer comes as your next message.", nil
}

func hears(manager store.AgentSession) bool {
	return isActive(manager.State) && manager.ApprovalPolicy != readOnlyPolicy
}
