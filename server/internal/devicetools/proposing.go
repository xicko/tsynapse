package devicetools

import (
	"cmp"
	"context"
	"fmt"
	"strings"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	ruleTitle  = "Turn on a rule"
	ruleAction = "agent.device.propose_rule"
	mostListed = 30
)

func (s *Service) propose(ctx context.Context, asked core.DeviceAsk, wanted nodelink.DeviceRuleAsk) (core.DeviceAnswer, error) {
	ctx = identity.WithCaller(ctx, asked.Asker)
	suggested, err := s.suggestedBy(ctx, wanted)
	if err != nil {
		return core.DeviceAnswer{}, err
	}
	sentence, err := s.rules.InWords(ctx, suggested)
	if err != nil {
		return core.DeviceAnswer{}, err
	}
	lines := []string{"rule: " + plain(sentence.String()), "at most: " + perHour(cmp.Or(suggested.MostPerHour, core.UsualRunsPerHour))}
	if suggested.Name != "" {
		lines = append(lines, "name: "+plain(suggested.Name))
	}
	question := nodelink.AgentCrewQuestion{Title: ruleTitle, Text: strings.Join(lines, "\n")}
	if !isApproved(asked, question) {
		return core.DeviceAnswer{Question: &question}, nil
	}
	ruleID, inTheWay, err := s.rules.TurnOn(ctx, suggested)
	if err != nil {
		return core.DeviceAnswer{}, err
	}
	if err := s.audit.Record(ctx, ruleAction, ruleID, core.Succeeded); err != nil {
		s.logger.Error("record a rule of an agent", "rule", ruleID, "error", err)
	}
	told := "The rule is on: " + sentence.String() + ". The owner finds it under Schedules, Rules, and can change it or turn it off there."
	if len(inTheWay) > 0 {
		told += " It could not do everything now, so tell the owner why. " + strings.Join(inTheWay, ". ") + "."
	}
	return core.DeviceAnswer{Text: told}, nil
}

func (s *Service) suggestedBy(ctx context.Context, wanted nodelink.DeviceRuleAsk) (core.SuggestedRule, error) {
	parts, err := s.rules.Parts(ctx)
	if err != nil {
		return core.SuggestedRule{}, fmt.Errorf("list what a rule can name: %w", err)
	}
	suggested := core.SuggestedRule{Name: strings.TrimSpace(wanted.Name), MostPerHour: wanted.MostPerHour}
	trigger := core.RuleTrigger{Kind: core.MomentKind(wanted.When), Words: strings.TrimSpace(wanted.Words)}
	if trigger.DeviceID, err = s.deviceOf(ctx, wanted.Device); err != nil {
		return core.SuggestedRule{}, err
	}
	if trigger.Problem, err = pick("problem", parts.Problems, wanted.Problem, false); err != nil {
		return core.SuggestedRule{}, err
	}
	isAboutJob := trigger.Kind == core.MomentJobDone || trigger.Kind == core.MomentJobFailed
	if trigger.JobID, err = pick("job", parts.Jobs, wanted.Job, isAboutJob); err != nil {
		return core.SuggestedRule{}, err
	}
	if trigger.TagID, err = pick("tag", parts.Tags, wanted.Tag, trigger.Kind == core.MomentTag); err != nil {
		return core.SuggestedRule{}, err
	}
	suggested.Trigger = trigger
	for _, deed := range wanted.Do {
		action := core.Action{Kind: core.ActionKind(deed.Kind)}
		if words := strings.TrimSpace(deed.Text); action.Kind == core.ActionStartAgent {
			action.Task = words
		} else {
			action.Text = words
		}
		if action.DeviceID, err = s.deviceOf(ctx, deed.Device); err != nil {
			return core.SuggestedRule{}, err
		}
		if action.JobID, err = pick("job", parts.Jobs, deed.Job, action.Kind == core.ActionRunJob); err != nil {
			return core.SuggestedRule{}, err
		}
		suggested.Actions = append(suggested.Actions, action)
	}
	return suggested, nil
}

func (s *Service) deviceOf(ctx context.Context, name string) (string, error) {
	if strings.TrimSpace(name) == "" {
		return "", nil
	}
	device, err := s.named(ctx, name)
	return device.ID, err
}

func pick(what string, there []core.Named, wanted string, isNeeded bool) (string, error) {
	wanted = strings.TrimSpace(wanted)
	if wanted == "" && !isNeeded {
		return "", nil
	}
	var found []core.Named
	for _, one := range there {
		if one.ID == wanted || strings.EqualFold(strings.TrimSpace(one.Name), wanted) {
			found = append(found, one)
		}
	}
	switch {
	case len(found) == 1:
		return found[0].ID, nil
	case len(found) > 1:
		return "", core.AgentRefusalError("Several are called that, so the rule cannot name this " + what + ". The owner has to rename one first.")
	case len(there) == 0:
		return "", core.AgentRefusalError("There is no " + what + " yet, and only the owner can make one.")
	default:
		return "", core.AgentRefusalError("There is no such " + what + ". " + listed(there))
	}
}

func listed(there []core.Named) string {
	names := make([]string, 0, mostListed)
	for _, one := range there[:min(len(there), mostListed)] {
		names = append(names, plain(one.Name))
	}
	if left := len(there) - len(names); left > 0 {
		return fmt.Sprintf("The newest are: %s. There are %d more.", strings.Join(names, "; "), left)
	}
	return "There are: " + strings.Join(names, "; ") + "."
}

func perHour(times int32) string {
	if times == 1 {
		return "once an hour"
	}
	return fmt.Sprintf("%d times an hour", times)
}
