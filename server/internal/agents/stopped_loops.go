package agents

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	stopLoopAction  = "agent.stop_loop"
	stopLoopTimeout = 10 * time.Second

	loopStopped = "the owner stopped it"

	shownLoopLimit = 300
)

type AgentLoop struct {
	ID           string     `json:"id" format:"uuid" doc:"Stays the same from round to round"`
	Prompt       string     `json:"prompt" doc:"What the agent does in each round, in one line and shortened"`
	EverySeconds int64      `json:"everySeconds,omitempty" doc:"The time between the next two rounds. Missing when the agent chooses the time of each round itself, and for a prompt that comes only once"`
	Schedule     string     `json:"schedule,omitempty" doc:"The times of the rounds as a cron expression, in the time zone of the computer, for a loop that has one"`
	PacesItself  bool       `json:"pacesItself,omitempty" doc:"The agent chooses the time of the next round at the end of each one"`
	NextAt       *time.Time `json:"nextAt,omitempty" doc:"When the next round is due. Missing while a round runs after which the agent sets the next"`
}

type LoopInput struct {
	PathInput
	LoopID string `path:"loopId" format:"uuid"`
}

type stoppedLoop struct {
	nodelink.AgentLoop

	Told bool `json:"told"`
	Gone bool `json:"gone,omitempty"`
}

func (l stoppedLoop) isExpected() bool {
	return !l.Gone
}

func (l stoppedLoop) isUntold() bool {
	return !l.Told
}

func (s *Service) registerLoops(api huma.API) {
	huma.Register(api, core.Operation("stop-agent-loop", http.MethodDelete, "/agent-sessions/{sessionId}/loops/{loopId}", tag, "Stop a loop of a session. A round that runs goes on to its end, and no other one begins", http.StatusNoContent), s.stopLoop)
}

func (s *Service) stopLoop(ctx context.Context, input *LoopInput) (*core.Empty, error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	sessionID, err := sessionIDFrom(&input.PathInput)
	if err != nil {
		return nil, err
	}
	key, err := uuid.Parse(input.LoopID)
	if err != nil {
		return nil, huma.Error422UnprocessableEntity("the loop is not valid")
	}
	err = s.stopLoopAlone(context.WithoutCancel(ctx), sessionID, key)
	s.recordOutcome(ctx, stopLoopAction, sessionID, err)
	return nil, problem(err)
}

func (s *Service) stopLoopAlone(ctx context.Context, sessionID, key uuid.UUID) error {
	release, err := s.locks.acquire(ctx, sessionID)
	if err != nil {
		return err
	}
	defer release()
	session, err := s.change(ctx, sessionID, func(_ context.Context, made *change) error {
		return made.endLoops(loopStopped, func(loop keptLoop) bool { return loop.Key == key })
	})
	if err != nil {
		return err
	}
	return s.tellStoppedLoops(ctx, session)
}

func (s *Service) tellStoppedLoops(ctx context.Context, session store.AgentSession) error {
	untold := loopsWhere(session, stoppedLoop.isUntold)
	if len(untold) == 0 || !isActive(session.State) || !s.isLinked(session.NodeID) {
		return nil
	}
	err := s.call(ctx, stopLoopTimeout, session.NodeID, nodelink.MethodAgentStopLoops, nodelink.AgentStopLoops{SessionID: session.ID.String(), Run: session.Run, Items: untold}, nil)
	if err != nil && !nodelink.HasCode(err, nodelink.CodeNotFound) && !nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		s.logger.Warn("a computer does not know yet that a loop was stopped", "session", session.ID, "node", session.NodeID, "error", err)
		return nil
	}
	_, err = s.change(ctx, session.ID, func(_ context.Context, made *change) error {
		return made.markStopped(func(loop *stoppedLoop) {
			isTold := slices.ContainsFunc(untold, func(told nodelink.AgentLoop) bool { return told.ID == loop.ID })
			loop.Told = loop.Told || isTold && made.session.Run == session.Run
		})
	})
	return err
}

