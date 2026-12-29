package rules

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/rules/store"
	"github.com/xicko/tsynapse/server/internal/secrecy"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const startConsent = "rule.start_agent"

func cleanName(text string) (string, error) {
	name := strings.TrimSpace(strings.ReplaceAll(strings.ToValidUTF8(text, "\uFFFD"), "\x00", ""))
	if name == "" {
		return "", refused("name", "expected text that is not blank")
	}
	return name, nil
}

func (s *Service) encodeTrigger(ctx context.Context, trigger RuleTrigger) ([]byte, error) {
	trigger.AppID, trigger.Words = strings.TrimSpace(trigger.AppID), strings.TrimSpace(trigger.Words)
	trigger.JobID, trigger.TagID = strings.ToLower(trigger.JobID), strings.ToLower(trigger.TagID)
	if trigger != fitting(trigger) {
		return nil, refused("trigger", fmt.Sprintf("%s does not take all of this", trigger.Kind))
	}
	if err := s.checkTrigger(ctx, trigger); err != nil {
		return nil, err
	}
	return encode(trigger)
}

func fitting(trigger RuleTrigger) RuleTrigger {
	switch trigger.Kind {
	case core.MomentMessage:
		return RuleTrigger{Kind: trigger.Kind, AppID: trigger.AppID, Words: trigger.Words}
	case core.MomentProblem:
		return RuleTrigger{Kind: trigger.Kind, Problem: trigger.Problem}
	case core.MomentJobDone, core.MomentJobFailed:
		return RuleTrigger{Kind: trigger.Kind, JobID: trigger.JobID}
	case core.MomentTag:
		return RuleTrigger{Kind: trigger.Kind, TagID: trigger.TagID}
	default:
		return RuleTrigger{Kind: trigger.Kind, DeviceID: trigger.DeviceID}
	}
}

func (s *Service) checkTrigger(ctx context.Context, trigger RuleTrigger) error {
	switch trigger.Kind {
	case core.MomentMessage:
		return checkMessage(trigger)
	case core.MomentProblem:
		if _, isKnown := s.problems[trigger.Problem]; !isKnown && trigger.Problem != "" {
			return refused("trigger.problem", "expected a kind of problem that the hub looks for")
		}
		return nil
	case core.MomentJobDone, core.MomentJobFailed:
		if trigger.JobID == "" {
			return refused("trigger.jobId", "expected the id of a job")
		}
		return s.checkFound(ctx, trigger, "trigger.jobId", "expected the id of a job")
	case core.MomentTag:
		return s.checkFound(ctx, trigger, "trigger.tagId", "expected the id of a tag")
	case core.MomentAgentDone:
		return s.checkFound(ctx, trigger, "trigger.deviceId", "expected the id of a device of this tailnet, or none")
	default:
		if err := s.checkFound(ctx, trigger, "trigger.deviceId", "expected the id of a device of this tailnet"); err != nil || !isAboutHome(trigger.Kind) {
			return err
		}
		problem, err := s.followProblem(ctx, trigger.DeviceID)
		if err != nil {
			return err
		}
		if !problem.IsEmpty() {
			return refused("trigger.deviceId", problem.String())
		}
		return nil
	}
}

func (s *Service) checkFound(ctx context.Context, trigger RuleTrigger, field, expected string) error {
	_, err := s.nameOf(ctx, trigger)
	if errors.Is(err, core.ErrNotFound) {
		return refused(field, expected)
	}
	return err
}

func checkMessage(trigger RuleTrigger) error {
	switch {
	case trigger.Words == "" && trigger.AppID == "":
		return refused("trigger.words", "expected words or an app")
	case trigger.Words != "" && startOf(trigger.Words) == "":
		return refused("trigger.words", "expected a letter or a digit")
	case strings.ContainsRune(trigger.AppID+trigger.Words, 0):
		return refused("trigger", "expected text without a zero character")
	}
	return nil
}

func startOf(words string) string {
	return strings.TrimRight(secrecy.Folded(words), " ")
}

