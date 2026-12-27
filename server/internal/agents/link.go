package agents

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	tokenLimit  = 200
	detailLimit = 1000

	promptLimit     = 400_000
	eventTextLimit  = 65 << 10
	eventToolDetail = 17 << 10
	askingBodyLimit = 128 << 10

	stoppedUnanswered = "stopped, because nobody answered"

	lostReason     = "the agent stopped because tsynapse on its computer restarted"
	lostWithResume = "the agent stopped because tsynapse on its computer restarted, send a message to continue"
)

var eventKinds = []string{kindPrompt, kindMessage, kindTool, "result", kindState, kindError}

type nodeHandlers struct {
	service *Service
	nodeID  string
}

func (n *nodeHandlers) approval(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var asked nodelink.AgentApproval
	if len(body) > askingBodyLimit || json.Unmarshal(body, &asked) != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the approval request is not valid")
	}
	return n.service.await(ctx, n.nodeID, asked)
}

func (n *nodeHandlers) events(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var batch nodelink.AgentEvents
	if err := json.Unmarshal(body, &batch); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the events are not valid")
	}
	sessionID, err := uuid.Parse(batch.SessionID)
	if err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the session id is not valid")
	}
	isInterrupted := slices.ContainsFunc(batch.Events, func(event nodelink.AgentEvent) bool { return event.Interrupted })
	mayGoOn := isInterrupted && n.service.agentsGoOn(ctx)
	maySuggest := slices.ContainsFunc(batch.Events, func(event nodelink.AgentEvent) bool { return event.SuggestedMessage != "" }) && n.service.agentsSuggest(ctx)
	session, err := n.service.change(ctx, sessionID, func(ctx context.Context, made *change) error {
		made.mayGoOn, made.maySuggest = mayGoOn, maySuggest
		if made.session.NodeID != n.nodeID {
			return errUnknownSession
		}
		for _, event := range batch.Events {
			if event.Number <= made.session.NodeEvent {
				continue
			}
			if event.Number != made.session.NodeEvent+1 {
				break
			}
			made.session.NodeEvent = event.Number
			event.Unknown = n.service.stillUnknown(n.nodeID, made.session.Provider, event.Unknown)
			stored := len(made.entries)
			if err := made.take(ctx, event); err != nil {
				return err
			}
			made.keepPlace(event.Number, len(made.entries) > stored)
		}
		return n.service.finishQuietly(ctx, made)
	})
	if errors.Is(err, errUnknownSession) {
		return nil, nodelink.Errorf(nodelink.CodeNotFound, "the session does not exist")
	}
	if err != nil {
		return nil, fmt.Errorf("store the events of session %s: %w", sessionID, err)
	}
	if session.State == stateIdle {
		n.service.expectDeliveries()
	}
	return nodelink.AgentReceipt{LastEvent: session.NodeEvent}, nil
}

func (c *change) take(ctx context.Context, event nodelink.AgentEvent) error {
	current := event.Run == c.session.Run && isActive(c.session.State)
	if current && event.ResumeToken != "" && len(event.ResumeToken) <= tokenLimit {
		c.session.ResumeToken = storable(event.ResumeToken)
	}
	if approvalID, err := uuid.Parse(event.ApprovalID); err == nil {
		if err := c.withdraw(ctx, approvalID); err != nil {
			return err
		}
	}
	if err := c.countUnknown(ctx, event.Unknown); err != nil {
		return err
	}
	if event.Kind == kindState {
		if !current {
			return nil
		}
		c.countBackground(event)
		c.takeRoom(event.Room)
		c.takeRunning(event.Running)
		c.takeSuggestion(event.SuggestedMessage)
		c.takeActing(event.Acting, c.moment(event.At))
		if err := c.takeTasks(event.Tasks); err != nil {
			return err
		}
		if told, isKnown := toldSettings(event.Settings); isKnown {
			c.adjustThrough(event.Number, c.meantBy(told))
		}
		if event.State == "" && event.Detail != "" && event.Background == nil {
			c.add(store.CreateAgentEventsParams{
				Kind: kindState, Body: c.session.State, Tool: shorten.Line(event.Tool, toolLimit), Detail: shorten.Line(event.Detail, detailLimit), At: c.moment(event.At),
			})
		}
		before := len(c.entries)
		if err := c.follow(ctx, event.State, shorten.Line(event.Tool, toolLimit), shorten.Line(event.Detail, detailLimit)); err != nil {
			return err
		}
		c.placeAnswer(event, before)
		c.heedLimit(event)
		if event.Interrupted && event.State == stateFailed {
			c.goOnAfterRestart(c.moment(event.At))
		}
		if event.Interrupted && event.State == stateIdle {
			c.outcome, c.paused = outcome{}, true
		}
		c.holdQueue(event)
		return nil
	}
	if event.HelperID != "" && !event.IsTask {
		return c.takeFromHelper(ctx, event, current)
	}
	if !slices.Contains(eventKinds, event.Kind) || event.IsTask {
		return nil
	}
	if event.Kind == kindTool && current {
		c.session.LastTool = shorten.Line(event.Tool, toolLimit)
	}
	limit, text, detail := eventTextLimit, event.Text, event.Detail
	var attachments []uuid.UUID
	if event.Kind == kindPrompt {
		limit = promptLimit
		sender, attached, err := c.takePrompt(ctx, event, current)
		if err != nil {
			return err
		}
		detail, attachments = cmp.Or(sender, detail), attached
		if isHandOver(event) || isOpinion(event) {
			text = c.session.Prompt
		}
	}
	entry := store.CreateAgentEventsParams{
		Kind:   event.Kind,
		Body:   shorten.Counted(storable(text), limit),
		Tool:   shorten.Line(event.Tool, toolLimit),
		Detail: shorten.Counted(storable(detail), eventToolDetail),
		At:     c.moment(event.At),

		Attachments: attachments,
	}
	holdsEdit, err := describeStep(&entry, event, agentDiffs)
	if err != nil {
		return err
	}
	if holdsEdit {
		if err := c.keepEditOnce(ctx, entry.Call); err != nil {
			return err
		}
	}
	if err := c.tieToHelper(ctx, &entry, event, current); err != nil {
		return err
	}
	c.add(entry)
	if event.Kind == kindMessage {
		return c.leaveNamed(ctx, event.Names)
	}
	return nil
}

