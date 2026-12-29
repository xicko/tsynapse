package agents

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const noRoomInTime = "its computer was too busy for 24 hours"

func (s *Service) queuedFor(ctx context.Context, workerID uuid.UUID) ([]store.AgentCrewNote, error) {
	queued, err := s.queries.ListQueuedAgentCrewNotes(ctx, workerID)
	if err != nil {
		return nil, fmt.Errorf("list the messages of a manager that wait: %w", err)
	}
	return queued, nil
}

func (s *Service) roomToContinue(ctx context.Context, managerID uuid.UUID, worker store.AgentSession) (settles func(hasBegun bool), lacks string, err error) {
	if !isResting(worker.State) {
		return func(bool) {}, "", nil
	}
	queued, err := s.queuedFor(ctx, worker.ID)
	if err != nil {
		return nil, "", err
	}
	if len(queued) > 0 {
		return nil, "an earlier message waits there", nil
	}
	return s.roomForTurn(ctx, managerID, worker)
}

func (s *Service) roomForTurn(ctx context.Context, managerID uuid.UUID, worker store.AgentSession) (settles func(hasBegun bool), lacks string, err error) {
	computer := crewComputer{nodeID: worker.NodeID}
	for _, nodeID := range s.pausedNodes(ctx) {
		computer.isPaused = computer.isPaused || nodeID == worker.NodeID
	}
	if !computer.isPaused {
		computer.load, computer.isMute = s.loadOf(ctx, worker.NodeID)
	}
	taken, release, err := s.takeRoom(ctx, managerID, computer)
	if err != nil {
		return nil, "", err
	}
	if lacks := taken.lacks(); lacks != "" {
		release()
		return nil, lacks, nil
	}
	return func(hasBegun bool) {
		if hasBegun {
			time.AfterFunc(s.crew.places.settling, release)
			return
		}
		release()
	}, "", nil
}

func (s *Service) queueForWorker(ctx context.Context, id uuid.UUID, worker store.AgentSession, text, name, lacks string) (string, error) {
	note := store.AddAgentCrewNoteParams{ID: id, WorkerID: worker.ID, Kind: noteQueued, Body: text, At: s.now()}
	err := s.queries.AddAgentCrewNote(ctx, note)
	s.recordOutcome(ctx, messageAction, worker.ID, err)
	if err != nil {
		return "", fmt.Errorf("keep a message of a manager until there is room: %w", err)
	}
	kept := s.renameWorker(ctx, &worker, name)
	return s.named(worker, s.computer(ctx, worker.NodeID)) + " cannot go on now, because its computer has no room: " + lacks +
		". Your message waits in the hub and arrives by itself as soon as there is room, for at most 24 hours. The answer then comes to you like always." + kept, nil
}

func (s *Service) dropQueued(ctx context.Context, workerID uuid.UUID) (bool, error) {
	dropped, err := s.queries.DropQueuedAgentCrewNotes(ctx, store.DropQueuedAgentCrewNotesParams{WorkerID: workerID, At: s.now()})
	if err != nil {
		return false, fmt.Errorf("drop the messages of a manager that wait: %w", err)
	}
	return dropped > 0, nil
}

func (s *Service) deliverQueuedToCrew(ctx context.Context) error {
	queues, err := s.queries.ListAgentCrewQueues(ctx)
	if err != nil {
		return fmt.Errorf("list the workers with messages that wait: %w", err)
	}
	onNode := map[string][]uuid.UUID{}
	for _, queue := range queues {
		onNode[queue.NodeID] = append(onNode[queue.NodeID], queue.ID)
	}
	group := errgroup.Group{}
	group.SetLimit(deliveriesAtOnce)
	for _, workers := range onNode {
		group.Go(func() error {
			var failures []error
			for _, workerID := range workers {
				if err := s.deliverToWorker(ctx, workerID); err != nil && !errors.Is(err, errUnknownSession) {
					failures = append(failures, fmt.Errorf("deliver the messages of a manager to %s: %w", workerID, err))
				}
			}
			return errors.Join(failures...)
		})
	}
	return group.Wait()
}