func fits(trigger RuleTrigger, moment core.Moment) bool {
	isOther := trigger.AppID != "" && !strings.EqualFold(trigger.AppID, moment.AppID)
	if isOther || trigger.JobID != moment.JobID || trigger.TagID != moment.TagID || trigger.Problem != "" && trigger.Problem != moment.Problem {
		return false
	}
	return trigger.Words == "" || slices.ContainsFunc(moment.Texts, func(text string) bool {
		return strings.Contains(secrecy.Folded(text), startOf(trigger.Words))
	})
}

func (s *Service) encodeActions(ctx context.Context, wanted []core.Action) ([]byte, error) {
	for index, action := range wanted {
		_, err := s.actions.Target(ctx, action)
		location := fmt.Sprintf("actions[%d]", index)
		var known huma.StatusError
		switch {
		case err == nil:
		case errors.Is(err, core.ErrNotFound):
			return nil, refused(location, "names something that does not exist")
		case errors.As(err, &known):
			return nil, refused(location, known.Error())
		default:
			return nil, fmt.Errorf("read what an action is for: %w", err)
		}
	}
	if starting := slices.DeleteFunc(slices.Clone(wanted), func(action core.Action) bool { return action.Kind != core.ActionStartAgent }); len(starting) > 1 {
		return nil, refused("actions", "a rule starts one agent at most")
	}
	return encode(wanted)
}

func (s *Service) needPhoneToChange(ctx context.Context, row store.Rule, wanted *UpdateRuleInput) error {
	trigger, actions, err := partsOf(row)
	if err != nil {
		return err
	}
	allowed := actions
	if wanted.Body.Trigger != nil && *wanted.Body.Trigger != trigger {
		trigger, allowed = *wanted.Body.Trigger, nil
	}
	if len(wanted.Body.Actions) > 0 {
		actions = wanted.Body.Actions
	}
	return s.needPhoneToStartAgents(ctx, trigger, allowed, actions)
}

func (s *Service) needPhoneToStartAgents(ctx context.Context, trigger any, before, wanted []core.Action) error {
	caller, _ := identity.FromContext(ctx)
	for _, action := range wanted {
		if action.Kind != core.ActionStartAgent || action.DeviceID == caller.DeviceID || slices.Contains(before, action) {
			continue
		}
		where := wording.Say("one of your computers")
		if action.DeviceID != "" {
			where = wording.AsIs(core.NameOf(ctx, s.dependencies.Devices, action.DeviceID))
		}
		return s.dependencies.Consents.Need(ctx, core.Consent{
			Kind: startConsent, Subject: []any{trigger, wanted}, Detail: action.Task,
			Says: wording.Say("Add a rule that starts an agent on %s by itself", where),
		})
	}
	return nil
}

func (s *Service) followProblem(ctx context.Context, deviceID string) (wording.Text, error) {
	err := s.phones.MayFollow(ctx, deviceID)
	var known huma.StatusError
	switch {
	case err == nil:
		return wording.Text{}, nil
	case errors.As(err, &known):
		return wording.Say("Only your own phone or tablet reports whether it is at home"), nil
	default:
		return wording.Text{}, fmt.Errorf("read whose phone it is: %w", err)
	}
}

func isAboutHome(kind core.MomentKind) bool {
	return kind == core.MomentHome || kind == core.MomentAway
}

func encode(value any) ([]byte, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("encode a part of a rule: %w", err)
	}
	return encoded, nil
}

func partsOf(row store.Rule) (trigger RuleTrigger, actions []core.Action, err error) {
	if err := errors.Join(json.Unmarshal(row.Trigger, &trigger), json.Unmarshal(row.Actions, &actions)); err != nil {
		return RuleTrigger{}, nil, fmt.Errorf("decode the rule %s: %w", row.ID, err)
	}
	return trigger, actions, nil
}

func refused(field, reason string) error {
	return huma.Error422UnprocessableEntity("the rule cannot work like this",
		&huma.ErrorDetail{Location: "body." + field, Message: reason})
}

func notFound() error {
	return huma.Error404NotFound("the rule does not exist")
}
