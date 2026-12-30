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
	"github.com/xicko/tsynapse/server/internal/wording"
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
	mayGoOn := slices.ContainsFunc(batch.Events, wasInterrupted) && n.service.agentsGoOn(ctx)
	maySuggest := slices.ContainsFunc(batch.Events, suggestsMessage) && n.service.agentsSuggest(ctx)
	session, err := n.service.change(ctx, sessionID, func(ctx context.Context, made *change) error {
		made.mayGoOn, made.maySuggest = mayGoOn, maySuggest
		if made.session.NodeID != n.nodeID {
			return errUnknownSession
		}
		if err := n.takeNew(ctx, made, batch.Events); err != nil {
			return err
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

func wasInterrupted(event nodelink.AgentEvent) bool { return event.Interrupted }

func suggestsMessage(event nodelink.AgentEvent) bool { return event.SuggestedMessage != "" }

func (n *nodeHandlers) takeNew(ctx context.Context, made *change, events []nodelink.AgentEvent) error {
	for _, event := range events {
		if event.Number <= made.session.NodeEvent {
			continue
		}
		if event.Number != made.session.NodeEvent+1 {
			return nil
		}
		made.session.NodeEvent = event.Number
		event.Unknown = n.service.stillUnknown(n.nodeID, made.session.Provider, event.Unknown)
		stored := len(made.entries)
		if err := made.take(ctx, event); err != nil {
			return err
		}
		made.keepPlace(event.Number, len(made.entries) > stored)
	}
	return nil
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
	switch {
	case event.Kind == kindState && current:
		return c.takeState(ctx, event)
	case event.Kind == kindState, event.IsTask:
		return nil
	case event.HelperID != "":
		return c.takeFromHelper(ctx, event, current)
	case slices.Contains(eventKinds, event.Kind):
		return c.takeStep(ctx, event, current)
	default:
		return nil
	}
}

func (c *change) takeState(ctx context.Context, event nodelink.AgentEvent) error {
	tool, detail, at := shorten.Line(event.Tool, toolLimit), shorten.Line(event.Detail, detailLimit), c.moment(event.At)
	c.countBackground(event)
	c.takeRoom(event.Room)
	c.takeRunning(event.Running)
	c.takeSuggestion(event.SuggestedMessage)
	c.takeTitle(event.SuggestedTitle)
	c.takeActing(event.Acting, at)
	c.heedChecks(event)
	if err := errors.Join(c.takeTasks(event.Tasks), c.takeLoops(event.Loops), c.settleLoops(event.State)); err != nil {
		return err
	}
	if err := c.takeGoal(event.Goal); err != nil {
		return err
	}
	if told, isKnown := toldSettings(event.Settings); isKnown {
		c.adjustThrough(event.Number, c.meantBy(told))
	}
	if event.State == "" && event.Detail != "" && event.Background == nil {
		c.add(store.CreateAgentEventsParams{Kind: kindState, Body: c.session.State, Tool: tool, Detail: detail, At: at})
	}
	before := len(c.entries)
	if err := c.follow(ctx, event.State, tool, detail); err != nil {
		return err
	}
	c.placeAnswer(event, before)
	c.heedLimit(event)
	if event.Interrupted {
		if err := c.takeInterruption(event.State, at); err != nil {
			return err
		}
	}
	c.heedOverload(event)
	c.holdQueue(event)
	return nil
}

func (c *change) takeInterruption(state string, at time.Time) error {
	switch state {
	case stateFailed:
		c.goOnAfterRestart(at)
	case stateIdle:
		c.outcome, c.paused = outcome{}, true
		return c.stopRounds()
	}
	return nil
}

func (c *change) takeStep(ctx context.Context, event nodelink.AgentEvent, current bool) error {
	entry := store.CreateAgentEventsParams{
		Kind:   event.Kind,
		Body:   shorten.Counted(storable(event.Text), eventTextLimit),
		Tool:   shorten.Line(event.Tool, toolLimit),
		Detail: shorten.Counted(storable(event.Detail), eventToolDetail),
		At:     c.moment(event.At),
	}
	if event.Kind == kindTool && current {
		c.session.LastTool = entry.Tool
	}
	if event.Kind == kindPrompt {
		if err := c.takePrompt(ctx, &entry, event, current); err != nil {
			return err
		}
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
	return c.setLoop(event.SetsLoop)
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

func (c *change) takePrompt(ctx context.Context, entry *store.CreateAgentEventsParams, event nodelink.AgentEvent, current bool) error {
	attachments, err := c.attachedTo(ctx, event)
	if err != nil {
		return err
	}
	c.prompted = c.prompted || current
	sender := c.senderOf(event)
	if messageID, isMessage := messageIDFrom(event); isMessage && current {
		if err := c.noteArrival(ctx, messageID); err != nil {
			return err
		}
		isScheduled, err := c.beginScheduled(ctx, messageID)
		if err != nil {
			return err
		}
		if isScheduled && sender != repairPrompt {
			sender = scheduledPrompt
		}
		begins, err := c.beginRound(messageID)
		if err != nil {
			return err
		}
		if begins {
			sender = automaticPrompt
		}
	}
	text := event.Text
	if isHandOver(event) || isOpinion(event) {
		text = c.session.Prompt
	}
	entry.Body = shorten.Counted(storable(text), promptLimit)
	entry.Detail = shorten.Counted(storable(cmp.Or(sender, event.Detail)), eventToolDetail)
	entry.Attachments = attachments
	if event.Said != nil && len(event.Said.ID) <= tokenLimit {
		entry.Place, entry.Begins = storable(event.Said.ID), event.Said.Begins
	}
	return nil
}

func (c *change) senderOf(event nodelink.AgentEvent) string {
	switch {
	case isOpinion(event):
		return opinionPrompt
	case isHandOver(event):
		return handOverPrompt
	}
	if first := firstSenders[c.session.BegunBy]; first != "" && c.session.LastSequence == 0 {
		return first
	}
	if isAutomatic(event.Text) {
		return automaticPrompt
	}
	return crewSender(event.Text)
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
		rested := c.session.AgentIdle
		if rested {
			if err := c.beginTurn(); err != nil {
				return err
			}
		}
		c.session.AgentIdle = false
		c.session.Unanswered = ""
		c.outcome = outcome{}
		switch {
		case c.session.State == stateWaiting && rested:
			c.record(stateWorking, "", detail)
		case c.session.State != stateWaiting && c.session.State != stateWorking:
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
		if tool == "" && c.hasHaltedGoal() {
			c.outcome = outcome{text: stoppedOutcome, then: wording.Say("before it reached its goal")}
		}
		if c.session.State == stateWaiting {
			c.record(stateIdle, tool, detail)
		} else {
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
		wanted, err := n.service.keepRun(ctx, n.nodeID, report.Instance, sessionID, run)
		if err != nil {
			return nil, err
		}
		if !wanted {
			result.Stop = append(result.Stop, nodelink.AgentRun{SessionID: run.SessionID, Run: run.Run})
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
	n.service.compared.Store(n.nodeID, n.service.now())
	n.service.expectDeliveries()
	poke.Send(n.service.projectsMoved)
	n.service.live.wake(n.nodeID)
	return result, nil
}

func (s *Service) keepRun(ctx context.Context, nodeID, instance string, sessionID uuid.UUID, run nodelink.AgentRun) (bool, error) {
	wanted := false
	_, err := s.change(ctx, sessionID, func(ctx context.Context, made *change) error {
		if made.session.NodeID != nodeID {
			return nil
		}
		if err := made.takeUp(ctx, run.Run); err != nil {
			return err
		}
		wanted = made.session.Run == run.Run && isActive(made.session.State)
		if wanted {
			made.session.NodeInstance = instance
			if made.session.WorktreeDirectory == "" {
				made.worksIn(run.Worktree)
			}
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
		made.loseWithoutChecks()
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
