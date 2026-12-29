package jobs

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/jobs/cron"
	"github.com/xicko/tsynapse/server/internal/jobs/store"
	"github.com/xicko/tsynapse/server/internal/shorten"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	whenAwayWait     = "wait"
	whenAwaySkip     = "skip"
	defaultWaitHours = 12

	promptAction = "agent.schedule"
	nameLimit    = 100
)

type planned struct {
	dueAt      *time.Time
	maker      identity.Caller
	beginsAnew bool
	allowedAt  *time.Time
	allowedBy  string
}

func limitsFrom(given *JobLimits) JobLimits {
	if given == nil {
		return JobLimits{}
	}
	return *given
}

func (d *definition) replaceTimes(input *UpdateJobInput) {
	if input.Body.Schedule != nil {
		d.runAt = nil
	}
	if input.Body.RunAt != nil {
		d.runAt = input.Body.RunAt
		d.limits = JobLimits{}
		if input.Body.Schedule == nil {
			d.schedule = ""
		}
	}
	replace(&d.limits, input.Body.Limits)
}

func (d *definition) checkTimes(found *problems) {
	const runAt, limits = "runAt", "limits"
	hasLimits := d.limits.EndsAt != nil || d.limits.MostRuns != nil
	switch {
	case d.kind != kindAgentPrompt && d.runAt != nil:
		found.add(runAt, "this kind of job does not use it")
	case d.kind != kindAgentPrompt && hasLimits:
		found.add(limits, "this kind of job does not use it")
	case d.runAt != nil && d.schedule != "":
		found.add(runAt, "expected either a schedule or one time")
	case d.runAt != nil && hasLimits:
		found.add(limits, "a prompt that is sent one time needs no limits")
	}
}

func (d *definition) checkPrompt(found *problems) {
	const agent = "parameters.agent"
	given := d.parameters
	found.add("parameters.message", refuseUnused(given.Message))
	found.add("parameters.since", refuseUnused(given.Since))
	found.add("parameters.url", refuseUnused(given.URL))
	if given.Agent == nil {
		found.add(agent, "expected a prompt")
		return
	}
	if d.enabled {
		found.add(agent+".text", refuseBlank(given.Agent.Text))
	}
	if given.Agent.SessionID != "" && given.Agent.isForNew() {
		found.add(agent+".sessionId", "expected either a session or what a new one needs")
	}
}

func (p AgentPrompt) isForNew() bool {
	return p.PlanFirst || p.NodeID+p.Provider+p.Directory+p.Model+p.Effort+p.ApprovalPolicy+p.WorktreeFrom != ""
}

func (p AgentPrompt) withDefaults() *AgentPrompt {
	if p.WhenAway == "" {
		p.WhenAway = whenAwayWait
	}
	if p.WaitHours == 0 {
		p.WaitHours = defaultWaitHours
	}
	return &p
}

func (s *Service) planned(ctx context.Context, wanted *definition, now time.Time) (planned, error) {
	if wanted.kind == kindCommand {
		return s.plannedCommand(ctx, wanted, now)
	}
	if wanted.kind != kindAgentPrompt {
		return planned{}, nil
	}
	plan, err := s.plannedPrompt(ctx, wanted, now)
	if err != nil {
		return planned{}, err
	}
	return plan, s.dependencies.Prompts.NeedPhoneToSchedule(ctx, promptOf(*wanted, uuid.UUID{}, plan.maker))
}

func (s *Service) plannedPrompt(ctx context.Context, wanted *definition, now time.Time) (planned, error) {
	maker, found := identity.FromContext(ctx)
	if !found {
		return planned{}, errors.New("nobody is known who makes this job")
	}
	plan := planned{maker: maker}
	wanted.parameters.Agent = wanted.parameters.Agent.withDefaults()
	checked, err := s.dependencies.Prompts.CheckPrompt(ctx, promptOf(*wanted, uuid.UUID{}, maker))
	if refused, ok := errors.AsType[*core.RefusedPromptError](err); ok {
		var found problems
		found.add("parameters.agent."+refused.Field, refused.Reason)
		return planned{}, found.result()
	}
	if err != nil {
		return planned{}, fmt.Errorf("check a prompt for an agent: %w", err)
	}
	wanted.parameters.Agent.ApprovalPolicy = checked.ApprovalPolicy
	if wanted.name == "" {
		wanted.name = shortName(checked.About)
	}
	if !wanted.enabled {
		return plan, nil
	}
	plan.dueAt, err = wanted.nextDue(now)
	if err != nil {
		return planned{}, err
	}
	return plan, nil
}

