package agents

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	continuesRestart = "restart"
	continuesLimit   = "limit"

	automaticPrompt = "automatic"
	restartPrompt   = "The computer restarted or stood still while you worked. Look at what is already done and go on."
	restartNote     = "Continued after a restart or a pause"
	formerPrompt    = "The computer restarted while you worked. Look at what is already done and go on."
	limitPrompt     = "The usage limit is reset. Go on."
	limitReset      = "Continued after the usage limit was reset"

	interruptedFor  = time.Hour
	restartsAnHour  = 2
	limitedFor      = 24 * time.Hour
	limitsADay      = 3
	failureHeldBack = time.Minute

	awayTooLong     = "the computer was offline for more than an hour"
	interruptedMore = "it was interrupted several times within an hour"
	awayAllDay      = "the computer was offline for more than a day after the usage limit was reset"
	limitedMore     = "it reached the usage limit several times within a day"
	switchedOff     = "continuing by itself was turned off"
)

type continuation struct {
	prompt   string
	note     string
	within   time.Duration
	most     int64
	tooLate  string
	tooOften string
}

var continuations = map[string]continuation{
	continuesRestart: {prompt: restartPrompt, note: restartNote, within: interruptedFor, most: restartsAnHour, tooLate: awayTooLong, tooOften: interruptedMore},
	continuesLimit:   {prompt: limitPrompt, note: limitReset, within: limitedFor, most: limitsADay, tooLate: awayAllDay, tooOften: limitedMore},
}

func isAutomatic(prompt string) bool {
	return prompt == restartPrompt || prompt == formerPrompt || prompt == limitPrompt || prompt == sharedPrompt || prompt == overloadPrompt
}

func (c *change) goOnAfterRestart(interruptedAt time.Time) {
	if !c.mayGoOn || c.session.OpinionOf != nil || c.session.State != stateFailed || c.session.ResumeToken == "" || c.now.Sub(interruptedAt) > interruptedFor {
		return
	}
	c.session.Continues, c.session.ContinueAt = continuesRestart, &interruptedAt
	c.outcome = outcome{}
}

func (c *change) goOnNever() {
	c.session.Continues, c.session.ContinueAt, c.session.ContinueTold = "", nil, false
}

func (s *Service) agentsGoOn(ctx context.Context) bool {
	settings, err := s.settings.Current(ctx)
	if err != nil {
		s.logger.Error("read whether agents go on by themselves", "error", err)
	}
	return settings.AgentsGoOn
}

func (s *Service) goOn(ctx context.Context) error {
	sessions, err := s.queries.ListAgentSessionsThatGoOn(ctx)
	if err != nil {
		return fmt.Errorf("list agent sessions that go on: %w", err)
	}
	group := errgroup.Group{}
	group.SetLimit(deliveriesAtOnce)
	for _, sessionID := range sessions {
		group.Go(func() error {
			release, err := s.locks.acquire(ctx, sessionID)
			if err != nil {
				return err
			}
			defer release()
			if err := s.continueOne(context.WithoutCancel(ctx), sessionID); err != nil && !errors.Is(err, errUnknownSession) {
				return fmt.Errorf("continue session %s: %w", sessionID, err)
			}
			return nil
		})
	}
	return group.Wait()
}

