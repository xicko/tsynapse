package rules

import (
	"context"
	"errors"
	"fmt"
	"slices"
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
	runTimeout   = 30 * time.Second
	storeTimeout = 5 * time.Second
	keptRuns     = 20
	keptHomeRuns = 1
)

type result struct {
	state   string
	message string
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
	causedBy := s.causes.of(moment, s.dependencies.Now())
	if moment.IsNoNews {
		return
	}
	rows, err := s.startedBy(ctx, moment)
	if err != nil {
		if ctx.Err() == nil {
			s.dependencies.Logger.Error("read the rules for something that happened", "kind", moment.Kind, "error", err)
		}
		return
	}
	for _, row := range rows {
		s.keep(ctx, row, s.perform(ctx, row, moment, causedBy))
	}
	if len(rows) > 0 {
		s.publish()
	}
}

func (s *Service) startedBy(ctx context.Context, moment core.Moment) ([]store.Rule, error) {
	rows, err := s.queries.ListRulesFor(ctx, store.ListRulesForParams{Kind: string(moment.Kind), DeviceID: moment.DeviceID})
	if err != nil {
		return nil, fmt.Errorf("list the rules for something that happened: %w", err)
	}
	return slices.DeleteFunc(rows, func(row store.Rule) bool {
		trigger, _, err := partsOf(row)
		return err == nil && !fits(trigger, moment)
	}), nil
}

func (s *Service) CountStartedBy(ctx context.Context, moment core.Moment) (int, error) {
	rows, err := s.startedBy(ctx, moment)
	return len(rows), err
}

func (s *Service) startsAgent(ctx context.Context, actions []core.Action) (bool, error) {
	for _, action := range actions {
		target, err := s.actions.Target(ctx, action)
		if err != nil && !errors.Is(err, core.ErrNotFound) {
			return false, fmt.Errorf("read whether an action starts an agent: %w", err)
		}
		if target.StartsAgent {
			return true, nil
		}
	}
	return false, nil
}

func (s *Service) lockRefusal(ctx context.Context, moment core.Moment, actions []core.Action) (string, error) {
	if !moment.IsLocked {
		return "", nil
	}
	starts, err := s.startsAgent(ctx, actions)
	if err != nil || !starts {
		return "", err
	}
	return "The app lock was closed, and this starts an agent", nil
}

func (s *Service) perform(ctx context.Context, row store.Rule, moment core.Moment, causedBy string) result {
	ctx, cancel := context.WithTimeout(identity.WithCaller(ctx, identity.Caller{Login: row.Login}), runTimeout)
	defer cancel()
	trigger, actions, err := partsOf(row)
	if err != nil {
		return result{state: stateFailed, message: httperror.BeginLarge(s.inWords(row, err))}
	}
	if causedBy != "" {
		return result{state: stateSkipped, message: "“" + causedBy + "” caused this, and a rule never starts another one"}
	}
	refusal, err := s.lockRefusal(ctx, moment, actions)
	if err == nil && refusal == "" {
		refusal, err = s.refusal(ctx, row, trigger)
	}
	if err != nil {
		return result{state: stateFailed, message: httperror.BeginLarge(s.inWords(row, err))}
	}
	if refusal != "" {
		return result{state: stateSkipped, message: refusal}
	}
	ended := s.act(ctx, row, actions, core.ActionSource{
		Key: "rule:" + row.ID.String(), Name: row.Name, Data: map[string]string{"ruleId": row.ID.String()},
		DeviceID: moment.DeviceID, Happened: s.whatHappened(ctx, trigger, moment),
	})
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

func (s *Service) act(ctx context.Context, row store.Rule, actions []core.Action, source core.ActionSource) result {
	ended := result{state: stateDone}
	var told []string
	for _, action := range actions {
		done, err := s.actions.Run(ctx, source, action)
		if err != nil {
			ended.state = stateFailed
			done = httperror.BeginLarge(strings.TrimPrefix(done+": ", ": ") + s.inWords(row, err))
		} else {
			s.causes.note(row.Name, action, s.wokenBy(ctx, action), s.dependencies.Now())
		}
		told = append(told, done)
	}
	ended.message = strings.Join(told, "\n")
	return ended
}

func (s *Service) wokenBy(ctx context.Context, action core.Action) (deviceID string) {
	switch action.Kind {
	case core.ActionWake:
		return action.DeviceID
	case core.ActionRunJob:
		target, err := s.actions.Target(ctx, action)
		if err != nil {
			s.dependencies.Logger.Error("read which computer a job of a rule wakes", "job", action.JobID, "error", err)
		}
		return target.Wakes
	default:
		return ""
	}
}

func (s *Service) whatHappened(ctx context.Context, trigger RuleTrigger, moment core.Moment) string {
	if trigger.Kind == core.MomentProblem {
		trigger.Problem = moment.Problem
	}
	name, err := s.nameOf(ctx, trigger)
	if err != nil {
		return ""
	}
	told := happens(trigger, name)
	if moment.DeviceID == "" || moment.DeviceID == trigger.DeviceID {
		return told
	}
	if device, err := s.devices.Find(ctx, moment.DeviceID); err == nil {
		told += ", on " + device.DisplayName()
	}
	return told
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
