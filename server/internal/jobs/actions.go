package jobs

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/jobs/store"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const pushCategory = "jobs"

var usefulFor = map[string]time.Duration{
	kindReminder:    12 * time.Hour,
	kindDayCount:    12 * time.Hour,
	kindHealthCheck: 24 * time.Hour,
	kindAgentPrompt: 24 * time.Hour,
	kindCommand:     12 * time.Hour,
}

const unsentMessage = "the push message could not be sent"

var readFromTheList = []string{kindReminder, kindDayCount, kindHealthCheck}

type outcome struct {
	failed  bool
	message string
	healthy *bool
	command *commandEnd
	waits   bool
	away    bool
}

func (s *Service) perform(ctx context.Context, job store.Job, run store.JobRun, why cause) outcome {
	parameters, err := parametersOf(job)
	if err != nil {
		s.dependencies.Logger.Error("run a job", "job", job.ID, "error", err)
		return outcome{failed: true, message: "the parameters could not be read"}
	}
	switch job.Kind {
	case kindReminder:
		return s.push(ctx, job, run.ID, wording.AsIs(parameters.Message), "")
	case kindDayCount:
		return s.countDays(ctx, job, run.ID, parameters)
	case kindHealthCheck:
		return s.checkHealth(ctx, job, run.ID, parameters.URL)
	case kindCommand:
		return s.runCommand(ctx, job, run, parameters.Command, why)
	default:
		return outcome{failed: true, message: "this kind of job is not known"}
	}
}

func endKey(jobID uuid.UUID) string {
	return "job:" + jobID.String()
}

func (s *Service) push(ctx context.Context, job store.Job, runID uuid.UUID, body wording.Text, message string) outcome {
	sending, cancel := context.WithTimeout(ctx, pushTimeout)
	defer cancel()
	err := s.dependencies.Push.Send(sending, core.Message{
		Title:      wording.AsIs(job.Name),
		Body:       body,
		Category:   pushCategory,
		Key:        endKey(job.ID),
		Reference:  referenceTo(job.ID, runID),
		Urgent:     true,
		ExpiresAt:  s.dependencies.Now().Add(usefulFor[job.Kind]),
		Data:       map[string]string{"jobId": job.ID.String()},
		OnlyPushed: !slices.Contains(readFromTheList, job.Kind),
	})
	if err == nil {
		return outcome{message: message}
	}
	if ctx.Err() != nil {
		return outcome{failed: true, message: stoppedMessage}
	}
	s.dependencies.Logger.Error("send a job message", "job", job.ID, "error", err)
	return outcome{failed: true, message: unsentMessage}
}

func (s *Service) countDays(ctx context.Context, job store.Job, runID uuid.UUID, parameters JobParameters) outcome {
	location, err := loadZone(job.TimeZone)
	if err != nil {
		return outcome{failed: true, message: err.Error()}
	}
	days, err := daysSince(parameters.Since, s.dependencies.Now().In(location))
	if err != nil {
		return outcome{failed: true, message: err.Error()}
	}
	text := dayCountText(days, parameters)
	return s.push(ctx, job, runID, text, text.String())
}

func dayCountText(days int, parameters JobParameters) wording.Text {
	if parameters.Message != "" {
		return wording.AsIs(fmt.Sprintf("%d %s", days, parameters.Message))
	}
	return wording.Counted(days, wording.Say("1 day since %s", parameters.Since), wording.Say("%d days since %s", days, parameters.Since))
}

func (s *Service) checkHealth(ctx context.Context, job store.Job, runID uuid.UUID, address string) outcome {
	found := s.probeInTurn(ctx, address)
	if ctx.Err() != nil {
		return outcome{failed: true, message: stoppedMessage}
	}
	result := outcome{failed: !found.healthy, message: found.message.String(), healthy: &found.healthy}
	if job.Healthy == nil || *job.Healthy == found.healthy {
		return result
	}
	text := wording.Say("Not healthy: %s", found.message)
	if found.healthy {
		text = wording.Say("Healthy again: %s", found.message)
	}
	if sent := s.push(ctx, job, runID, text, ""); sent.failed {
		return outcome{failed: true, message: found.message.String() + ", but " + sent.message}
	}
	return result
}

func (s *Service) probeInTurn(ctx context.Context, address string) health {
	select {
	case s.checking <- struct{}{}:
	case <-ctx.Done():
		return health{}
	}
	defer func() { <-s.checking }()
	return s.probe(ctx, address)
}
