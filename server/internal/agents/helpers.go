package agents

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	mostHelpers      = 1000
	helperKeyLimit   = 200
	helperNameLimit  = 200
	helperKindLimit  = 60
	helperAboutLimit = 200

	restartedHelpers = "the agent started again"
	lostHelpers      = "tsynapse on the computer restarted"
)

var helperEndings = []string{nodelink.HelperFinished, nodelink.HelperFailed, nodelink.HelperStopped}

type helperWork struct {
	held    map[string]*heldHelper
	entries []store.CreateAgentHelperEventsParams
	hasEnd  bool
	isNews  bool
}

type heldHelper struct {
	store.AgentHelper
	isChanged bool
}

func (c *change) helper(ctx context.Context, key string) (*heldHelper, error) {
	if key == "" || len(key) > helperKeyLimit {
		return nil, nil
	}
	if held, isHeld := c.helpers.held[key]; isHeld {
		return held, nil
	}
	row, err := c.queries.FindAgentHelper(ctx, store.FindAgentHelperParams{SessionID: c.session.ID, Key: key})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find a helper of an agent: %w", err)
	}
	return c.hold(row), nil
}

func (c *change) hold(row store.AgentHelper) *heldHelper {
	if c.helpers.held == nil {
		c.helpers.held = map[string]*heldHelper{}
	}
	held := &heldHelper{AgentHelper: row}
	c.helpers.held[row.Key] = held
	return held
}

func (c *change) takeFromHelper(ctx context.Context, event nodelink.AgentEvent, current bool) error {
	helper, err := c.helper(ctx, storable(event.HelperID))
	if err != nil {
		return err
	}
	isAboutItself := event.Kind == nodelink.AgentHelperKind
	switch {
	case helper == nil && isAboutItself && isAtWork(event.Helper) && current:
		return c.adoptHelper(ctx, event)
	case helper == nil:
		return nil
	case slices.Contains(stepKinds, event.Kind):
		return c.addHelperStep(ctx, helper, event, current)
	case isAboutItself && event.Helper == nil:
		c.addHelperText(helper, "message", event.Text, c.moment(event.At))
	case isAboutItself && isAtWork(event.Helper) && current:
		c.addHelperText(helper, kindPrompt, event.Helper.Task, c.moment(event.At))
		helper.goesOn(c.moment(event.At))
	case isAboutItself && !isAtWork(event.Helper) && helper.State == nodelink.HelperWorking:
		c.addHelperText(helper, "message", event.Text, c.moment(event.At))
		c.endHelper(helper, event.Helper.State, shorten.Line(event.Detail, detailLimit), c.moment(event.At))
	}
	return nil
}

func isAtWork(told *nodelink.AgentHelper) bool {
	return told != nil && told.State == nodelink.HelperWorking
}

func (c *change) beginHelper(ctx context.Context, parent *heldHelper, told nodelink.AgentHelper, at time.Time, current bool) (*uuid.UUID, error) {
	key := storable(told.ID)
	if key == "" || len(key) > helperKeyLimit {
		return nil, nil
	}
	known, err := c.helper(ctx, key)
	if err != nil {
		return nil, err
	}
	if known != nil {
		if current {
			known.goesOn(at)
		}
		return &known.ID, nil
	}
	counted, err := c.queries.CountAgentHelpers(ctx, c.session.ID)
	if err != nil {
		return nil, fmt.Errorf("count the helpers of an agent: %w", err)
	}
	if counted.Total >= mostHelpers {
		return nil, nil
	}
	wanted := store.CreateAgentHelperParams{
		SessionID: c.session.ID, Key: key,
		Description: shorten.Line(told.Description, helperNameLimit), Kind: shorten.Line(told.Kind, helperKindLimit), Task: shorten.Counted(storable(told.Task), helperTextLimit),
		State: nodelink.HelperWorking, Revision: c.nextHelperRevision(), StartedAt: at,
	}
	if parent != nil {
		wanted.ParentID = &parent.ID
	}
	if !current {
		wanted.State, wanted.EndedAt = nodelink.HelperStopped, &at
	}
	row, err := c.queries.CreateAgentHelper(ctx, wanted)
	if err != nil {
		return nil, fmt.Errorf("store a helper of an agent: %w", err)
	}
	return &c.hold(row).ID, nil
}

func (c *change) startedBy(ctx context.Context, told *nodelink.AgentHelper) (*uuid.UUID, error) {
	if told == nil {
		return nil, nil
	}
	helper, err := c.helper(ctx, storable(told.ID))
	if err != nil || helper == nil {
		return nil, err
	}
	return &helper.ID, nil
}

func (c *change) nextHelperRevision() int64 {
	c.helpers.isNews = true
	c.session.HelpersRevision++
	return c.session.HelpersRevision
}

func (c *change) adoptHelper(ctx context.Context, event nodelink.AgentEvent) error {
	told, at := *event.Helper, c.moment(event.At)
	told.ID = event.HelperID
	id, err := c.beginHelper(ctx, nil, told, at, true)
	if err != nil || id == nil {
		return err
	}
	c.add(store.CreateAgentEventsParams{
		Kind: kindTool, Tool: shorten.Line(event.Tool, toolLimit), Call: storable(told.ID), Action: "task",
		About: shorten.Line(told.Description, helperNameLimit), At: at, Starts: id,
	})
	return nil
}

func (h *heldHelper) goesOn(at time.Time) {
	if h.State == nodelink.HelperWorking {
		return
	}
	h.State, h.Reason, h.StartedAt, h.EndedAt, h.isChanged = nodelink.HelperWorking, "", at, nil, true
}

func (c *change) endHelper(helper *heldHelper, state, reason string, at time.Time) {
	if !slices.Contains(helperEndings, state) {
		state = nodelink.HelperStopped
	}
	if at.Before(helper.StartedAt) {
		at = helper.StartedAt
	}
	helper.State, helper.Reason, helper.EndedAt, helper.isChanged = state, reason, &at, true
	c.helpers.hasEnd = true
}

func (c *change) loseHelpers(ctx context.Context, reason string) error {
	if c.session.Helpers == 0 && len(c.helpers.held) == 0 {
		return nil
	}
	working, err := c.queries.ListWorkingAgentHelpers(ctx, c.session.ID)
	if err != nil {
		return fmt.Errorf("list the helpers of an agent: %w", err)
	}
	for _, row := range working {
		if c.helpers.held[row.Key] == nil {
			c.hold(row)
		}
	}
	for _, helper := range c.helpers.held {
		if helper.State == nodelink.HelperWorking {
			c.endHelper(helper, nodelink.HelperStopped, reason, c.now)
		}
	}
	return nil
}

type AgentHelperName struct {
	Description string `json:"description,omitempty" doc:"What the agent called the work of the helper"`
	Kind        string `json:"kind,omitempty" doc:"The kind of helper, when the agent named one"`
}

func helperNameOf(told *nodelink.AgentHelperName) ([]byte, error) {
	if told == nil {
		return nil, nil
	}
	encoded, err := json.Marshal(AgentHelperName{Description: shorten.Line(told.Description, helperNameLimit), Kind: shorten.Line(told.Kind, helperKindLimit)})
	if err != nil {
		return nil, fmt.Errorf("encode the name of a helper: %w", err)
	}
	return encoded, nil
}

func toHelperName(encoded []byte) (*AgentHelperName, error) {
	if encoded == nil {
		return nil, nil
	}
	var name AgentHelperName
	if err := json.Unmarshal(encoded, &name); err != nil {
		return nil, fmt.Errorf("read the name of a helper: %w", err)
	}
	return &name, nil
}
