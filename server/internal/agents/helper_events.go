package agents

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	mostHelperEvents   = 1000
	helperTextLimit    = 16 << 10
	helperOutputLimit  = 2 << 10
	helperFullLimit    = 1 << 20
	helperShortLimit   = 200
	helperSessionLimit = 4 << 20
)

var (
	agentDiffs  = diffLimits{one: diffLimit, all: diffsLimit}
	helperDiffs = diffLimits{one: 4 << 10, all: 8 << 10}
	noDiffs     = diffLimits{}
)

func (c *change) addHelperStep(ctx context.Context, helper *heldHelper, event nodelink.AgentEvent, current bool) error {
	limit, diffs := helperOutputLimit, helperDiffs
	if helper.Size > helperFullLimit {
		limit, diffs = helperShortLimit, noDiffs
	}
	step := store.CreateAgentEventsParams{Kind: event.Kind}
	holdsEdit, err := describeStep(&step, event, diffs)
	if err != nil {
		return err
	}
	if holdsEdit {
		if err := c.keepHelperEditOnce(ctx, helper, step.Call); err != nil {
			return err
		}
	}
	entry := store.CreateAgentHelperEventsParams{
		Kind: event.Kind, Body: shorten.Counted(storable(event.Text), limit), Tool: shorten.Line(event.Tool, toolLimit), Detail: shorten.Counted(storable(event.Detail), limit),
		At: c.moment(event.At), Call: step.Call, Action: step.Action, About: step.About, Changes: step.Changes,
	}
	if event.Kind == kindTool {
		helper.Steps++
		helper.NewestAction, helper.NewestTool, helper.NewestAbout = entry.Action, entry.Tool, shorten.Line(entry.About, helperAboutLimit)
		if event.Helper != nil {
			nested, err := c.beginHelper(ctx, helper, *event.Helper, entry.At, current)
			if err != nil {
				return err
			}
			entry.Starts = nested
		}
	} else {
		returned, err := c.startedBy(ctx, event.Helper)
		if err != nil {
			return err
		}
		entry.Starts = returned
	}
	c.addToHelper(helper, entry)
	return nil
}

func (c *change) addHelperText(helper *heldHelper, kind, text string, at time.Time) {
	if strings.TrimSpace(text) == "" {
		return
	}
	c.addToHelper(helper, store.CreateAgentHelperEventsParams{Kind: kind, Body: shorten.Counted(storable(text), helperTextLimit), At: at})
}

func (c *change) addToHelper(helper *heldHelper, entry store.CreateAgentHelperEventsParams) {
	helper.LastSequence++
	entry.HelperID, entry.Sequence = helper.ID, helper.LastSequence
	helper.Size += int64(len(entry.Body) + len(entry.Detail) + len(entry.About) + len(entry.Changes))
	helper.isChanged = true
	c.helpers.entries = append(c.helpers.entries, entry)
}

func (c *change) saveHelpers(ctx context.Context) error {
	var full []*heldHelper
	for _, helper := range c.helpers.held {
		if !helper.isChanged {
			continue
		}
		if helper.LastSequence-helper.RemovedThrough > mostHelperEvents {
			helper.RemovedThrough = helper.LastSequence - mostHelperEvents
			full = append(full, helper)
		}
		helper.Revision = c.nextHelperRevision()
		if err := c.queries.SaveAgentHelper(ctx, store.SaveAgentHelperParams{
			ID: helper.ID, State: helper.State, Reason: helper.Reason, Steps: helper.Steps,
			NewestAction: helper.NewestAction, NewestTool: helper.NewestTool, NewestAbout: helper.NewestAbout,
			LastSequence: helper.LastSequence, RemovedThrough: helper.RemovedThrough, Size: helper.Size,
			Revision: helper.Revision, StartedAt: helper.StartedAt, EndedAt: helper.EndedAt,
		}); err != nil {
			return fmt.Errorf("save a helper of an agent: %w", err)
		}
	}
	if len(c.helpers.entries) > 0 {
		if _, err := c.queries.CreateAgentHelperEvents(ctx, c.helpers.entries); err != nil {
			return fmt.Errorf("store what a helper did: %w", err)
		}
	}
	for _, helper := range full {
		if err := c.queries.RemoveAgentHelperEvents(ctx, store.RemoveAgentHelperEventsParams{HelperID: helper.ID, Through: helper.RemovedThrough}); err != nil {
			return fmt.Errorf("remove the first steps of a helper: %w", err)
		}
	}
	return c.countHelpers(ctx)
}

func (c *change) countHelpers(ctx context.Context) error {
	if len(c.helpers.held) == 0 {
		return nil
	}
	if c.helpers.hasEnd {
		large, err := c.queries.ListLargeAgentHelpers(ctx, store.ListLargeAgentHelpersParams{SessionID: c.session.ID, SizeLimit: helperSessionLimit})
		if err != nil {
			return fmt.Errorf("list the helpers with the oldest steps: %w", err)
		}
		for _, id := range large {
			if err := c.queries.ShortenAgentHelper(ctx, store.ShortenAgentHelperParams{ID: id, Revision: c.nextHelperRevision()}); err != nil {
				return fmt.Errorf("remove the steps of an older helper: %w", err)
			}
		}
	}
	counted, err := c.queries.CountAgentHelpers(ctx, c.session.ID)
	if err != nil {
		return fmt.Errorf("count the helpers of an agent: %w", err)
	}
	c.session.Helpers = counted.Working
	return nil
}

func toHelperEvent(row store.AgentHelperEvent) (AgentEvent, error) {
	return toEvent(store.AgentEvent{
		Sequence: row.Sequence, Kind: row.Kind, Body: row.Body, Tool: row.Tool, Detail: row.Detail, At: row.At,
		Call: row.Call, Action: row.Action, About: row.About, Changes: row.Changes, Starts: row.Starts,
	})
}

func toHelperEvents(rows []store.AgentHelperEvent) ([]AgentEvent, error) {
	items := make([]AgentEvent, 0, len(rows))
	for _, row := range rows {
		event, err := toHelperEvent(row)
		if err != nil {
			return nil, err
		}
		items = append(items, event)
	}
	return items, nil
}