func (d *definition) keepsPolicyOf(current store.Job) error {
	before, err := parametersOf(current)
	if err != nil || before.Agent == nil {
		return err
	}
	if agent := d.parameters.Agent; agent.SessionID == "" {
		agent.ApprovalPolicy = cmp.Or(agent.ApprovalPolicy, before.Agent.ApprovalPolicy)
	}
	return nil
}

func (s *Service) plannedAgain(ctx context.Context, wanted *definition, current store.Job, input *UpdateJobInput, now time.Time) (planned, error) {
	if wanted.kind == kindCommand {
		return s.plannedCommandAgain(ctx, wanted, current, input, now)
	}
	if wanted.kind != kindAgentPrompt {
		return planned{maker: makerOf(current)}, nil
	}
	if err := wanted.keepsPolicyOf(current); err != nil {
		return planned{}, err
	}
	plan, err := s.plannedPrompt(ctx, wanted, now)
	if err != nil {
		return plan, err
	}
	if input.Body.Parameters != nil {
		before, err := parametersOf(current)
		if err != nil {
			return plan, err
		}
		if before.Agent == nil || *before.Agent != *wanted.parameters.Agent {
			if err := s.dependencies.Prompts.NeedPhoneToSchedule(ctx, promptOf(*wanted, uuid.UUID{}, plan.maker)); err != nil {
				return plan, err
			}
		}
	}
	plan.beginsAnew = wanted.enabled && !current.Enabled
	if most := wanted.limits.MostRuns; most != nil && !plan.beginsAnew && current.RunsMade >= *most {
		var found problems
		found.add("limits.mostRuns", wording.Say("it ran %s already", times(current.RunsMade)).String())
		return plan, found.result()
	}
	body := input.Body
	if current.Enabled == wanted.enabled && body.Schedule == nil && body.RunAt == nil && body.TimeZone == nil && body.Limits == nil {
		plan.dueAt = current.DueAt
	}
	return plan, nil
}

func (d *definition) nextDue(now time.Time) (*time.Time, error) {
	var found problems
	next := d.next(now)
	switch {
	case d.runAt != nil && d.runAt.Before(now.Add(-time.Minute)):
		found.add("runAt", "expected a time that is not over yet")
	case next == nil:
		found.add("limits.endsAt", "the schedule ends before its first time")
	}
	return next, found.result()
}

func (d *definition) next(after time.Time) *time.Time {
	if d.runAt != nil {
		return d.runAt
	}
	schedule, err := cron.Parse(d.schedule)
	if err != nil {
		return nil
	}
	location, err := loadZone(d.timeZone)
	if err != nil {
		return nil
	}
	next := schedule.Next(after, location).UTC()
	if d.limits.EndsAt != nil && next.After(*d.limits.EndsAt) {
		return nil
	}
	return &next
}

func promptOf(wanted definition, runID uuid.UUID, maker identity.Caller) core.ScheduledPrompt {
	agent := wanted.parameters.Agent
	return core.ScheduledPrompt{
		RunID: runID, Maker: maker, Text: agent.Text, Title: wanted.name, SessionID: agent.SessionID,
		NodeID: agent.NodeID, Provider: agent.Provider, Directory: agent.Directory, Model: agent.Model, Effort: agent.Effort,
		ApprovalPolicy: agent.ApprovalPolicy, WorktreeFrom: agent.WorktreeFrom, PlanFirst: agent.PlanFirst,
	}
}

func makerOf(job store.Job) identity.Caller {
	return identity.Caller{DeviceID: job.CreatedBy, Login: job.Login, Tags: job.Tags}
}

func shortName(about string) string {
	return shorten.To(strings.TrimSpace(printable(about)), nameLimit)
}

func (s *Service) recordPrompt(ctx context.Context, row store.Job) {
	if row.Kind != kindAgentPrompt {
		return
	}
	if err := s.dependencies.Audit.Record(ctx, promptAction, row.ID.String(), core.Succeeded); err != nil {
		s.dependencies.Logger.Error("record a schedule for an agent", "job", row.ID, "error", err)
	}
	wanted, err := definitionOf(row)
	if err != nil || wanted.parameters.Agent == nil {
		s.dependencies.Logger.Error("note a schedule for an agent", "job", row.ID, "error", err)
		return
	}
	s.dependencies.Prompts.NotePlanned(ctx, promptOf(wanted, uuid.UUID{}, makerOf(row)))
}
