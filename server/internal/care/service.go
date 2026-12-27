package care

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/care/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
)

const (
	lookEvery   = time.Minute
	lookTimeout = 20 * time.Second
	muteAction  = "problems.mute"
	talkAction  = "problems.unmute"
)

type Service struct {
	dependencies core.Dependencies
	queries      *store.Queries
	checks       []core.Check
	counts       counts
	failures     map[string]string
	tellRules    core.TellMoment
}

func New(dependencies core.Dependencies, checks []core.Check) *Service {
	made := &Service{
		dependencies: dependencies,
		queries:      store.New(dependencies.Database),
		counts:       newCounts(),
		failures:     map[string]string{},
		tellRules:    func(core.Moment) {},
	}
	made.checks = slices.Concat(checks, []core.Check{made.restartCheck()})
	return made
}

func (s *Service) Run(ctx context.Context) error {
	for ctx.Err() == nil {
		s.report(ctx, "", s.Look(ctx))
		select {
		case <-ctx.Done():
		case <-time.After(lookEvery):
		}
	}
	return nil
}

func (s *Service) Look(ctx context.Context) error {
	stored, err := s.queries.ListProblems(ctx)
	if err != nil {
		return fmt.Errorf("read the known problems: %w", err)
	}
	muted, err := s.queries.ListMutedKinds(ctx)
	if err != nil {
		return fmt.Errorf("read which problems are muted: %w", err)
	}
	var changed bool
	var after outcome
	for _, check := range s.checks {
		known := ofKind(stored, check.Kind)
		after.open += countOpen(known)
		findings, err := s.ask(ctx, check)
		if err != nil {
			continue
		}
		for _, problem := range s.counts.weigh(check.Kind, known, findings, s.dependencies.Now()) {
			if err := s.queries.StoreProblem(ctx, store.StoreProblemParams(problem)); err != nil {
				return fmt.Errorf("store a problem: %w", err)
			}
			s.log(known[problem.Subject], problem)
			before := known[problem.Subject]
			if after.add(before, problem) && !isBack(before, problem, s.dependencies.Now()) {
				s.tellRules(core.Moment{Kind: core.MomentProblem, DeviceID: problem.DeviceID, Problem: problem.Kind})
			}
			known[problem.Subject] = problem
			changed = true
		}
		after.news = append(after.news, s.untold(check, known, slices.Contains(muted, check.Kind))...)
	}
	if changed {
		s.publish()
	}
	return s.tell(ctx, after)
}

func ofKind(stored []store.Problem, kind string) map[string]store.Problem {
	known := map[string]store.Problem{}
	for _, problem := range stored {
		if problem.Kind == kind {
			known[problem.Subject] = problem
		}
	}
	return known
}

func (s *Service) ask(ctx context.Context, check core.Check) ([]core.Finding, error) {
	limited, cancel := context.WithTimeout(ctx, lookTimeout)
	defer cancel()
	findings, err := check.Look(limited)
	if errors.Is(err, core.ErrTooEarly) {
		return nil, err
	}
	s.report(ctx, check.Kind, err)
	return findings, err
}

func (s *Service) report(ctx context.Context, kind string, err error) {
	if ctx.Err() != nil {
		return
	}
	if err == nil {
		delete(s.failures, kind)
		return
	}
	if s.failures[kind] != err.Error() {
		s.failures[kind] = err.Error()
		s.dependencies.Logger.Error("look for problems", "kind", kind, "error", err)
	}
}

func (s *Service) log(before, after store.Problem) {
	logger := s.dependencies.Logger.With("kind", after.Kind, "subject", after.Subject)
	switch {
	case after.SolvedAt != nil:
		logger.Info("a problem is over")
	case before.SolvedAt != nil || before.Level < after.Level:
		logger.Warn("a problem", "level", after.Level, "title", after.Title)
	}
}

func (s *Service) publish() {
	s.dependencies.Events.Publish(events.ProblemUpdated, nil)
}

func (s *Service) find(kind string) (core.Check, bool) {
	index := slices.IndexFunc(s.checks, func(check core.Check) bool { return check.Kind == kind })
	if index < 0 {
		return core.Check{}, false
	}
	return s.checks[index], true
}
