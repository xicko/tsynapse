package agents

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	taskShown     = 600
	startsWaiting = 20

	doNotAskAgain = " Do not ask again, unless the owner writes to you about it. Start the worker on another computer, or do the work yourself."

	errManyWaiting = crewRefusalError("Many starts wait for the owner already. End your turn, the news come to you by themselves.")
)

var workerTitle = wording.Say("Start a worker on another computer")

type askOfWorkers struct {
	wasAsked  bool
	isAllowed bool
}

func (s *Service) needOwner(ctx context.Context, asking seat, place workerPlace, provider string, wanted nodelink.CrewStart) (ruleID *uuid.UUID, said string, err error) {
	computer := place.computer
	if computer.nodeID == asking.session.NodeID {
		return nil, "", nil
	}
	if ruleID, err = s.useWorkerRule(ctx, asking.project.ID, computer.nodeID); err != nil || ruleID != nil {
		return ruleID, "", err
	}
	asks, err := s.lastWorkerAsks(ctx, s.queries, asking.project.ID)
	if err != nil {
		return nil, "", err
	}
	if asked, wasAsked := asks[computer.nodeID]; wasAsked {
		mayAsk, err := s.mayAskAgain(ctx, asking, asked)
		if err != nil {
			return nil, "", err
		}
		if !mayAsk {
			return nil, "", crewRefusalError(whyNoWorkers(asked, computer.name) + doNotAskAgain)
		}
	}
	made, err := s.askForWorkers(context.WithoutCancel(ctx), asking, place, provider, wanted)
	if err != nil {
		return nil, "", err
	}
	if made.isAllowed {
		ruleID, err = s.useWorkerRule(ctx, asking.project.ID, computer.nodeID)
		if err == nil && ruleID == nil {
			err = errChanged
		}
		return ruleID, "", err
	}
	return nil, saidOfAsking(computer.name, made.wasAsked), nil
}

func saidOfAsking(computer string, wasAsked bool) string {
	said := "The owner has to allow workers of this project on " + computer + " first, and is asked now."
	if wasAsked {
		said = "The owner is already asked whether workers of this project may run on " + computer + ", and did not answer yet."
	}
	return said + " The start waits in the hub, so do not start this worker again. It begins by itself after a yes, and you are told what the owner answers. " +
		"Do something else until then, or end your turn."
}

func (s *Service) askForWorkers(ctx context.Context, asking seat, place workerPlace, provider string, wanted nodelink.CrewStart) (askOfWorkers, error) {
	wanted.Computer = place.computer.nodeID
	encoded, err := json.Marshal(wanted)
	if err != nil {
		return askOfWorkers{}, fmt.Errorf("keep the start of a worker: %w", err)
	}
	var made askOfWorkers
	window := s.answerWindow(ctx)
	_, err = s.change(ctx, asking.session.ID, func(ctx context.Context, changed *change) error {
		made = askOfWorkers{}
		allowed, err := changed.queries.ListNodesForAgentWorkers(ctx, asking.project.ID)
		if err != nil {
			return fmt.Errorf("list where workers may start: %w", err)
		}
		if slices.Contains(allowed, place.computer.nodeID) {
			made = askOfWorkers{isAllowed: true}
			return nil
		}
		waiting, err := changed.queries.ListWaitingAgentWorkerStarts(ctx, asking.project.ID)
		if err != nil {
			return fmt.Errorf("list the workers that wait for the owner: %w", err)
		}
		if len(waiting) >= startsWaiting {
			return errManyWaiting
		}
		asks, err := s.lastWorkerAsks(ctx, changed.queries, asking.project.ID)
		if err != nil {
			return err
		}
		approval := asks[place.computer.nodeID]
		made.wasAsked = approval.Status == statusPending && approval.SessionID == asking.session.ID && changed.now.Before(approval.ExpiresAt)
		if !made.wasAsked {
			request, err := s.requestForWorker(asking, place, provider, wanted)
			if err != nil {
				return err
			}
			if approval, err = changed.request(ctx, request, window); err != nil {
				return err
			}
		}
		id, err := uuid.NewV7()
		if err != nil {
			return fmt.Errorf("create an id for the start of a worker: %w", err)
		}
		err = changed.queries.CreateAgentWorkerStart(ctx, store.CreateAgentWorkerStartParams{ID: id, ApprovalID: approval.ID, Provider: provider, Wanted: encoded, CreatedAt: changed.now})
		if err != nil {
			return fmt.Errorf("keep the start of a worker: %w", err)
		}
		return nil
	})
	return made, err
}

