package agents

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"sync"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
)

const (
	stopAllAction = "agent.stop_all"
	stopAllLooks  = 3
)

type StoppedAgents struct {
	Stopped     int      `json:"stopped" doc:"How many agents were stopped"`
	Unconfirmed []string `json:"unconfirmed" nullable:"false" doc:"The nodes that did not confirm it. An agent there may still run until its node connects again"`
}

func (s *Service) registerStopAll(api huma.API) {
	huma.Register(api, core.Operation("stop-all-agents", http.MethodPost, "/agents/stop", tag, "Stop every agent that works, waits or would go on by itself, on every node", http.StatusOK), s.stopAll)
}

func (s *Service) stopAll(ctx context.Context, _ *struct{}) (*core.Output[StoppedAgents], error) {
	caller, err := callerOf(ctx)
	if err != nil {
		return nil, err
	}
	ctx = context.WithoutCancel(ctx)
	wanted := halt{detail: fmt.Sprintf("stopped with all others from %s", core.CallerName(ctx, s.devices, caller)), deviceID: caller.DeviceID, rests: true}
	stopped, running, err := s.endAll(ctx, wanted)
	unconfirmed, confirmErr := s.confirmAll(ctx, running)
	err = errors.Join(err, confirmErr)
	outcome := core.Succeeded
	if err != nil {
		outcome = core.Failed
	}
	s.record(ctx, stopAllAction, "", outcome)
	if err != nil {
		return nil, err
	}
	return &core.Output[StoppedAgents]{Body: StoppedAgents{Stopped: stopped, Unconfirmed: unconfirmed}}, nil
}

func (s *Service) endAll(ctx context.Context, wanted halt) (stopped int, running []store.AgentSession, err error) {
	var failures []error
	for range stopAllLooks {
		sessionIDs, err := s.queries.ListAgentSessionsToStop(ctx)
		if err != nil {
			return stopped, running, fmt.Errorf("list the agents that run: %w", err)
		}
		if err := s.queries.DropAllQueuedAgentCrewNotes(ctx, s.now()); err != nil {
			return stopped, running, fmt.Errorf("drop the messages of managers that wait: %w", err)
		}
		if err := s.dropWaitingStarts(ctx); err != nil {
			return stopped, running, err
		}
		if len(sessionIDs) == 0 {
			return stopped, running, nil
		}
		failures = nil
		for _, sessionID := range sessionIDs {
			session, wasRunning, err := s.markEnded(ctx, sessionID, wanted)
			switch {
			case errors.Is(err, errUnknownSession):
				continue
			case err != nil:
				failures = append(failures, fmt.Errorf("stop session %s: %w", sessionID, err))
				continue
			case wasRunning:
				running = append(running, session)
			}
			stopped++
		}
	}
	return stopped, running, errors.Join(failures...)
}

func (s *Service) confirmAll(ctx context.Context, running []store.AgentSession) ([]string, error) {
	var group sync.WaitGroup
	var mutex sync.Mutex
	silent, failures := map[string]bool{}, []error(nil)
	for _, session := range running {
		group.Go(func() {
			if s.stopRun(ctx, session) {
				return
			}
			err := s.warnUnconfirmed(ctx, session.ID)
			mutex.Lock()
			defer mutex.Unlock()
			silent[session.NodeID] = true
			if err != nil && !errors.Is(err, errUnknownSession) {
				failures = append(failures, err)
			}
		})
	}
	group.Wait()
	unconfirmed := slices.AppendSeq([]string{}, maps.Keys(silent))
	slices.Sort(unconfirmed)
	return unconfirmed, errors.Join(failures...)
}
