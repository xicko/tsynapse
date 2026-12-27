package tags

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/tags/store"
	"github.com/xicko/tsynapse/server/internal/wording"
)

var startRules = core.Action{Kind: core.ActionStartRules}

type Service struct {
	queries *store.Queries
	events  events.Publisher
	audit   core.Audit
	actions core.Actions
	rules   core.Rules
	logger  *slog.Logger
	now     func() time.Time
}

func New(dependencies core.Dependencies, actions core.Actions, rules core.Rules) *Service {
	return &Service{
		queries: store.New(dependencies.Database),
		events:  dependencies.Events,
		audit:   dependencies.Audit,
		actions: actions,
		rules:   rules,
		logger:  dependencies.Logger,
		now:     dependencies.Now,
	}
}

func (s *Service) Run(context.Context) error {
	return nil
}

func (s *Service) list(ctx context.Context, input *core.PageInput) (*core.Output[core.Page[Tag]], error) {
	before, err := core.DecodeCursor(input.Cursor)
	if err != nil {
		return nil, err
	}
	rows, err := s.queries.ListTags(ctx, store.ListTagsParams{Before: before, RowLimit: int64(input.Limit) + 1})
	if err != nil {
		return nil, fmt.Errorf("list tags: %w", err)
	}
	shown := make(map[uuid.UUID]Tag, len(rows))
	for _, row := range rows {
		if shown[row.ID], err = s.present(ctx, row); err != nil {
			return nil, err
		}
	}
	page := core.NewPage(rows, input.Limit,
		func(row store.Tag) Tag { return shown[row.ID] },
		func(row store.Tag) uuid.UUID { return row.ID })
	return &core.Output[core.Page[Tag]]{Body: page}, nil
}

func (s *Service) create(ctx context.Context, input *CreateTagInput) (*NewTagOutput, error) {
	name, err := cleanName(input.Body.Name)
	if err != nil {
		return nil, err
	}
	action, err := s.encode(ctx, input.Body.Action)
	if err != nil {
		return nil, err
	}
	code := newCode()
	row, err := s.queries.CreateTag(ctx, store.CreateTagParams{Name: name, CodeHash: hashOf(code), Action: action, CreatedAt: s.now()})
	if err != nil {
		return nil, fmt.Errorf("store a tag: %w", err)
	}
	s.events.Publish(events.TagsUpdated, nil)
	tag, err := s.present(ctx, row)
	if err != nil {
		return nil, err
	}
	return &NewTagOutput{
		Location:     httpx.BasePath + "/tags/" + tag.ID,
		CacheControl: "no-store",
		Body:         NewTag{Tag: tag, Code: code},
	}, nil
}

func (s *Service) update(ctx context.Context, input *UpdateTagInput) (*core.Output[Tag], error) {
	id, err := uuid.Parse(input.TagID)
	if err != nil {
		return nil, notFound()
	}
	change := store.ChangeTagParams{ID: id}
	if input.Body.Name != nil {
		name, err := cleanName(*input.Body.Name)
		if err != nil {
			return nil, err
		}
		change.Name = &name
	}
	if input.Body.Action != nil {
		if change.Action, err = s.encode(ctx, *input.Body.Action); err != nil {
			return nil, err
		}
	}
	row, err := s.queries.ChangeTag(ctx, change)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, notFound()
	}
	if err != nil {
		return nil, fmt.Errorf("change a tag: %w", err)
	}
	s.events.Publish(events.TagsUpdated, nil)
	tag, err := s.present(ctx, row)
	if err != nil {
		return nil, err
	}
	return &core.Output[Tag]{Body: tag}, nil
}

func (s *Service) remove(ctx context.Context, input *PathInput) (*core.Empty, error) {
	id, err := uuid.Parse(input.TagID)
	if err != nil {
		return nil, notFound()
	}
	deleted, err := s.queries.DeleteTag(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("delete a tag: %w", err)
	}
	if deleted == 0 {
		return nil, notFound()
	}
	s.events.Publish(events.TagsUpdated, nil)
	return nil, nil
}

func (s *Service) encode(ctx context.Context, action core.Action) ([]byte, error) {
	if action.Kind != core.ActionWake && action.Kind != core.ActionRunJob && action != startRules {
		return nil, huma.Error422UnprocessableEntity("a tag wakes a computer, runs a job or starts rules",
			&huma.ErrorDetail{Location: "body.action.kind", Message: "expected wake, run-job, or start-rules and nothing else"})
	}
	_, err := s.targetOf(ctx, action)
	if errors.Is(err, core.ErrNotFound) {
		return nil, huma.Error422UnprocessableEntity("the device or the job of this action does not exist",
			&huma.ErrorDetail{Location: "body.action", Message: "names something that does not exist"})
	}
	if err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(action)
	if err != nil {
		return nil, fmt.Errorf("encode the action of a tag: %w", err)
	}
	return encoded, nil
}

func (s *Service) present(ctx context.Context, row store.Tag) (Tag, error) {
	action, err := actionOf(row)
	if err != nil {
		return Tag{}, err
	}
	tag := Tag{ID: row.ID.String(), Name: row.Name, Action: action, LastTappedAt: row.LastTappedAt, CreatedAt: row.CreatedAt}
	target, err := s.targetOf(ctx, action)
	if err != nil && !errors.Is(err, core.ErrNotFound) {
		return Tag{}, fmt.Errorf("read what a tag does: %w", err)
	}
	tag.TargetName = target.Name.In(wording.OfReader(ctx))
	return tag, nil
}

func (s *Service) targetOf(ctx context.Context, action core.Action) (core.ActionTarget, error) {
	if action == startRules {
		return core.ActionTarget{Name: wording.Say("its rules"), StartsAgent: true}, nil
	}
	return s.actions.Target(ctx, action)
}

func (s *Service) NameOf(ctx context.Context, tagID string) (string, error) {
	id, err := uuid.Parse(tagID)
	if err != nil {
		return "", core.ErrNotFound
	}
	name, err := s.queries.FindTagName(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", core.ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("find the name of a tag: %w", err)
	}
	return name, nil
}

func actionOf(row store.Tag) (core.Action, error) {
	var action core.Action
	if err := json.Unmarshal(row.Action, &action); err != nil {
		return core.Action{}, fmt.Errorf("decode the action of tag %s: %w", row.ID, err)
	}
	return action, nil
}

func cleanName(text string) (string, error) {
	name := strings.TrimSpace(strings.ReplaceAll(strings.ToValidUTF8(text, "\uFFFD"), "\x00", ""))
	if name == "" {
		return "", huma.Error422UnprocessableEntity("the name is blank",
			&huma.ErrorDetail{Location: "body.name", Message: "expected text that is not blank"})
	}
	return name, nil
}

func notFound() error {
	return huma.Error404NotFound("the tag does not exist")
}
