package agent

import (
	"context"
	"errors"
	"fmt"
	"time"

	"tailscale.com/tstime"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	deliverTimeout = 30 * time.Second
	firstRetry     = time.Second
	longestRetry   = 30 * time.Second
)

var errNotTrusted = errors.New("the hub does not use agents on this computer")

func (e *Executor) Run(ctx context.Context, hub node.Caller) error {
	e.hub.set(hub)
	defer e.hub.clear(hub)
	telling, stopTelling := context.WithCancel(ctx)
	defer stopTelling()
	go e.tellAccounts(telling, hub)
	go e.keepMeasuring(telling)
	go e.followLimit(telling, hub)
	go e.tellSimulates(telling, hub)
	go e.requests.TellFailures(telling, hub)
	err := e.exchange(ctx, hub)
	if !errors.Is(err, errNotTrusted) {
		return err
	}
	stopTelling()
	e.logger.Warn("running agents are stopped and their events are kept", "reason", err)
	e.requests.StopAll()
	e.shutDown(e.running(), untrustedReason)
	<-ctx.Done()
	return ctx.Err()
}

func (e *Executor) exchange(ctx context.Context, hub node.Caller) error {
	for _, box := range e.leftBoxes() {
		for !box.isEmpty() {
			if err := e.deliver(ctx, hub, box); err != nil {
				return err
			}
		}
	}
	if err := e.sync(ctx, hub); err != nil {
		return err
	}
	for {
		sent, err := e.deliverAll(ctx, hub)
		if err != nil {
			return err
		}
		if sent {
			continue
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-e.news:
		}
	}
}

func (e *Executor) leftBoxes() []*outbox {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	var left []*outbox
	for sessionID, box := range e.boxes {
		if e.sessions[sessionID] == nil {
			left = append(left, box)
		}
	}
	return left
}

func (e *Executor) allBoxes() []*outbox {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	all := make([]*outbox, 0, len(e.boxes))
	for _, box := range e.boxes {
		all = append(all, box)
	}
	return all
}

func (e *Executor) deliverAll(ctx context.Context, hub node.Caller) (bool, error) {
	sent := false
	for _, box := range e.allBoxes() {
		if box.isEmpty() {
			continue
		}
		sent = true
		if err := e.deliver(ctx, hub, box); err != nil {
			return false, err
		}
	}
	return sent, nil
}

func (e *Executor) deliver(ctx context.Context, hub node.Caller, box *outbox) error {
	delay := firstRetry
	for {
		receipt, err := handOver(ctx, hub, nodelink.AgentEvents{SessionID: box.sessionID, Events: box.batch()})
		if err == nil {
			if err := box.confirm(receipt.LastEvent); err != nil {
				e.logger.Warn("tidy the events of a session", "session", box.sessionID, "error", err)
			}
			e.finish(box)
			return nil
		}
		var refused *nodelink.Error
		if !errors.As(err, &refused) {
			return fmt.Errorf("deliver agent events: %w", err)
		}
		if refused.Code == nodelink.CodeForbidden {
			return errNotTrusted
		}
		if isRefusal(err) {
			e.logger.Warn("the hub does not take the events of a session", "session", box.sessionID, "error", err)
			e.abandon(box)
			return nil
		}
		if !tstime.Sleep(ctx, delay) {
			return ctx.Err()
		}
		delay = min(delay*2, longestRetry)
	}
}

func handOver(ctx context.Context, hub node.Caller, events nodelink.AgentEvents) (nodelink.AgentReceipt, error) {
	ctx, cancel := within(ctx, deliverTimeout)
	defer cancel()
	var receipt nodelink.AgentReceipt
	err := hub.Call(ctx, nodelink.MethodAgentEvents, events, &receipt)
	return receipt, err
}

func (e *Executor) finish(box *outbox) {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	e.discard(box.sessionID)
}

func (e *Executor) abandon(box *outbox) {
	box.forget()
	running := e.find(box.sessionID)
	if running == nil {
		e.finish(box)
		return
	}
	go running.end(stateStopped, "")
}

func (e *Executor) sync(ctx context.Context, hub node.Caller) error {
	isNewRelease := e.isNewRelease()
	report := nodelink.AgentSync{Instance: e.instance, Running: []nodelink.AgentRun{}, KnowsMessages: true, KnowsQueue: true, Kept: e.attachments.kept(), Tracked: e.followed(), Known: knownKinds(isNewRelease)}
	compared := time.Now()
	e.mutex.Lock()
	for _, session := range e.sessions {
		report.Running = append(report.Running, nodelink.AgentRun{SessionID: session.id, Run: session.run})
	}
	e.mutex.Unlock()
	for index, run := range report.Running {
		report.Running[index].Worktree = e.worktreeAtWork(run.SessionID)
	}
	result, err := e.compare(ctx, hub, report)
	if err != nil {
		return err
	}
	for _, unwanted := range result.Stop {
		if running := e.find(unwanted.SessionID); running != nil && running.run <= unwanted.Run {
			e.logger.Info("the hub no longer wants an agent", "session", running.id, "run", running.run)
			go running.end(stateStopped, "")
		}
	}
	e.forgetFolders(result.Forget, compared)
	e.forgetGone(ctx, result.Gone)
	if isNewRelease {
		e.rememberRelease()
	}
	return nil
}

func (e *Executor) forgetFolders(sessions []string, compared time.Time) {
	for _, sessionID := range sessions {
		if e.isAtWork(sessionID) {
			continue
		}
		if err := e.attachments.forget(sessionID, compared); err != nil {
			e.logger.Warn("attachments that the hub no longer has stay on this computer", "session", sessionID, "error", err)
		}
	}
}

func (e *Executor) compare(ctx context.Context, hub node.Caller, report nodelink.AgentSync) (nodelink.AgentSyncResult, error) {
	delay := firstRetry
	for {
		var result nodelink.AgentSyncResult
		err := hub.Call(ctx, nodelink.MethodAgentSync, report, &result)
		var refused *nodelink.Error
		switch {
		case err == nil:
			return result, nil
		case !errors.As(err, &refused):
			return result, fmt.Errorf("compare the running agents with the hub: %w", err)
		case refused.Code == nodelink.CodeForbidden:
			return result, errNotTrusted
		case isRefusal(err):
			e.logger.Warn("the hub does not compare running agents", "error", err)
			return result, nil
		}
		if !tstime.Sleep(ctx, delay) {
			return result, ctx.Err()
		}
		delay = min(delay*2, longestRetry)
	}
}
