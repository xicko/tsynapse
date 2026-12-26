package rules

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/httperror"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/rules/store"
)

const (
	stateDone    = "done"
	stateFailed  = "failed"
	stateSkipped = "skipped"

	runAction    = "rule.run"
	runTimeout   = 20 * time.Second
	storeTimeout = 5 * time.Second
	keptRuns     = 20
	keptHomeRuns = 1
	causedFor    = core.WakePatience + time.Minute
)

type result struct {
	state   string
	message string
}

type cause struct {
	rule  string
	until time.Time
}

type causes map[string]cause

func (c causes) take(moment core.Moment, now time.Time) string {
	if moment.Kind != core.MomentDeviceOn {
		return ""
	}
	found := c[moment.DeviceID]
	delete(c, moment.DeviceID)
	if now.After(found.until) {
		return ""
	}
	return found.rule
}

func (s *Service) Note(moment core.Moment) {
	select {
	case s.moments <- moment:
	default:
		s.dependencies.Logger.Error("too much happened at once, so no rule heard of this", "kind", moment.Kind)
	}
}

func (s *Service) Run(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case moment := <-s.moments:
			s.react(ctx, moment)
		}
	}
}

func (s *Service) react(ctx context.Context, moment core.Moment) {
	causedBy := s.causes.take(moment, s.dependencies.Now())
	rows, err := s.queries.ListRulesFor(ctx, store.ListRulesForParams{Kind: string(moment.Kind), DeviceID: moment.DeviceID})
	if err != nil {
		if ctx.Err() == nil {
			s.dependencies.Logger.Error("read the rules for something that happened", "kind", moment.Kind, "error", err)
		}
		return
	}
	for _, row := range rows {
		s.keep(ctx, row, s.perform(ctx, row, causedBy))
	}
	if len(rows) > 0 {
		s.publish()
	}
}

func (s *Service) perform(ctx context.Context, row store.Rule, causedBy string) result {
	ctx, cancel := context.WithTimeout(identity.WithCaller(ctx, identity.Caller{Login: row.Login}), runTimeout)
	defer cancel()
	trigger, actions, err := partsOf(row)
	if err != nil {
		return result{state: stateFailed, message: httperror.BeginLarge(s.inWords(row, err))}
	}
	if causedBy != "" {
		return result{state: stateSkipped, message: "“" + causedBy + "” caused this, and a rule never starts another one"}
	}
	refusal, err := s.refusal(ctx, row, trigger)
	if err != nil {
		return result{state: stateFailed, message: httperror.BeginLarge(s.inWords(row, err))}
	}
	if refusal != "" {
		return result{state: stateSkipped, message: refusal}
	}
	ended := s.act(ctx, row, actions)
	outcome := core.Succeeded
	if ended.state == stateFailed {
		outcome = core.Failed
	}
	if err := s.dependencies.Audit.Record(ctx, runAction, row.ID.String(), outcome); err != nil {
		s.dependencies.Logger.Error("record that a rule ran", "rule", row.ID, "error", err)
	}
	return ended
}

func (s *Service) refusal(ctx context.Context, row store.Rule, trigger RuleTrigger) (string, error) {
	if !s.dependencies.StillAllows(identity.Caller{Login: row.Login}) {
		return "Its owner may not use this hub any more", nil
	}
	if isAboutHome(trigger.Kind) {
		if problem, err := s.followProblem(ctx, trigger.DeviceID); err != nil || problem != "" {
			return problem, err
		}
	}
	ran, err := s.queries.CountRunsSince(ctx, store.CountRunsSinceParams{RuleID: row.ID, Since: s.dependencies.Now().Add(-time.Hour)})
	if err != nil {
		return "", fmt.Errorf("count the runs of a rule: %w", err)
	}
	if ran >= int64(row.MostPerHour) {
		return "It ran as often in the last hour as it may", nil
	}
	return "", nil
}

func (s *Service) act(ctx context.Context, row store.Rule, actions []core.Action) result {
	ended := result{state: stateDone}
	source := core.ActionSource{Key: "rule:" + row.ID.String(), Name: row.Name}
	var told []string
	for _, action := range actions {
		done, err := s.actions.Run(ctx, source, action)
		if err != nil {
			ended.state = stateFailed
			done = httperror.BeginLarge(strings.TrimPrefix(done+": ", ": ") + s.inWords(row, err))
		} else if action.Kind == core.ActionWake {
			s.causes[action.DeviceID] = cause{rule: row.Name, until: s.dependencies.Now().Add(causedFor)}
		}
		told = append(told, done)
	}
	ended.message = strings.Join(told, "\n")
	return ended
}

func (s *Service) inWords(row store.Rule, err error) string {
	var known huma.StatusError
	switch {
	case errors.Is(err, core.ErrNotFound):
		return "what it was for is gone"
	case errors.As(err, &known):
		return known.Error()
	case errors.Is(err, context.DeadlineExceeded):
		return "it took too long"
	default:
		s.dependencies.Logger.Error("run a rule", "rule", row.ID, "error", err)
		return "something went wrong in the hub"
	}
}

func (s *Service) keep(ctx context.Context, row store.Rule, ended result) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), storeTimeout)
	defer cancel()
	err := pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		return s.store(ctx, s.queries.WithTx(transaction), row, ended)
	})
	if err != nil {
		s.dependencies.Logger.Error("store that a rule ran", "rule", row.ID, "error", err)
	}
}

func (s *Service) store(ctx context.Context, queries *store.Queries, row store.Rule, ended result) error {
	now := s.dependencies.Now()
	if ended.state == stateSkipped {
		repeated, err := queries.SkipAgain(ctx, store.SkipAgainParams{RuleID: row.ID, Message: ended.message, At: now})
		if err != nil || repeated > 0 {
			return err
		}
	} else if err := queries.NoteRan(ctx, store.NoteRanParams{ID: row.ID, At: now}); err != nil {
		return err
	}
	if err := queries.AddRun(ctx, store.AddRunParams{RuleID: row.ID, State: ended.state, Message: ended.message, At: now}); err != nil {
		return err
	}
	kept := int64(keptRuns)
	if trigger, _, err := partsOf(row); err == nil && isAboutHome(trigger.Kind) {
		kept = keptHomeRuns
	}
	return queries.ForgetRuns(ctx, store.ForgetRunsParams{RuleID: row.ID, Before: now.Add(-time.Hour), Kept: kept})
}
