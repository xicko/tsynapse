package rules

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/rules/store"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	mostRules      = 50
	mostActions    = 3
	waitingMoments = 256
)

type Service struct {
	dependencies core.Dependencies
	queries      *store.Queries
	devices      core.Devices
	phones       core.PhoneFollower
	actions      core.Actions
	moments      chan core.Moment
	chains       chains
	toldAt       map[uuid.UUID]time.Time
	problems     map[string]wording.Text
	tags         core.Tags
	jobs         core.JobNames
}

func New(dependencies core.Dependencies, phones core.PhoneFollower, actions core.Actions) *Service {
	return &Service{
		dependencies: dependencies,
		queries:      store.New(dependencies.Database),
		devices:      dependencies.Devices,
		phones:       phones,
		actions:      actions,
		moments:      make(chan core.Moment, waitingMoments),
		toldAt:       map[uuid.UUID]time.Time{},
	}
}

func (s *Service) UseTags(tags core.Tags) {
	s.tags = tags
}

func (s *Service) KnowProblems(labels map[string]wording.Text) {
	s.problems = labels
}

func (s *Service) list(ctx context.Context, input *core.PageInput) (*core.Output[core.Page[Rule]], error) {
	before, err := core.DecodeCursor(input.Cursor)
	if err != nil {
		return nil, err
	}
	rows, err := s.queries.ListRules(ctx, store.ListRulesParams{Login: loginOf(ctx), Before: before, RowLimit: int64(input.Limit) + 1})
	if err != nil {
		return nil, fmt.Errorf("list rules: %w", err)
	}
	shown, err := s.present(ctx, rows...)
	if err != nil {
		return nil, err
	}
	page := core.NewPage(rows, input.Limit,
		func(row store.Rule) Rule { return shown[row.ID] },
		func(row store.Rule) uuid.UUID { return row.ID })
	return &core.Output[core.Page[Rule]]{Body: page}, nil
}

func (s *Service) create(ctx context.Context, input *CreateRuleInput) (*core.Created[Rule], error) {
	name, err := cleanName(input.Body.Name)
	if err != nil {
		return nil, err
	}
	trigger, err := s.encodeTrigger(ctx, input.Body.Trigger)
	if err != nil {
		return nil, err
	}
	actions, err := s.encodeActions(ctx, input.Body.Actions)
	if err != nil {
		return nil, err
	}
	if err := s.needPhoneToStartAgents(ctx, input.Body.Trigger, nil, input.Body.Actions); err != nil {
		return nil, err
	}
	row, err := s.queries.CreateRule(ctx, store.CreateRuleParams{
		Login:       loginOf(ctx),
		Name:        name,
		Trigger:     trigger,
		Actions:     actions,
		MostPerHour: input.Body.MostPerHour,
		Enabled:     input.Body.Enabled,
		CreatedAt:   s.dependencies.Now(),
		MostRules:   mostRules,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, huma.Error409Conflict(fmt.Sprintf("there are %d rules already, which is the most", mostRules))
	}
	if err != nil {
		return nil, fmt.Errorf("store a rule: %w", err)
	}
	rule, err := s.changed(ctx, row)
	if err != nil {
		return nil, err
	}
	return &core.Created[Rule]{Location: httpx.BasePath + "/rules/" + rule.ID, Body: rule}, nil
}

func (s *Service) get(ctx context.Context, input *PathInput) (*core.Output[Rule], error) {
	row, err := s.find(ctx, input.RuleID)
	if err != nil {
		return nil, err
	}
	shown, err := s.present(ctx, row)
	if err != nil {
		return nil, err
	}
	return &core.Output[Rule]{Body: shown[row.ID]}, nil
}

func (s *Service) update(ctx context.Context, input *UpdateRuleInput) (*core.Output[Rule], error) {
	id, err := uuid.Parse(input.RuleID)
	if err != nil {
		return nil, notFound()
	}
	change := store.ChangeRuleParams{ID: id, Login: loginOf(ctx), MostPerHour: input.Body.MostPerHour, Enabled: input.Body.Enabled}
	if input.Body.Name != nil {
		name, err := cleanName(*input.Body.Name)
		if err != nil {
			return nil, err
		}
		change.Name = &name
	}
	if input.Body.Trigger != nil {
		if change.Trigger, err = s.encodeTrigger(ctx, *input.Body.Trigger); err != nil {
			return nil, err
		}
	}
	if len(input.Body.Actions) > 0 {
		if change.Actions, err = s.encodeActions(ctx, input.Body.Actions); err != nil {
			return nil, err
		}
	}
	if input.Body.Trigger != nil || len(input.Body.Actions) > 0 {
		current, err := s.find(ctx, input.RuleID)
		if err != nil {
			return nil, err
		}
		if err := s.needPhoneToChange(ctx, current, input); err != nil {
			return nil, err
		}
	}
	row, err := s.queries.ChangeRule(ctx, change)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, notFound()
	}
	if err != nil {
		return nil, fmt.Errorf("change a rule: %w", err)
	}
	rule, err := s.changed(ctx, row)
	if err != nil {
		return nil, err
	}
	return &core.Output[Rule]{Body: rule}, nil
}