func (s *Service) continueOne(ctx context.Context, sessionID uuid.UUID) error {
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return err
	}
	if session.Continues == "" || session.ContinueAt == nil || !isResting(session.State) {
		return nil
	}
	shared, err := s.turnOf(ctx, session)
	if err != nil || shared.waits || shared.settled || s.now().Before(dueAt(session)) {
		return err
	}
	if shared.shared {
		handedOver, err := s.countHandOvers(ctx, session)
		if err != nil {
			return err
		}
		if handedOver >= handOversADay {
			return s.giveWay(ctx, session, "", handedOverMore)
		}
	}
	obstacle, err := s.whyNot(ctx, session)
	if err != nil {
		return err
	}
	if obstacle != "" {
		return s.continueNever(ctx, sessionID, obstacle)
	}
	waiting, err := s.queries.ListWaitingAgentMessages(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("list waiting agent messages: %w", err)
	}
	if _, isExpected := firstForNow(waiting); isExpected || !s.isLinked(session.NodeID) {
		return s.tellInterrupted(ctx, sessionID)
	}
	kind, reason := continuations[session.Continues], session.Continues
	asked := request{text: kind.prompt, because: kind.note, goesOn: session.Continues == continuesRestart}
	if shared.shared {
		asked.text, reason = sharedPrompt, begunByHandOver
	}
	if session.Continues == continuesLimit {
		asked.messageID = limitMessageID(session)
	}
	refusal := s.pass(ctx, session, asked)
	if errors.Is(refusal, errChanged) || nodelink.HasCode(refusal, nodelink.CodeUnavailable) {
		return s.tellInterrupted(ctx, sessionID)
	}
	if refusal != nil && !isAway(refusal) {
		return s.continueNever(ctx, sessionID, explain(refusal))
	}
	if refusal != nil && session.Continues == continuesLimit {
		return s.tellInterrupted(ctx, sessionID)
	}
	note := store.NoteAgentContinuationParams{SessionID: sessionID, Reason: reason, At: s.now()}
	if err := s.queries.NoteAgentContinuation(ctx, note); err != nil {
		return fmt.Errorf("note that an agent went on: %w", err)
	}
	if asked.goesOn && errors.Is(refusal, context.DeadlineExceeded) {
		return s.tellInterrupted(ctx, sessionID)
	}
	return s.forgetWait(ctx, session)
}

func (s *Service) forgetWait(ctx context.Context, before store.AgentSession) error {
	_, err := s.change(ctx, before.ID, func(_ context.Context, made *change) error {
		if made.session.Continues == before.Continues && sameMoment(made.session.ContinueAt, before.ContinueAt) {
			made.goOnNever()
		}
		return nil
	})
	return err
}

func (s *Service) whyNot(ctx context.Context, session store.AgentSession) (string, error) {
	now, kind := s.now(), continuations[session.Continues]
	if now.Sub(*session.ContinueAt) > kind.within {
		return kind.tooLate, nil
	}
	if !s.isStillWanted(session) {
		return notAllowedReason, nil
	}
	if !s.agentsGoOn(ctx) {
		return switchedOff, nil
	}
	earlier, err := s.queries.CountAgentContinuations(ctx, store.CountAgentContinuationsParams{
		SessionID: session.ID,
		Reason:    session.Continues,
		After:     now.Add(-kind.within),
	})
	if err != nil {
		return "", fmt.Errorf("count how often an agent went on: %w", err)
	}
	if earlier >= kind.most {
		return kind.tooOften, nil
	}
	return "", nil
}

func (s *Service) continueNever(ctx context.Context, sessionID uuid.UUID, reason string) error {
	_, err := s.change(ctx, sessionID, func(_ context.Context, made *change) error {
		if made.session.Continues == "" {
			return nil
		}
		switch {
		case made.session.Continues == continuesLimit:
			made.outcome = outcome{text: stoppedOutcome, then: wording.Say("it did not continue by itself")}
		case !made.session.ContinueTold:
			made.outcome = outcome{text: failedOutcome}
		}
		made.goOnNever()
		made.add(store.CreateAgentEventsParams{Kind: kindError, Body: fmt.Sprintf("Not continued by itself, because %s", reason), At: made.now})
		return nil
	})
	return err
}

func (s *Service) tellInterrupted(ctx context.Context, sessionID uuid.UUID) error {
	_, err := s.change(ctx, sessionID, func(_ context.Context, made *change) error {
		if made.session.Continues == "" || made.session.ContinueTold {
			return nil
		}
		since, told := made.session.UpdatedAt, outcome{text: interruptedOutcome, then: goesOnLater}
		if made.session.Continues == continuesLimit {
			since, told = dueAt(made.session), outcome{text: stillWaitsOutcome, then: goesOnLater}
		}
		if made.now.Sub(since) < failureHeldBack {
			return nil
		}
		made.session.ContinueTold = true
		made.outcome = told
		return nil
	})
	return err
}
