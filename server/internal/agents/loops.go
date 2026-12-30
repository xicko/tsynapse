package agents

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	loopNote  = "Started again for the next round of a loop"
	loopEnded = "The loop ended, because %s"

	manyLoops = "a session has at most 50 loops, so this one runs only once"

	loopTooOld = "it ran for 30 days"
	loopFailed = "the agent failed 3 times in a row"

	loopKeptFor    = 30 * 24 * time.Hour
	loopGrace      = time.Minute
	loopTriesAgain = time.Hour
	loopFailures   = 3
	loopIDLimit    = 200
	scheduleLimit  = 200
)

type keptLoop struct {
	nodelink.AgentLoop

	Key      uuid.UUID `json:"key"`
	Since    time.Time `json:"since"`
	Run      int64     `json:"run"`
	Heard    int64     `json:"heard"`
	Begun    string    `json:"begun,omitempty"`
	Failures int       `json:"failures,omitempty"`
	FromHub  bool      `json:"fromHub,omitempty"`
}

func keptLoops(row store.AgentSession) []keptLoop {
	var kept []keptLoop
	if json.Unmarshal(row.Loops, &kept) != nil {
		return nil
	}
	return kept
}

func (c *change) keepLoops(loops []keptLoop) error {
	if len(loops) == 0 {
		c.session.Loops = nil
		return nil
	}
	encoded, err := json.Marshal(loops)
	if err != nil {
		return fmt.Errorf("encode the loops of an agent: %w", err)
	}
	c.session.Loops = encoded
	return nil
}

func (c *change) takeLoops(told *nodelink.AgentLoops) error {
	if told == nil || c.session.State == stateStopped {
		return nil
	}
	known, heard, loops := keptLoops(c.session), []nodelink.AgentLoop{}, []keptLoop{}
	for _, loop := range told.Items[:min(len(told.Items), nodelink.MostAgentLoops)] {
		heard = append(heard, storableLoop(loop))
	}
	going, err := c.takeStopped(heard)
	if err != nil {
		return err
	}
	for _, loop := range going {
		loops = append(loops, c.heardLoop(loop, known))
	}
	for _, before := range known {
		if (before.FromHub || c.isForgottenByAgent(before)) && !slices.ContainsFunc(loops, before.isSameAs) && len(loops) < nodelink.MostAgentLoops {
			loops = append(loops, before)
		}
	}
	return c.keepLoops(loops)
}

func (c *change) heardLoop(told nodelink.AgentLoop, known []keptLoop) keptLoop {
	loop := keptLoop{Key: uuid.New(), Since: c.now, Run: c.session.Run, Heard: c.session.LastSequence, AgentLoop: told}
	if loop.Runs {
		loop.NextAt = c.now.Add(loopTriesAgain)
	}
	if index := slices.IndexFunc(known, loop.isSameAs); index >= 0 {
		before := known[index]
		loop.Key, loop.Since, loop.Heard = before.Key, before.Since, before.Heard
		if before.ID == loop.ID && len(before.Prompt) > len(loop.Prompt) {
			loop.Prompt = before.Prompt
		}
	}
	return loop
}

func (c *change) setLoop(wanted *nodelink.AgentLoop) error {
	if wanted == nil || c.session.State == stateStopped {
		return nil
	}
	every := time.Duration(wanted.EverySeconds) * time.Second
	if strings.TrimSpace(wanted.Prompt) == "" || every < nodelink.ShortestLoopPause || every > nodelink.LongestLoopPause {
		return nil
	}
	loop := keptLoop{Key: uuid.New(), Since: c.now, Run: c.session.Run, Heard: c.session.LastSequence, FromHub: true, AgentLoop: storableLoop(nodelink.AgentLoop{
		ID: uuid.NewString(), Prompt: wanted.Prompt, EverySeconds: wanted.EverySeconds, NextAt: c.now.Add(every),
	})}
	loops := slices.DeleteFunc(keptLoops(c.session), func(known keptLoop) bool { return known.FromHub && known.Prompt == loop.Prompt })
	if len(loops) >= nodelink.MostAgentLoops {
		c.add(store.CreateAgentEventsParams{Kind: kindError, Body: manyLoops, At: c.now})
		return nil
	}
	return c.keepLoops(append(loops, loop))
}