func (c *change) tieToHelper(ctx context.Context, entry *store.CreateAgentEventsParams, event nodelink.AgentEvent, current bool) (err error) {
	switch {
	case event.Helper == nil:
		return nil
	case event.Kind == kindTool:
		entry.Starts, err = c.beginHelper(ctx, nil, *event.Helper, entry.At, current)
	case event.Kind == "result":
		entry.Starts, err = c.startedBy(ctx, event.Helper)
	}
	if entry.Starts != nil {
		entry.Body, entry.Detail = shorten.Counted(entry.Body, helperOutputLimit), shorten.Counted(entry.Detail, helperOutputLimit)
	}
	return err
}

func (c *change) takePrompt(ctx context.Context, event nodelink.AgentEvent, current bool) (sender string, attachments []uuid.UUID, err error) {
	if isAutomatic(event.Text) {
		sender = automaticPrompt
	}
	if c.session.LastSequence == 0 {
		sender = cmp.Or(firstSenders[c.session.BegunBy], sender)
	}
	if isHandOver(event) {
		sender = handOverPrompt
	}
	if isOpinion(event) {
		sender = opinionPrompt
	}
	sender = cmp.Or(sender, crewSender(event.Text))
	if attachments, err = c.attachedTo(ctx, event); err != nil {
		return "", nil, err
	}
	c.prompted = c.prompted || current
	messageID, isMessage := messageIDFrom(event)
	if !isMessage || !current {
		return sender, attachments, nil
	}
	if err := c.noteArrival(ctx, messageID); err != nil {
		return "", nil, err
	}
	isScheduled, err := c.beginScheduled(ctx, messageID)
	if isScheduled && sender != repairPrompt {
		sender = scheduledPrompt
	}
	return sender, attachments, err
}

func messageIDFrom(event nodelink.AgentEvent) (uuid.UUID, bool) {
	id, err := uuid.Parse(event.MessageID)
	return id, err == nil
}

func (c *change) moment(at time.Time) time.Time {
	if at.IsZero() || at.After(c.now) {
		return c.now
	}
	return at
}

func (c *change) follow(ctx context.Context, state, tool, detail string) error {
	switch state {
	case stateWorking:
		if c.session.AgentIdle {
			c.beginTurn()
		}
		c.session.AgentIdle = false
		c.session.Unanswered = ""
		c.outcome = outcome{}
		if c.session.State != stateWaiting && c.session.State != stateWorking {
			c.note(stateWorking, "", detail)
		}
	case stateIdle:
		if c.session.AgentIdle {
			return nil
		}
		c.session.AgentIdle = true
		c.session.Unanswered = tool
		c.outcome = outcome{text: finishedOutcome}
		if tool != "" {
			c.outcome, detail = outcome{text: stoppedOutcome, unanswered: tool}, stoppedUnanswered
		}
		if c.session.State != stateWaiting {
			c.note(stateIdle, tool, detail)
		}
	case stateStopped, stateFailed:
		return c.end(ctx, state, detail)
	}
	return nil
}

