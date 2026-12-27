package tags

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/tags/store"
	"github.com/xicko/tsynapse/server/internal/wording"
)

func usualName(action core.Action, target wording.Text) wording.Text {
	switch action.Kind {
	case core.ActionStartRules:
		return wording.Say("Sticker")
	case core.ActionWake:
		return wording.Say("Wake %s", target)
	default:
		return target
	}
}

func nameOf(row store.Tag, action core.Action, target wording.Text) wording.Text {
	usual := usualName(action, target)
	isUsual := slices.ContainsFunc(wording.Languages, func(spoken wording.Language) bool { return strings.EqualFold(usual.In(spoken), row.Name) })
	if isUsual {
		return usual
	}
	return wording.AsIs(row.Name)
}

func (s *Service) NameOf(ctx context.Context, tagID string) (wording.Text, error) {
	id, err := uuid.Parse(tagID)
	if err != nil {
		return wording.Text{}, core.ErrNotFound
	}
	row, err := s.queries.FindTag(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return wording.Text{}, core.ErrNotFound
	}
	if err != nil {
		return wording.Text{}, fmt.Errorf("find the name of a tag: %w", err)
	}
	action, err := actionOf(row)
	if err != nil {
		return wording.Text{}, err
	}
	target, err := s.targetOf(ctx, action)
	if err != nil && !errors.Is(err, core.ErrNotFound) {
		return wording.Text{}, fmt.Errorf("read what a tag does: %w", err)
	}
	return nameOf(row, action, target.Name), nil
}
