package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/idle"
	"github.com/xicko/tsynapse/server/internal/node/repositories"
	"github.com/xicko/tsynapse/server/internal/node/throttle"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	limitName       = "limit.json"
	besideTheOwner  = 70
	ownerLeavesFor  = 5 * time.Minute
	ownerLook       = 30 * time.Second
	limitAskPatient = 20 * time.Second
	limitAskAgain   = time.Minute
)

type limitKeeper struct {
	isOn     bool
	throttle *throttle.Throttle
	idleTime func(ctx context.Context) (time.Duration, error)
	logger   *slog.Logger
	pause    func(paused bool)
	working  context.Context
	stop     context.CancelFunc
	askAgain time.Duration

	learning sync.Mutex

	mutex    sync.Mutex
	folder   *os.Root
	chosen   *int
	percent  int
	inUse    bool
	lookedAt time.Time
}

func newLimitKeeper(isOn bool, logger *slog.Logger) *limitKeeper {
	working, stop := context.WithCancel(context.Background())
	return &limitKeeper{
		isOn:     isOn,
		throttle: throttle.New(throttle.Agents, logger),
		idleTime: idle.Time,
		logger:   logger,
		pause:    func(bool) {},
		working:  working,
		stop:     stop,
		askAgain: limitAskAgain,
		percent:  throttle.Unlimited,
	}
}

func (k *limitKeeper) open(folder *os.Root) {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	k.folder = folder
	var kept nodelink.AgentLimitChoice
	content, err := folder.ReadFile(limitName)
	if err == nil {
		err = json.Unmarshal(content, &kept)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		k.logger.Warn("the limit of the agents is not known until the hub tells it", "error", withoutPath(err))
	}
	k.chosen = bounded(kept.Percent)
	k.apply(k.working)
}

func (k *limitKeeper) choose(ctx context.Context, percent *int) {
	ctx = context.WithoutCancel(ctx)
	wanted := bounded(percent)
	k.mutex.Lock()
	defer k.mutex.Unlock()
	if isSamePercent(k.chosen, wanted) {
		return
	}
	k.chosen = wanted
	if err := k.save(); err != nil {
		k.logger.Warn("the limit of the agents is forgotten at the next start", "error", withoutPath(err))
	}
	k.look(ctx)
	k.apply(ctx)
}

func bounded(percent *int) *int {
	if percent == nil {
		return nil
	}
	inside := max(throttle.Paused, min(throttle.Unlimited, *percent))
	return &inside
}

func isSamePercent(one, other *int) bool {
	if one == nil || other == nil {
		return one == other
	}
	return *one == *other
}

func (k *limitKeeper) save() error {
	if k.folder == nil {
		return nil
	}
	content, err := json.Marshal(nodelink.AgentLimitChoice{Percent: k.chosen})
	if err != nil {
		return fmt.Errorf("write the limit of the agents: %w", err)
	}
	if err := k.folder.WriteFile(limitName+".new", content, 0o600); err != nil {
		return err
	}
	return k.folder.Rename(limitName+".new", limitName)
}

func (k *limitKeeper) apply(ctx context.Context) {
	wanted := throttle.Unlimited
	switch {
	case k.chosen != nil:
		wanted = *k.chosen
	case k.inUse:
		wanted = besideTheOwner
	}
	if !k.isOn || wanted == k.percent {
		return
	}
	k.percent = wanted
	k.logger.Info("agents have a limit", "percent", wanted, "automatic", k.chosen == nil)
	if wanted == throttle.Paused {
		k.pause(true)
	}
	k.throttle.Set(ctx, wanted)
	if wanted != throttle.Paused {
		k.pause(false)
	}
}

func (k *limitKeeper) look(ctx context.Context) {
	if !k.isOn || k.chosen != nil || clock.Since(k.lookedAt) < ownerLook/2 {
		return
	}
	unused, err := k.idleTime(ctx)
	k.inUse, k.lookedAt = err == nil && unused < ownerLeavesFor, time.Now()
}

func (k *limitKeeper) follow(ctx context.Context) {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	k.look(ctx)
	k.apply(ctx)
}

func (k *limitKeeper) keep(hasAgents func() bool) {
	for {
		select {
		case <-k.working.Done():
			return
		case <-time.After(ownerLook):
		}
		if hasAgents() {
			k.follow(k.working)
			k.throttle.TryAgain(k.working)
		}
	}
}

func (k *limitKeeper) state(ctx context.Context) *nodelink.AgentLimitState {
	if !k.isOn {
		return nil
	}
	k.follow(ctx)
	k.mutex.Lock()
	defer k.mutex.Unlock()
	told := &nodelink.AgentLimitState{
		Percent: k.percent, Automatic: k.chosen == nil, InUse: k.chosen == nil && k.inUse, Approximate: k.throttle.IsApproximate(ctx),
	}
	if err := k.throttle.Problem(); err != nil {
		told.Problem = "the system of this computer refused the limit"
	}
	return told
}

func (k *limitKeeper) isPaused() bool {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	return k.percent == throttle.Paused
}

func (k *limitKeeper) tell(opened *session) {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	opened.setPaused(k.percent == throttle.Paused)
}

func (k *limitKeeper) enter(ctx context.Context, directory, sessionID string, process int) *throttle.Place {
	if k == nil || !k.isOn {
		return nil
	}
	return k.throttle.Enter(ctx, repositories.Around(directory), sessionID, process)
}

func (e *Executor) setLimit(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var wanted nodelink.AgentLimitChoice
	if err := json.Unmarshal(body, &wanted); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the limit is not valid")
	}
	e.limit.learning.Lock()
	defer e.limit.learning.Unlock()
	e.limit.choose(ctx, wanted.Percent)
	return e.limit.state(ctx), nil
}

func (e *Executor) followLimit(ctx context.Context, hub node.Caller) {
	delay := firstRetry
	for {
		wait, err := e.limit.askAgain, e.learnLimit(ctx, hub)
		switch {
		case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
			return
		case err == nil:
			delay = firstRetry
		case ctx.Err() == nil:
			e.logger.Warn("the hub does not tell the limit of the agents, the last one stays for now", "error", err)
			wait, delay = delay, min(delay*2, longestRetry)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

func (e *Executor) learnLimit(ctx context.Context, hub node.Caller) error {
	e.limit.learning.Lock()
	defer e.limit.learning.Unlock()
	ctx, cancel := context.WithTimeout(ctx, limitAskPatient)
	defer cancel()
	var wanted nodelink.AgentLimitChoice
	if err := hub.Call(ctx, nodelink.MethodAgentLimitWanted, struct{}{}, &wanted); err != nil {
		return err
	}
	e.limit.choose(ctx, wanted.Percent)
	return nil
}

func (e *Executor) pauseSessions(paused bool) {
	for _, running := range e.running() {
		running.setPaused(paused)
	}
}