func (l keptLoop) grace() time.Duration {
	if l.FromHub {
		return 0
	}
	return loopGrace
}

func storableLoop(told nodelink.AgentLoop) nodelink.AgentLoop {
	told.ID = shorten.To(storable(told.ID), loopIDLimit)
	told.Prompt = shorten.To(storable(told.Prompt), promptLimit)
	told.Schedule = shorten.Line(told.Schedule, scheduleLimit)
	told.EverySeconds, told.NextAt = max(told.EverySeconds, 0), told.NextAt.UTC()
	return told
}

func (l keptLoop) isSameAs(other keptLoop) bool {
	return l.ID == other.ID || l.PacesItself && other.PacesItself && l.Prompt == other.Prompt
}

func (c *change) isForgottenByAgent(loop keptLoop) bool {
	isLost := loop.PacesItself || !loop.Repeats() && !loop.NextAt.After(c.now)
	return isLost && loop.Run < c.session.Run && loop.Begun == "" && !loop.Runs
}

func (l keptLoop) messageID(sessionID uuid.UUID) uuid.UUID {
	return uuid.NewSHA1(sessionID, []byte(l.ID+l.NextAt.Format(time.RFC3339Nano)))
}

func (c *change) beginRound(messageID uuid.UUID) (bool, error) {
	loops := keptLoops(c.session)
	if slices.ContainsFunc(loops, func(loop keptLoop) bool { return loop.Begun == messageID.String() }) {
		return true, nil
	}
	index := slices.IndexFunc(loops, func(loop keptLoop) bool { return loop.messageID(c.session.ID) == messageID })
	if index < 0 {
		return false, nil
	}
	loop := &loops[index]
	loop.Begun = messageID.String()
	if loop.Repeats() {
		loop.AgentLoop = loop.After(c.now)
	} else {
		loop.NextAt, loop.Runs = c.now.Add(loopTriesAgain), true
	}
	return true, c.keepLoops(loops)
}

func (c *change) stopRounds() error {
	loops := keptLoops(c.session)
	return c.keepLoops(slices.DeleteFunc(loops, func(loop keptLoop) bool { return loop.Runs }))
}

func (c *change) forgetLoopsFrom(sequence int64) error {
	return c.keepLoops(slices.DeleteFunc(keptLoops(c.session), func(loop keptLoop) bool { return loop.Heard >= sequence }))
}

func goesOnByItself(session store.AgentSession) bool {
	return isActive(session.State) || session.Continues != "" || session.State != stateStopped && len(session.Loops) > 0
}

func (c *change) endWithLoops(state string) error {
	loops := keptLoops(c.session)
	if len(loops) == 0 {
		return nil
	}
	if state == stateStopped {
		return c.endLoops(stoppedReason, func(keptLoop) bool { return true })
	}
	for index := range loops {
		loops[index].Failures++
		loops[index].Runs = false
	}
	if err := c.keepLoops(loops); err != nil {
		return err
	}
	return c.endLoops(loopFailed, func(loop keptLoop) bool { return loop.Failures >= loopFailures })
}

func (l keptLoop) cameOnce() bool {
	return l.Runs && !l.PacesItself && !l.Repeats()
}

func (c *change) settleLoops(state string) error {
	loops := keptLoops(c.session)
	if state != stateIdle || !slices.ContainsFunc(loops, func(loop keptLoop) bool { return loop.Failures > 0 || loop.cameOnce() }) {
		return nil
	}
	loops = slices.DeleteFunc(loops, keptLoop.cameOnce)
	for index := range loops {
		loops[index].Failures = 0
	}
	return c.keepLoops(loops)
}