func (s *Service) remove(ctx context.Context, input *PathInput) (*core.Empty, error) {
	id, err := uuid.Parse(input.RuleID)
	if err != nil {
		return nil, notFound()
	}
	deleted, err := s.queries.DeleteRule(ctx, store.DeleteRuleParams{ID: id, Login: loginOf(ctx)})
	if err != nil {
		return nil, fmt.Errorf("delete a rule: %w", err)
	}
	if deleted == 0 {
		return nil, notFound()
	}
	s.publish()
	return nil, nil
}

func (s *Service) listRuns(ctx context.Context, input *RunsInput) (*core.Output[core.Page[RuleRun]], error) {
	row, err := s.find(ctx, input.RuleID)
	if err != nil {
		return nil, err
	}
	before, err := core.DecodeCursor(input.Cursor)
	if err != nil {
		return nil, err
	}
	runs, err := s.queries.ListRuns(ctx, store.ListRunsParams{RuleID: row.ID, Before: before, RowLimit: int64(input.Limit) + 1})
	if err != nil {
		return nil, fmt.Errorf("list the runs of a rule: %w", err)
	}
	reader := wording.OfReader(ctx)
	page := core.NewPage(runs, input.Limit, func(run store.RuleRun) RuleRun { return toRun(run, reader) }, func(run store.RuleRun) uuid.UUID { return run.ID })
	return &core.Output[core.Page[RuleRun]]{Body: page}, nil
}

func (s *Service) find(ctx context.Context, ruleID string) (store.Rule, error) {
	id, err := uuid.Parse(ruleID)
	if err != nil {
		return store.Rule{}, notFound()
	}
	row, err := s.queries.GetRule(ctx, store.GetRuleParams{ID: id, Login: loginOf(ctx)})
	if errors.Is(err, pgx.ErrNoRows) {
		return store.Rule{}, notFound()
	}
	if err != nil {
		return store.Rule{}, fmt.Errorf("read a rule: %w", err)
	}
	return row, nil
}

func (s *Service) changed(ctx context.Context, row store.Rule) (Rule, error) {
	s.publish()
	shown, err := s.present(ctx, row)
	return shown[row.ID], err
}

func (s *Service) present(ctx context.Context, rows ...store.Rule) (map[uuid.UUID]Rule, error) {
	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	newest, err := s.queries.ListNewestRuns(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("read the newest runs of the rules: %w", err)
	}
	last := make(map[uuid.UUID]*RuleRun, len(newest))
	for _, run := range newest {
		last[run.RuleID] = new(toRun(run, wording.OfReader(ctx)))
	}
	shown := make(map[uuid.UUID]Rule, len(rows))
	for _, row := range rows {
		rule, err := s.toRule(ctx, row)
		if err != nil {
			return nil, err
		}
		rule.LastRun = last[row.ID]
		shown[row.ID] = rule
	}
	return shown, nil
}

func (s *Service) toRule(ctx context.Context, row store.Rule) (Rule, error) {
	trigger, actions, err := partsOf(row)
	if err != nil {
		return Rule{}, err
	}
	rule := Rule{
		ID:          row.ID.String(),
		Trigger:     trigger,
		Actions:     make([]RuleAction, 0, len(actions)),
		MostPerHour: row.MostPerHour,
		Enabled:     row.Enabled,
		LastRanAt:   row.LastRanAt,
		CreatedAt:   row.CreatedAt,
	}
	names, err := s.namesOfParts(ctx, trigger, actions)
	if err != nil {
		return Rule{}, err
	}
	reader := wording.OfReader(ctx)
	rule.Name, rule.TriggerName = names.nameFor(row, trigger, actions).In(reader), names.trigger.In(reader)
	for place, action := range actions {
		rule.Actions = append(rule.Actions, RuleAction{Action: action, TargetName: names.targets[place].In(reader)})
	}
	return rule, nil
}

func (s *Service) nameOf(ctx context.Context, trigger RuleTrigger) (wording.Text, error) {
	switch trigger.Kind {
	case core.MomentMessage:
		if trigger.AppID == "" {
			return wording.Text{}, nil
		}
		names, err := s.dependencies.AppNames.NamesOf(ctx, []string{trigger.AppID})
		if err != nil {
			return wording.Text{}, fmt.Errorf("find the app of a rule: %w", err)
		}
		return wording.AsIs(cmp.Or(names[trigger.AppID], trigger.AppID)), nil
	case core.MomentProblem:
		return s.problems[trigger.Problem], nil
	case core.MomentJobDone, core.MomentJobFailed:
		job, err := s.actions.Target(ctx, core.Action{Kind: core.ActionRunJob, JobID: trigger.JobID})
		if err != nil {
			return wording.Text{}, fmt.Errorf("find the job of a rule: %w", err)
		}
		return job.Name, nil
	case core.MomentTag:
		return s.tags.NameOf(ctx, trigger.TagID)
	default:
		if trigger.Kind == core.MomentAgentDone && trigger.DeviceID == "" {
			return wording.Text{}, nil
		}
		device, err := s.devices.Find(ctx, trigger.DeviceID)
		if err != nil {
			return wording.Text{}, fmt.Errorf("find the device of a rule: %w", err)
		}
		return wording.AsIs(device.DisplayName()), nil
	}
}

func toRun(run store.RuleRun, reader wording.Language) RuleRun {
	shown := RuleRun{ID: run.ID.String(), State: run.State, Message: cmp.Or(run.Texts.In(reader), run.Message), At: run.At}
	if run.Times > 1 {
		shown.Count = run.Times
	}
	return shown
}

func (s *Service) publish() {
	s.dependencies.Events.Publish(events.RulesUpdated, nil)
}