func (c *change) withdraw(ctx context.Context, approvalID uuid.UUID) error {
	approval, err := c.queries.GetAgentApproval(ctx, approvalID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read an agent approval: %w", err)
	}
	if approval.SessionID != c.session.ID || approval.Status != statusPending {
		return nil
	}
	settled, err := c.settle(ctx, approval.ID, answer{reason: "the agent no longer waits for this answer"})
	if err != nil {
		return err
	}
	return c.proceed(ctx, settled, "the agent no longer waits for this answer")
}

func (n *nodeHandlers) sync(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var report nodelink.AgentSync
	if err := json.Unmarshal(body, &report); err != nil || report.Instance == "" {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the report is not valid")
	}
	result := nodelink.AgentSyncResult{Stop: []nodelink.AgentRun{}}
	running := map[uuid.UUID]int64{}
	for _, run := range report.Running {
		sessionID, err := uuid.Parse(run.SessionID)
		if err != nil {
			return nil, nodelink.Errorf(nodelink.CodeInvalid, "the session id is not valid")
		}
		wanted, err := n.service.keepRun(ctx, n.nodeID, report.Instance, sessionID, run.Run)
		if err != nil {
			return nil, err
		}
		if !wanted {
			result.Stop = append(result.Stop, run)
			continue
		}
		running[sessionID] = run.Run
	}
	if err := n.service.failLost(ctx, n.nodeID, report.Instance, running); err != nil {
		return nil, err
	}
	forget, err := n.service.unwantedFolders(ctx, n.nodeID, report.Kept)
	if err != nil {
		return nil, err
	}
	gone, err := n.service.goneSessions(ctx, n.nodeID, report.Tracked)
	if err != nil {
		return nil, err
	}
	if err := n.service.learnKnown(ctx, n.nodeID, report.Known); err != nil {
		return nil, err
	}
	result.Forget, result.Gone = forget, gone
	n.service.careful.Store(n.nodeID, report.KnowsMessages)
	n.service.queues.Store(n.nodeID, report.KnowsQueue)
	n.service.compared.Store(n.nodeID, true)
	n.service.expectDeliveries()
	poke.Send(n.service.projectsMoved)
	n.service.live.wake(n.nodeID)
	return result, nil
}

func (s *Service) keepRun(ctx context.Context, nodeID, instance string, sessionID uuid.UUID, run int64) (bool, error) {
	wanted := false
	_, err := s.change(ctx, sessionID, func(ctx context.Context, made *change) error {
		if made.session.NodeID != nodeID {
			return nil
		}
		if err := made.takeUp(ctx, run); err != nil {
			return err
		}
		wanted = made.session.Run == run && isActive(made.session.State)
		if wanted {
			made.session.NodeInstance = instance
		}
		return nil
	})
	if err != nil && !errors.Is(err, errUnknownSession) {
		return false, fmt.Errorf("compare a running session: %w", err)
	}
	return wanted, nil
}

func (s *Service) failLost(ctx context.Context, nodeID, instance string, running map[uuid.UUID]int64) error {
	candidates, err := s.queries.ListRunningAgentSessions(ctx, store.ListRunningAgentSessionsParams{NodeID: nodeID, NodeInstance: instance})
	if err != nil {
		return fmt.Errorf("list running agent sessions: %w", err)
	}
	if len(candidates) == 0 {
		return nil
	}
	mayGoOn := s.agentsGoOn(ctx)
	for _, sessionID := range candidates {
		if err := s.failLostSession(ctx, instance, sessionID, running[sessionID], mayGoOn); err != nil {
			return fmt.Errorf("end a lost agent session: %w", err)
		}
	}
	return nil
}

func (s *Service) failLostSession(ctx context.Context, instance string, sessionID uuid.UUID, run int64, mayGoOn bool) error {
	release, err := s.locks.acquire(ctx, sessionID)
	if err != nil {
		return err
	}
	defer release()
	_, err = s.change(ctx, sessionID, func(ctx context.Context, made *change) error {
		session := &made.session
		if !isActive(session.State) || session.NodeInstance == instance || session.Run == run || isUnlaunched(*session) {
			return nil
		}
		if session.State == stateIdle && session.ResumeToken != "" {
			made.loseBackground(lostBackground, made.now)
			return made.loseHelpers(ctx, lostHelpers)
		}
		isUnheard, err := made.isUnheard(ctx)
		if err != nil {
			return err
		}
		if isUnheard {
			made.rest()
			return nil
		}
		reason := lostReason
		if session.ResumeToken != "" {
			reason = lostWithResume
		}
		lastSeen := s.presences.lastSeen(session.NodeID)
		if session.UpdatedAt.After(lastSeen) {
			lastSeen = session.UpdatedAt
		}
		if err := made.end(ctx, stateFailed, reason); err != nil {
			return err
		}
		made.mayGoOn = mayGoOn
		made.goOnAfterRestart(lastSeen)
		return nil
	})
	return err
}