func (s *Service) leaveLoops(ctx context.Context, session store.AgentSession) (store.AgentSession, error) {
	if session.ForkedFrom == nil {
		return session, nil
	}
	source, err := s.find(ctx, *session.ForkedFrom)
	if err != nil {
		return session, err
	}
	left := keptStopped(source)
	for _, loop := range keptLoops(source) {
		left = append(left, stoppedLoop{AgentLoop: loop.Clipped()})
	}
	if len(left) == 0 {
		return session, nil
	}
	return s.change(ctx, session.ID, func(_ context.Context, made *change) error {
		return errors.Join(made.keepStopped(left), made.expectStoppedAgain(), made.carryStopped())
	})
}

func (s *Service) tellAllStoppedLoops(ctx context.Context) error {
	sessions, err := s.queries.ListAgentSessionsWithUntoldStops(ctx)
	if err != nil {
		return fmt.Errorf("list agent sessions with stopped loops: %w", err)
	}
	return s.eachAlone(ctx, sessions, func(ctx context.Context, sessionID uuid.UUID) error {
		session, err := s.find(ctx, sessionID)
		if err != nil {
			return err
		}
		return s.tellStoppedLoops(ctx, session)
	})
}

func keptStopped(row store.AgentSession) []stoppedLoop {
	var kept []stoppedLoop
	if json.Unmarshal(row.StoppedLoops, &kept) != nil {
		return nil
	}
	return kept
}

func loopsWhere(row store.AgentSession, isWanted func(stoppedLoop) bool) []nodelink.AgentLoop {
	var loops []nodelink.AgentLoop
	for _, loop := range keptStopped(row) {
		if isWanted(loop) {
			loops = append(loops, loop.AgentLoop)
		}
	}
	return loops
}

func (c *change) keepStopped(loops []stoppedLoop) error {
	if len(loops) == 0 {
		c.session.StoppedLoops = nil
		return nil
	}
	encoded, err := json.Marshal(loops[max(0, len(loops)-nodelink.MostAgentLoops):])
	if err != nil {
		return fmt.Errorf("encode the stopped loops of an agent: %w", err)
	}
	c.session.StoppedLoops = encoded
	return nil
}

func (c *change) markStopped(mark func(loop *stoppedLoop)) error {
	loops := keptStopped(c.session)
	for index := range loops {
		mark(&loops[index])
	}
	return c.keepStopped(loops)
}

func (c *change) takeStopped(told []nodelink.AgentLoop) (going []nodelink.AgentLoop, err error) {
	known, listed := keptStopped(c.session), []stoppedLoop{}
	for _, loop := range told {
		isKnown := slices.ContainsFunc(known, func(stopped stoppedLoop) bool { return stopped.ID == loop.ID })
		if !isKnown && !loop.Stopped {
			going = append(going, loop)
			continue
		}
		listed = append(listed, stoppedLoop{AgentLoop: loop.Clipped(), Told: loop.Stopped})
	}
	var kept []stoppedLoop
	for _, before := range known {
		if !slices.ContainsFunc(listed, func(loop stoppedLoop) bool { return loop.ID == before.ID }) {
			before.Told, before.Gone = true, true
			kept = append(kept, before)
		}
	}
	return going, c.keepStopped(append(kept, listed...))
}

func (c *change) expectStoppedAgain() error {
	return c.markStopped(func(loop *stoppedLoop) { loop.Gone = false })
}

func (c *change) carryStopped() error {
	return c.markStopped(func(loop *stoppedLoop) { loop.Told = true })
}

func loopsOf(row store.AgentSession) []AgentLoop {
	var loops []AgentLoop
	kept := keptLoops(row)
	slices.SortStableFunc(kept, func(left, right keptLoop) int { return left.NextAt.Compare(right.NextAt) })
	for _, loop := range kept {
		shown := AgentLoop{ID: loop.Key.String(), Prompt: shorten.Line(loop.Prompt, shownLoopLimit), EverySeconds: loop.EverySeconds, Schedule: loop.Schedule, PacesItself: loop.PacesItself}
		if !loop.Runs {
			shown.NextAt = &loop.NextAt
		}
		loops = append(loops, shown)
	}
	return loops
}