func (c *change) endLoops(reason string, isOver func(keptLoop) bool) error {
	loops := keptLoops(c.session)
	left, stopped := []keptLoop{}, keptStopped(c.session)
	for _, loop := range loops {
		if !isOver(loop) {
			left = append(left, loop)
			continue
		}
		if !loop.FromHub {
			stopped = append(stopped, stoppedLoop{AgentLoop: loop.Clipped()})
		}
		c.add(store.CreateAgentEventsParams{Kind: kindState, Body: c.session.State, Detail: fmt.Sprintf(loopEnded, reason), At: c.now})
	}
	return errors.Join(c.keepStopped(stopped), c.keepLoops(left))
}

func (s *Service) runLoops(ctx context.Context) error {
	sessions, err := s.queries.ListRestingAgentSessionsWithLoops(ctx)
	if err != nil {
		return fmt.Errorf("list agent sessions with loops: %w", err)
	}
	return s.eachAlone(ctx, sessions, s.runLoop)
}

func (s *Service) eachAlone(ctx context.Context, sessions []uuid.UUID, work func(ctx context.Context, sessionID uuid.UUID) error) error {
	group := errgroup.Group{}
	group.SetLimit(deliveriesAtOnce)
	for _, sessionID := range sessions {
		group.Go(func() error {
			release, err := s.locks.acquire(ctx, sessionID)
			if err != nil {
				return err
			}
			defer release()
			if err := work(context.WithoutCancel(ctx), sessionID); err != nil && !errors.Is(err, errUnknownSession) {
				return fmt.Errorf("look after the loops of session %s: %w", sessionID, err)
			}
			return nil
		})
	}
	return group.Wait()
}

func (s *Service) runLoop(ctx context.Context, sessionID uuid.UUID) error {
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return err
	}
	now := s.now()
	if !isResting(session.State) {
		return nil
	}
	if !s.isStillWanted(session) {
		return s.loopsEnd(ctx, sessionID, notAllowedReason, func(keptLoop) bool { return true })
	}
	isTooOld := func(loop keptLoop) bool { return now.Sub(loop.Since) >= loopKeptFor }
	if slices.ContainsFunc(keptLoops(session), isTooOld) {
		return s.loopsEnd(ctx, sessionID, loopTooOld, isTooOld)
	}
	if session.Continues != "" || !s.isThereSince(session.NodeID, now.Add(-loopGrace)) {
		return nil
	}
	loop, isDue := overdue(keptLoops(session), now)
	if !isDue || now.Sub(session.UpdatedAt) < loop.grace() {
		return nil
	}
	if wasHandedFor(session, now) {
		return nil
	}
	waiting, err := s.queries.ListWaitingAgentMessages(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("list waiting agent messages: %w", err)
	}
	if len(waiting) > 0 {
		return nil
	}
	messageID := loop.messageID(sessionID)
	refusal := s.pass(ctx, session, request{text: loop.Prompt, because: loopNote, messageID: messageID.String()})
	switch {
	case isAway(refusal), mayWorkLater(refusal), errors.Is(refusal, errStillTelling):
		return nil
	case refusal != nil:
		return s.loopsEnd(ctx, sessionID, explain(refusal), func(keptLoop) bool { return true })
	}
	_, err = s.change(ctx, sessionID, func(_ context.Context, made *change) error {
		_, err := made.beginRound(messageID)
		return err
	})
	return err
}

func (s *Service) isThereSince(nodeID string, limit time.Time) bool {
	known, _ := s.compared.Load(nodeID)
	comparedAt, hasCompared := known.(time.Time)
	return hasCompared && !comparedAt.After(limit) && s.isLinked(nodeID)
}

func overdue(loops []keptLoop, now time.Time) (loop keptLoop, isDue bool) {
	if len(loops) == 0 {
		return keptLoop{}, false
	}
	first := slices.MinFunc(loops, func(left, right keptLoop) int {
		return cmp.Or(left.NextAt.Compare(right.NextAt), cmp.Compare(left.ID, right.ID))
	})
	return first, now.Sub(first.NextAt) >= first.grace()
}

func (s *Service) loopsEnd(ctx context.Context, sessionID uuid.UUID, reason string, isOver func(keptLoop) bool) error {
	_, err := s.change(ctx, sessionID, func(_ context.Context, made *change) error {
		return made.endLoops(reason, isOver)
	})
	return err
}
