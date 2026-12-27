package rules

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
)

const (
	longestName  = 100
	longestWords = 200

	errNoPerson = core.AgentRefusalError("A rule belongs to a person, and nobody with a login gave you this task.")
	errNoDeeds  = core.AgentRefusalError("Say one to three things that the rule does.")
	errPerHour  = core.AgentRefusalError("A rule runs from 1 to 60 times in an hour.")
	errTooLong  = core.AgentRefusalError("A name has up to 100 letters, words to look for up to 200.")
	errNoSuch   = core.AgentRefusalError("A rule cannot do that. The description of this tool lists what can start a rule and what it can do.")
)

func (s *Service) UseJobs(jobs core.JobNames) {
	s.jobs = jobs
}

func (s *Service) Parts(ctx context.Context) (core.RuleParts, error) {
	var parts core.RuleParts
	for kind, label := range s.problems {
		parts.Problems = append(parts.Problems, core.Named{ID: kind, Name: label})
	}
	slices.SortFunc(parts.Problems, func(a, b core.Named) int { return cmp.Compare(a.Name, b.Name) })
	var err error
	if parts.Jobs, err = s.jobs.Names(ctx); err != nil {
		return core.RuleParts{}, err
	}
	parts.Tags, err = s.tags.Names(ctx)
	return parts, err
}

func (s *Service) InWords(ctx context.Context, suggested core.SuggestedRule) (string, error) {
	switch {
	case loginOf(ctx) == "":
		return "", errNoPerson
	case len(suggested.Actions) == 0 || len(suggested.Actions) > mostActions:
		return "", errNoDeeds
	case suggested.MostPerHour < 0 || suggested.MostPerHour > core.MostRunsPerHour:
		return "", errPerHour
	case isTooLong(suggested):
		return "", errTooLong
	}
	if _, err := s.encodeTrigger(ctx, suggested.Trigger); err != nil {
		return "", toldToAgent(err)
	}
	if _, err := s.encodeActions(ctx, suggested.Actions); err != nil {
		return "", toldToAgent(err)
	}
	name, err := s.nameOf(ctx, suggested.Trigger)
	if err != nil {
		return "", err
	}
	happening := happens(suggested.Trigger, name)
	if happening == "" {
		return "", errNoSuch
	}
	deeds := make([]string, len(suggested.Actions))
	for place, action := range suggested.Actions {
		target, err := s.actions.Target(ctx, action)
		if err != nil {
			return "", fmt.Errorf("name what a rule is for: %w", err)
		}
		if deeds[place] = does(action, target.Name); deeds[place] == "" {
			return "", errNoSuch
		}
	}
	return inOneSentence(happening, deeds), nil
}

func (s *Service) TurnOn(ctx context.Context, suggested core.SuggestedRule) (ruleID string, inTheWay []string, err error) {
	sentence, err := s.InWords(ctx, suggested)
	if err != nil {
		return "", nil, err
	}
	var wanted CreateRuleInput
	wanted.Body.Name = cmp.Or(suggested.Name, shortened(sentence))
	wanted.Body.Trigger, wanted.Body.Actions = suggested.Trigger, suggested.Actions
	wanted.Body.MostPerHour, wanted.Body.Enabled = cmp.Or(suggested.MostPerHour, core.UsualRunsPerHour), true
	made, err := s.create(ctx, &wanted)
	if err != nil {
		return "", nil, toldToAgent(err)
	}
	return made.Body.ID, s.inTheWayOf(ctx, made.Body.ID), nil
}

func (s *Service) inTheWayOf(ctx context.Context, ruleID string) []string {
	trial, err := s.try(ctx, &PathInput{RuleID: ruleID})
	if err != nil {
		s.dependencies.Logger.Error("try a rule that an agent suggested", "rule", ruleID, "error", err)
		return nil
	}
	var problems []string
	if trial.Body.Problem != "" {
		problems = append(problems, trial.Body.Problem)
	}
	for _, step := range trial.Body.Steps {
		if step.Problem != "" {
			problems = append(problems, step.Text+": "+step.Problem)
		}
	}
	return problems
}

func isTooLong(suggested core.SuggestedRule) bool {
	return utf8.RuneCountInString(suggested.Name) > longestName || utf8.RuneCountInString(suggested.Trigger.Words) > longestWords
}

func shortened(sentence string) string {
	if utf8.RuneCountInString(sentence) <= longestName {
		return sentence
	}
	return string([]rune(sentence)[:longestName-1]) + "…"
}

func toldToAgent(err error) error {
	var problem *huma.ErrorModel
	if !errors.As(err, &problem) || len(problem.Errors) == 0 {
		return core.ToldToAgent(err)
	}
	reasons := make([]string, len(problem.Errors))
	for place, reason := range problem.Errors {
		reasons[place] = strings.TrimPrefix(reason.Location, "body.") + ": " + reason.Message
	}
	return core.AgentRefusalError("The rule cannot work like this. " + strings.Join(reasons, ". ") + ".")
}
