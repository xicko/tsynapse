package power

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	leadTime    = time.Second
	startLimit  = 30 * time.Second
	callTimeout = 10 * time.Second
)

type computer interface {
	Look(ctx context.Context) nodelink.PowerOffer
	Start(ctx context.Context, change nodelink.PowerChange) error
}

type blockedError struct {
	reason string
}

func (b blockedError) Error() string {
	return b.reason
}

type Executor struct {
	computer computer
	logger   *slog.Logger
	lead     time.Duration

	mutex   sync.Mutex
	pending *nodelink.PowerChange
	closed  chan struct{}
	close   func()
	group   sync.WaitGroup
}

func New(logger *slog.Logger) *Executor {
	return newExecutor(thisComputer(), logger)
}

func newExecutor(computer computer, logger *slog.Logger) *Executor {
	closed := make(chan struct{})
	return &Executor{
		computer: computer,
		logger:   logger,
		lead:     leadTime,
		closed:   closed,
		close:    sync.OnceFunc(func() { close(closed) }),
	}
}

func (e *Executor) Capability() nodelink.Capability {
	return nodelink.CapabilityPower
}

func (e *Executor) Available(context.Context) error {
	return nil
}

func (e *Executor) Close() {
	e.close()
}

func (e *Executor) Handlers(hub node.Caller) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{
		nodelink.MethodPowerChange: func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			return struct{}{}, e.change(ctx, hub, body)
		},
	}
}

func (e *Executor) change(ctx context.Context, hub node.Caller, body json.RawMessage) error {
	var asked nodelink.PowerChange
	if json.Unmarshal(body, &asked) != nil || !slices.Contains(nodelink.PowerActions, asked.Action) || asked.Force && !asked.Action.EndsPrograms() {
		return nodelink.Errorf(nodelink.CodeInvalid, "the change of the power is not valid")
	}
	if reason := e.obstacle(ctx, asked); reason != "" {
		return nodelink.Errorf(nodelink.CodeUnavailable, "%s", reason)
	}
	if asked.Action == nodelink.PowerLock {
		return e.lock(ctx, asked)
	}
	repeated, err := e.claim(asked)
	if err != nil || repeated {
		return err
	}
	e.logger.Info("the hub changes the power of this computer", "action", asked.Action, "forced", asked.Force)
	e.group.Go(func() { e.carryOut(context.WithoutCancel(ctx), hub, asked) })
	return nil
}

func (e *Executor) obstacle(ctx context.Context, asked nodelink.PowerChange) string {
	offer := e.computer.Look(ctx)
	if asked.Force && !offer.Forces {
		return "this computer cannot close programs that refuse to end"
	}
	if slices.Contains(offer.Actions, asked.Action) {
		return ""
	}
	for _, missing := range offer.Missing {
		if missing.Action == asked.Action {
			return missing.Reason
		}
	}
	return "this computer cannot do that"
}

func (e *Executor) lock(ctx context.Context, asked nodelink.PowerChange) error {
	if err := e.computer.Start(ctx, asked); err != nil {
		return nodelink.Errorf(nodelink.CodeUnavailable, "%s", err)
	}
	e.logger.Info("the hub locked this computer")
	return nil
}

func (e *Executor) claim(asked nodelink.PowerChange) (repeated bool, err error) {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	switch {
	case e.pending == nil:
		e.pending = &asked
		return false, nil
	case *e.pending == asked:
		return true, nil
	default:
		return false, nodelink.Errorf(nodelink.CodeUnavailable, "this computer already began another change of its power")
	}
}

func (e *Executor) release() {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	e.pending = nil
}

func (e *Executor) carryOut(ctx context.Context, hub node.Caller, asked nodelink.PowerChange) {
	defer e.release()
	select {
	case <-e.closed:
		return
	case <-time.After(e.lead):
	}
	err := e.computer.Start(ctx, asked)
	if err == nil {
		return
	}
	e.logger.Warn("the power of this computer was not changed", "action", asked.Action, "error", err)
	failed := nodelink.PowerFailed{Action: asked.Action, Reason: err.Error(), Blocked: errors.As(err, &blockedError{})}
	calling, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	if err := hub.Call(calling, nodelink.MethodPowerFailed, failed, nil); err != nil {
		e.logger.Warn("tell the hub that the power was not changed", "error", err)
	}
}

func offerOf(forces bool, obstacles map[nodelink.PowerAction]error) nodelink.PowerOffer {
	offer := nodelink.PowerOffer{Actions: []nodelink.PowerAction{}, Forces: forces}
	for _, action := range nodelink.PowerActions {
		if obstacle := obstacles[action]; obstacle != nil {
			offer.Missing = append(offer.Missing, nodelink.MissingPower{Action: action, Reason: obstacle.Error()})
			continue
		}
		offer.Actions = append(offer.Actions, action)
	}
	return offer
}

func within(ctx context.Context, limit time.Duration, work func(ctx context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	if err := work(ctx); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("the system did not answer within %s", limit)
		}
		return err
	}
	return nil
}
