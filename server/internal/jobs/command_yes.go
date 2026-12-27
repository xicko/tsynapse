package jobs

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/jobs/store"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	allowAction  = "job.command.allow"
	changeAction = "job.command.change"
)

var (
	errWaitsForYes = errors.New("this command waits until a phone or tablet allows it")
	errAsksFirst   = errors.New("this command asks first, so press it in the app")
	errChanged     = huma.Error409Conflict("the job was changed since it was read, look at it again")
	errNeedsNoYes  = huma.Error409Conflict("only a command needs a yes")
)

func yesKey(jobID uuid.UUID) string {
	return "job-yes:" + jobID.String()
}

func (s *Service) UseGivers(givers core.Givers) {
	s.givers = givers
}

func refusalOf(job store.Job, why cause) error {
	if job.Kind != kindCommand {
		return nil
	}
	if job.AllowedAt == nil {
		return errWaitsForYes
	}
	wanted, err := parametersOf(job)
	if err != nil {
		return err
	}
	if why.trigger != triggerSchedule && why.trigger != triggerReturn && !why.confirmed && wanted.Command != nil && wanted.Command.AsksFirst {
		return errAsksFirst
	}
	return nil
}

func (s *Service) plannedCommand(ctx context.Context, wanted *definition, now time.Time) (planned, error) {
	caller, err := personOf(ctx)
	if err != nil {
		return planned{}, err
	}
	if err := s.checkComputer(ctx, wanted.parameters.Command.NodeID); err != nil {
		return planned{}, err
	}
	refusal, err := s.givers.WhyNotGiver(ctx, caller)
	if err != nil {
		return planned{}, fmt.Errorf("find out who may allow a command: %w", err)
	}
	plan := planned{maker: caller}
	if refusal == "" {
		plan.allowedAt, plan.allowedBy = &now, core.CallerName(ctx, s.dependencies.Devices, caller)
	}
	return plan, nil
}

func (s *Service) plannedCommandAgain(ctx context.Context, wanted *definition, current store.Job, input *UpdateJobInput, now time.Time) (planned, error) {
	if !onlyPauses(input) {
		plan, err := s.plannedCommand(ctx, wanted, now)
		if waits := current.AllowedAt == nil; waits && input.Body.Parameters == nil {
			plan.allowedAt, plan.allowedBy = nil, ""
		}
		return plan, err
	}
	if _, err := personOf(ctx); err != nil {
		return planned{}, err
	}
	return planned{maker: makerOf(current), allowedAt: current.AllowedAt, allowedBy: current.AllowedBy}, nil
}

func onlyPauses(input *UpdateJobInput) bool {
	body := input.Body
	return body.Enabled != nil && !*body.Enabled && body.Name == nil && body.Schedule == nil && body.TimeZone == nil && body.Parameters == nil
}

func (s *Service) settleYes(ctx context.Context, job store.Job, before *time.Time) {
	if job.Kind != kindCommand {
		return
	}
	if job.AllowedAt != nil {
		s.dependencies.Push.Withdraw(yesKey(job.ID))
		if before == nil || !before.Equal(*job.AllowedAt) {
			s.noteCommand(ctx, allowAction, job.ID)
		}
		return
	}
	s.noteCommand(ctx, changeAction, job.ID)
	caller, _ := identity.FromContext(ctx)
	err := s.dependencies.Push.Send(ctx, core.Message{
		Title:           wording.AsIs(job.Name),
		Body:            wording.Say("%s made or changed this command. It runs after you allow it.", core.CallerName(ctx, s.dependencies.Devices, caller)),
		Category:        core.CategoryJobs,
		Key:             yesKey(job.ID),
		Urgent:          true,
		OnlyPushed:      true,
		ExcludeDeviceID: caller.DeviceID,
		ExpiresAt:       s.dependencies.Now().Add(usefulFor[kindCommand]),
		Data:            map[string]string{"jobId": job.ID.String()},
	})
	if err != nil {
		s.dependencies.Logger.Error("ask for the yes to a command", "job", job.ID, "error", err)
	}
}

func (s *Service) noteCommand(ctx context.Context, action string, jobID uuid.UUID) {
	if err := s.dependencies.Audit.Record(ctx, action, jobID.String(), core.Succeeded); err != nil {
		s.dependencies.Logger.Error("record a command", "job", jobID, "action", action, "error", err)
	}
}

func (s *Service) allow(ctx context.Context, input *AllowJobInput) (*core.Output[Job], error) {
	caller, err := personOf(ctx)
	if err != nil {
		return nil, err
	}
	jobID, err := parseID(input.JobID)
	if err != nil {
		return nil, err
	}
	refusal, err := s.givers.WhyNotGiver(ctx, caller)
	if err != nil {
		return nil, fmt.Errorf("find out who may allow a command: %w", err)
	}
	if refusal != "" {
		return nil, huma.Error403Forbidden(refusal)
	}
	allowedBy := core.CallerName(ctx, s.dependencies.Devices, caller)
	var row, before store.Job
	err = pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		queries := s.queries.WithTx(transaction)
		if before, err = queries.GetJobForUpdate(ctx, jobID); err != nil {
			return missing(err)
		}
		switch {
		case before.Kind != kindCommand:
			return errNeedsNoYes
		case !before.UpdatedAt.Equal(input.Body.UpdatedAt):
			return errChanged
		case before.AllowedAt != nil:
			row = before
			return nil
		}
		row, err = queries.AllowJob(ctx, store.AllowJobParams{
			ID: jobID, At: s.dependencies.Now(), AllowedBy: allowedBy, CreatedBy: caller.DeviceID, Login: caller.Login,
		})
		return err
	})
	if err != nil {
		return nil, storeProblem("allow a command", err)
	}
	s.settleYes(ctx, row, before.AllowedAt)
	s.announceChange(jobID)
	return s.answer(ctx, row)
}
