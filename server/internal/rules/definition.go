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
	"github.com/xicko/tsynapse/server/internal/rules/store"
	"github.com/xicko/tsynapse/server/internal/secrecy"
)

func cleanName(text string) (string, error) {
	name := strings.TrimSpace(strings.ReplaceAll(strings.ToValidUTF8(text, "\uFFFD"), "\x00", ""))
	if name == "" {
		return "", refused("name", "expected text that is not blank")
	}
	return name, nil
}

func (s *Service) encodeTrigger(ctx context.Context, trigger RuleTrigger) ([]byte, error) {
	trigger.AppID, trigger.Words = strings.TrimSpace(trigger.AppID), strings.TrimSpace(trigger.Words)
	if trigger.Kind == core.MomentMessage {
		if err := checkMessage(trigger); err != nil {
			return nil, err
		}
		return encode(trigger)
	}
	if trigger != (RuleTrigger{Kind: trigger.Kind, DeviceID: trigger.DeviceID}) {
		return nil, refused("trigger", "only a message has an app and words")
	}
	_, err := s.devices.Find(ctx, trigger.DeviceID)
	if errors.Is(err, core.ErrNotFound) {
		return nil, refused("trigger.deviceId", "expected the id of a device of this tailnet")
	}
	if err != nil {
		return nil, fmt.Errorf("find the device of a rule: %w", err)
	}
	if isAboutHome(trigger.Kind) {
		problem, err := s.followProblem(ctx, trigger.DeviceID)
		if err != nil {
			return nil, err
		}
		if problem != "" {
			return nil, refused("trigger.deviceId", problem)
		}
	}
	return encode(trigger)
}

func checkMessage(trigger RuleTrigger) error {
	switch {
	case trigger.DeviceID != "":
		return refused("trigger.deviceId", "a message may come from any device")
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
	if trigger.AppID != "" && !strings.EqualFold(trigger.AppID, moment.AppID) {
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
	return encode(wanted)
}

func (s *Service) followProblem(ctx context.Context, deviceID string) (string, error) {
	err := s.phones.MayFollow(ctx, deviceID)
	var known huma.StatusError
	switch {
	case err == nil:
		return "", nil
	case errors.As(err, &known):
		return "Only a phone or tablet of your own tells whether it is at home", nil
	default:
		return "", fmt.Errorf("read whose phone it is: %w", err)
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
