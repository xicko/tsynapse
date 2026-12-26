package agents

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/agents/store"
)

const editFoundWithin = 1000

func holdTheEdit(changes []AgentChange) bool {
	return len(changes) > 0 && !slices.ContainsFunc(changes, func(change AgentChange) bool { return change.Diff == "" })
}

func firstLine(text string) string {
	line, _, _ := strings.Cut(text, "\n")
	return line
}

func (c *change) keepEditOnce(ctx context.Context, call string) error {
	if call == "" {
		return nil
	}
	for index, entry := range slices.Backward(c.entries) {
		if entry.Kind == kindTool && entry.Call == call {
			c.entries[index].Detail = firstLine(entry.Detail)
			return nil
		}
	}
	if err := c.queries.ShortenAgentStep(ctx, store.ShortenAgentStepParams{
		SessionID: c.session.ID, Call: call, After: c.session.LastSequence - editFoundWithin,
	}); err != nil {
		return fmt.Errorf("keep the text of an edit once: %w", err)
	}
	return nil
}

func (c *change) keepHelperEditOnce(ctx context.Context, helper *heldHelper, call string) error {
	if call == "" {
		return nil
	}
	for index, entry := range slices.Backward(c.helpers.entries) {
		if entry.HelperID == helper.ID && entry.Kind == kindTool && entry.Call == call {
			c.helpers.entries[index].Detail = firstLine(entry.Detail)
			helper.Size -= int64(len(entry.Detail) - len(c.helpers.entries[index].Detail))
			return nil
		}
	}
	saved, err := c.queries.ShortenAgentHelperStep(ctx, store.ShortenAgentHelperStepParams{HelperID: helper.ID, Call: call})
	if err != nil {
		return fmt.Errorf("keep the text of an edit of a helper once: %w", err)
	}
	helper.Size = max(helper.Size-saved, 0)
	return nil
}
