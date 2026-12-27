package terminal

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	keptLimit    = 256
	syncTimeout  = 30 * time.Second
	firstRetry   = time.Second
	longestRetry = 30 * time.Second
)

var (
	errClosed    = gone("it was closed")
	errLeftAlone = gone("nobody looked at it for too long")
	errOlderHub  = gone("this hub is older and cannot take it up again")
	errShutDown  = gone("the node on this computer was shut down")
	errAnother   = gone("this computer belongs to another hub now")

	errGoesOn = nodelink.Errorf(nodelink.CodeUnavailable, "the node on this computer stops, and the terminal goes on")
)

func (k kind) errNotTrusted() error {
	return gone(fmt.Sprintf("the hub does not use %s on this computer", k.feature))
}

func (k kind) errTurnedOff() error {
	return gone(fmt.Sprintf("this computer no longer offers %s", k.feature))
}

func gone(reason string) error {
	return nodelink.Errorf(nodelink.CodeNotFound, "the terminal ended, because %s", reason)
}

func (e *Executor) keep(ctx context.Context, opened *session) error {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	switch {
	case e.closed:
		return nodelink.Errorf(nodelink.CodeUnavailable, "this computer stops offering %s", e.kind.feature)
	case ctx.Err() != nil:
		return context.Cause(ctx)
	case e.kept[opened.id] != nil:
		return nodelink.Errorf(nodelink.CodeInvalid, "a terminal with this id is already open")
	case len(e.kept) >= keptLimit:
		return nodelink.Errorf(nodelink.CodeUnavailable, "%d terminals are open on this computer, close one first", keptLimit)
	}
	e.kept[opened.id] = opened
	go e.mind(opened)
	return nil
}

func (e *Executor) mind(kept *session) {
	ticker := time.NewTicker(e.limits.look)
	defer ticker.Stop()
	for {
		select {
		case <-kept.forgotten:
			return
		case <-ticker.C:
			e.followTmux(kept)
			if kept.look(clock.Now(), e.limits) {
				e.logger.Info("a terminal ends, because nobody looked at it for too long", "terminal", kept.id)
				e.end(errLeftAlone, kept)
				return
			}
		}
	}
}

func (e *Executor) find(hub node.Caller, id string) *session {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	found := e.kept[id]
	if found == nil || found.hub != node.HubOf(hub) {
		return nil
	}
	return found
}

func (e *Executor) of(hub node.Caller) []*session {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	var own []*session
	for _, kept := range e.kept {
		if kept.hub == node.HubOf(hub) {
			own = append(own, kept)
		}
	}
	return own
}

func (e *Executor) ofAnotherHubBefore(hub node.Caller) []*session {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	var foreign []*session
	for _, kept := range e.kept {
		if kept.isTakenUp && kept.hub != node.HubOf(hub) {
			foreign = append(foreign, kept)
		}
	}
	return foreign
}

func (e *Executor) end(reason error, ending ...*session) {
	for _, kept := range ending {
		kept.end(reason)
	}
	for _, kept := range ending {
		<-kept.over
		e.forget(kept)
	}
}

func (e *Executor) forget(ended *session) {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	if e.kept[ended.id] == ended {
		delete(e.kept, ended.id)
		close(ended.forgotten)
	}
}

func (e *Executor) stopKeeping() []*session {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	e.closed = true
	return slices.Collect(maps.Values(e.kept))
}

func (e *Executor) TurnOff() {
	e.stopSending()
	e.end(e.kind.errTurnedOff(), e.stopKeeping()...)
	e.endLeftBehind(context.Background())
}

func (e *Executor) Close() {
	e.stopSending()
	all := e.stopKeeping()
	for _, kept := range all {
		if kept.goesOn() {
			kept.end(errGoesOn)
		}
	}
	e.end(errShutDown, all...)
}

func (e *Executor) Run(ctx context.Context, hub node.Caller) error {
	unwanted, err := e.compare(ctx, hub)
	switch {
	case nodelink.HasCode(err, nodelink.CodeForbidden):
		e.endUnwanted(e.kind.errNotTrusted(), e.of(hub))
		e.stopSending()
	case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
		e.endUnwanted(errOlderHub, e.of(hub))
	case err == nil:
		e.endUnwanted(errAnother, e.ofAnotherHubBefore(hub))
		e.endUnwanted(errClosed, slices.DeleteFunc(e.of(hub), func(kept *session) bool {
			return !slices.Contains(unwanted, kept.id)
		}))
	}
	if e.requests != nil {
		e.requests.TellFailures(ctx, hub)
	}
	if e.pictures != nil {
		e.sweepPictures(ctx)
	}
	e.repairWatching(ctx)
	<-ctx.Done()
	return ctx.Err()
}

func (e *Executor) stopSending() {
	if e.requests != nil {
		e.requests.StopAll()
	}
}

func (e *Executor) endUnwanted(reason error, unwanted []*session) {
	if len(unwanted) > 0 {
		e.logger.Info("terminals end", "count", len(unwanted), "reason", reason)
		go e.end(reason, unwanted...)
	}
}

func (e *Executor) compare(ctx context.Context, hub node.Caller) (unwanted []string, err error) {
	report := nodelink.TerminalSync{Terminals: []string{}}
	for _, kept := range e.of(hub) {
		report.Terminals = append(report.Terminals, kept.id)
	}
	for delay := firstRetry; ; delay = min(delay*2, longestRetry) {
		result, err := e.ask(ctx, hub, report)
		if err == nil || nodelink.HasCode(err, nodelink.CodeForbidden) || nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
			return result.Close, err
		}
		e.logger.Debug("compare the open terminals with the hub", "error", err)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(delay):
		}
	}
}

func (e *Executor) ask(ctx context.Context, hub node.Caller, report nodelink.TerminalSync) (nodelink.TerminalSyncResult, error) {
	ctx, cancel := context.WithTimeout(ctx, syncTimeout)
	defer cancel()
	var result nodelink.TerminalSyncResult
	if err := hub.Call(ctx, e.kind.sync, report, &result); err != nil {
		return result, fmt.Errorf("compare the open terminals: %w", err)
	}
	return result, nil
}
