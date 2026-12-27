package rules

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/httperror"
	"github.com/xicko/tsynapse/server/internal/rules/store"
	"github.com/xicko/tsynapse/server/internal/shorten"
	"github.com/xicko/tsynapse/server/internal/wording"
)

type partNames struct {
	trigger wording.Text
	targets []wording.Text
}

func (s *Service) namesOfParts(ctx context.Context, trigger RuleTrigger, actions []core.Action) (partNames, error) {
	name, err := s.nameOf(ctx, trigger)
	if err != nil && !errors.Is(err, core.ErrNotFound) {
		return partNames{}, err
	}
	names := partNames{trigger: name, targets: make([]wording.Text, len(actions))}
	for place, action := range actions {
		target, err := s.actions.Target(ctx, action)
		if err != nil && !errors.Is(err, core.ErrNotFound) {
			return partNames{}, fmt.Errorf("read what a rule does: %w", err)
		}
		names.targets[place] = target.Name
	}
	return names, nil
}

func (n partNames) nameFor(row store.Rule, trigger RuleTrigger, actions []core.Action) wording.Text {
	deeds := make([]wording.Text, len(actions))
	for place, action := range actions {
		deeds[place] = does(action, n.targets[place])
	}
	sentence := asName(inOneSentence(trigger, n.trigger, wording.Listed(deeds)))
	isNamedAfterIt := slices.ContainsFunc(wording.Languages, func(spoken wording.Language) bool { return sentence.In(spoken) == row.Name })
	if isNamedAfterIt || sentence.In(wording.Mongolian) == httperror.BeginLarge(row.Name) {
		return sentence
	}
	return wording.AsIs(row.Name)
}

func asName(sentence wording.Text) wording.Text {
	return sentence.Changed(func(_ wording.Language, text string) string { return shorten.To(text, longestName) })
}

func (s *Service) linkTo(ctx context.Context, row store.Rule, trigger RuleTrigger, actions []core.Action) link {
	names, err := s.namesOfParts(ctx, trigger, actions)
	if err != nil {
		s.dependencies.Logger.Error("name a rule that runs", "rule", row.ID, "error", err)
		return link{id: row.ID, name: wording.AsIs(row.Name), login: row.Login}
	}
	return link{id: row.ID, name: names.nameFor(row, trigger, actions), login: row.Login}
}