func (s *Service) requestForWorker(asking seat, place workerPlace, provider string, wanted nodelink.CrewStart) (store.CreateAgentApprovalParams, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return store.CreateAgentApprovalParams{}, fmt.Errorf("create an id for an agent approval: %w", err)
	}
	asked := askedWorker{
		ProjectID: asking.project.ID, Project: shorten.Line(projectName(asking.project), titleLimit), NodeID: place.computer.nodeID,
		Name: titleFor(wanted.Name, provider, place.computer.folder),
	}
	encoded, err := json.Marshal(asked)
	if err != nil {
		return store.CreateAgentApprovalParams{}, fmt.Errorf("describe a worker to the owner: %w", err)
	}
	return store.CreateAgentApprovalParams{
		ID: id, Tool: workerTitle.String(), Kind: kindPermission, Dangers: []string{}, Worker: encoded,
		Summary: strings.Join([]string{
			"computer: " + shorten.Line(place.computer.name, titleLimit),
			"project: " + asked.Project,
			"counts for: every worker of this project on this computer, until you take it back",
			"agent: " + nameOf(provider),
			"worker: " + asked.Name,
			"task: " + inPlainSight(shorten.To(storable(wanted.Task), taskShown)),
		}, "\n"),
	}, nil
}

func inPlainSight(text string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	for index, line := range lines {
		if strings.ContainsFunc(line, func(letter rune) bool { return !unicode.IsPrint(letter) }) {
			lines[index] = strconv.Quote(line)
		}
	}
	return strings.Join(lines, "\n  ")
}

func (s *Service) waitingStarts(ctx context.Context, projectID uuid.UUID) ([]string, error) {
	waiting, err := s.queries.ListWaitingAgentWorkerStarts(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("list the workers that wait for the owner: %w", err)
	}
	lines := make([]string, 0, len(waiting))
	for _, row := range waiting {
		name, computer, err := s.whoWaits(ctx, row.AgentWorkerStart, row.AgentApproval)
		if err != nil {
			return nil, err
		}
		if row.AgentApproval.Status == statusPending {
			lines = append(lines, name+" waits in the hub until the owner answers whether workers of this project may run on "+computer)
		} else {
			lines = append(lines, name+" is about to start on "+computer)
		}
	}
	return lines, nil
}

func (s *Service) whoWaits(ctx context.Context, start store.AgentWorkerStart, approval store.AgentApproval) (name, computer string, err error) {
	asked, err := workerOf(approval)
	if err != nil {
		return "", "", err
	}
	wanted, err := wantedIn(start)
	if err != nil {
		return "", "", err
	}
	return strconv.Quote(titleFor(wanted.Name, start.Provider, "")), s.computer(ctx, asked.NodeID), nil
}

func wantedIn(start store.AgentWorkerStart) (nodelink.CrewStart, error) {
	var wanted nodelink.CrewStart
	if err := json.Unmarshal(start.Wanted, &wanted); err != nil {
		return nodelink.CrewStart{}, fmt.Errorf("read the start of a worker: %w", err)
	}
	return wanted, nil
}

func (c *change) forgetWorkerAsks(ctx context.Context, reason string) error {
	if err := c.closeWorkerAsks(ctx, reason); err != nil {
		return err
	}
	if err := c.queries.DropAgentWorkerStarts(ctx, store.DropAgentWorkerStartsParams{At: c.now, SessionID: &c.session.ID}); err != nil {
		return fmt.Errorf("drop the workers that wait for the owner: %w", err)
	}
	return nil
}

func (s *Service) dropWaitingStarts(ctx context.Context) error {
	sessionIDs, err := s.queries.ListSessionsWithAgentWorkerAsks(ctx)
	if err != nil {
		return fmt.Errorf("list the agents that ask for workers: %w", err)
	}
	failures := make([]error, 0, len(sessionIDs))
	for _, sessionID := range sessionIDs {
		_, err := s.change(ctx, sessionID, func(ctx context.Context, made *change) error {
			return made.closeWorkerAsks(ctx, "all agents were stopped")
		})
		if err != nil && !errors.Is(err, errUnknownSession) {
			failures = append(failures, err)
		}
	}
	if err := s.queries.DropAgentWorkerStarts(ctx, store.DropAgentWorkerStartsParams{At: s.now()}); err != nil {
		failures = append(failures, fmt.Errorf("drop the workers that wait for the owner: %w", err))
	}
	return errors.Join(failures...)
}