func (s *Service) deliverToWorker(running context.Context, workerID uuid.UUID) error {
	release, err := s.locks.acquire(running, workerID)
	if err != nil {
		return err
	}
	defer release()
	ctx := context.WithoutCancel(running)
	for running.Err() == nil {
		queued, err := s.queuedFor(ctx, workerID)
		if err != nil || len(queued) == 0 {
			return err
		}
		if hasLeft, err := s.deliverNote(ctx, queued[0]); err != nil || !hasLeft {
			return err
		}
	}
	return nil
}

func (s *Service) deliverNote(ctx context.Context, note store.AgentCrewNote) (hasLeft bool, err error) {
	worker, err := s.find(ctx, note.WorkerID)
	if err != nil {
		return false, err
	}
	if s.now().Sub(note.At) >= messageKeptFor {
		return true, s.missNote(ctx, worker, note, noRoomInTime)
	}
	if worker.State == stateWaiting || !s.isLinked(worker.NodeID) || !s.hasCompared(worker.NodeID) {
		return false, nil
	}
	manager, err := s.leaderOf(ctx, worker)
	if err != nil {
		return true, s.missFor(ctx, worker, note, err)
	}
	if err := s.mayReach(ctx, manager, worker); err != nil {
		return true, s.missFor(ctx, worker, note, err)
	}
	settles := func(bool) {}
	if isResting(worker.State) {
		var lacks string
		if settles, lacks, err = s.roomForTurn(ctx, manager.session.ID, worker); err != nil || lacks != "" {
			return false, err
		}
	}
	refusal := s.pass(ctx, worker, request{text: fromManager(messageOpening, note.Body), messageID: note.ID.String(), isKept: true})
	settles(refusal == nil)
	switch {
	case refusal == nil:
	case isAway(refusal), mayWorkLater(refusal), errors.Is(refusal, errStillTelling):
		return false, nil
	default:
		return true, s.missNote(ctx, worker, note, explain(refusal))
	}
	if err := s.noteAsker(ctx, worker.ID, askerOf(manager.session)); err != nil {
		return true, err
	}
	return true, s.settleNote(ctx, worker, store.SettleQueuedAgentCrewNoteParams{ID: note.ID, Kind: noteSent, ToldAt: new(s.now())})
}

func (s *Service) leaderOf(ctx context.Context, worker store.AgentSession) (seat, error) {
	taken, err := s.seatFor(ctx, worker)
	if err != nil {
		return seat{}, err
	}
	if taken.project.ManagerID == nil {
		return seat{}, errNotLeading
	}
	manager, err := s.find(ctx, *taken.project.ManagerID)
	if err != nil {
		return seat{}, err
	}
	if !s.isStillWanted(manager) {
		return seat{}, errAskerGone
	}
	return seat{session: manager, project: taken.project, role: nodelink.CrewManager}, nil
}

func (s *Service) missFor(ctx context.Context, worker store.AgentSession, note store.AgentCrewNote, refusal error) error {
	reason, isKnown := whyCrewFailed(refusal)
	if !isKnown {
		return refusal
	}
	return s.missNote(ctx, worker, note, strings.TrimSuffix(reason, "."))
}

func (s *Service) missNote(ctx context.Context, worker store.AgentSession, note store.AgentCrewNote, reason string) error {
	return s.settleNote(ctx, worker, store.SettleQueuedAgentCrewNoteParams{ID: note.ID, Kind: noteUndelivered, Body: reason})
}

func (s *Service) settleNote(ctx context.Context, worker store.AgentSession, settled store.SettleQueuedAgentCrewNoteParams) error {
	if err := s.queries.SettleQueuedAgentCrewNote(ctx, settled); err != nil {
		return fmt.Errorf("note what became of a message of a manager: %w", err)
	}
	if worker.ProjectID != nil {
		s.crew.ring(*worker.ProjectID)
	}
	return nil
}
