package jobs

import (
	"context"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/jobs/store"
	"github.com/xicko/tsynapse/server/internal/shorten"
	"github.com/xicko/tsynapse/server/internal/wording"
)

type ending struct {
	job        store.Job
	over       string
	runsMade   int32
	failures   int32
	parameters []byte
	tells      wording.Text
}

func endingOf(job store.Job, trigger string, progress core.PromptProgress) (ending, error) {
	ended := ending{job: job, over: job.Over, runsMade: job.RunsMade, failures: job.FailuresInRow, parameters: job.Parameters}
	if progress.Gone && job.Over == "" {
		ended.over = overGone
		ended.tells = wording.Say("Its session was deleted, so no prompt is sent any more")
		return ended, nil
	}
	if trigger != triggerSchedule && job.RunAt == nil {
		return ended, nil
	}
	if job.RunAt != nil && progress.Sent {
		parameters, err := withoutText(job)
		if err != nil {
			return ended, err
		}
		ended.parameters = parameters
	}
	switch progress.State {
	case core.PromptFinished:
		ended.runsMade++
		ended.failures = 0
	case core.PromptFailed:
		ended.runsMade++
		ended.failures++
	default:
	}
	if job.Over == "" && (job.Enabled || job.RunAt != nil && progress.Sent) {
		ended.decide(progress)
	}
	return ended, nil
}

func (e *ending) decide(progress core.PromptProgress) {
	switch {
	case e.job.RunAt != nil && e.job.DueAt == nil:
		e.over = overDone
		if !progress.Sent {
			e.tells = wording.Say("The prompt was not sent, because %s", progress.Reason)
		}
	case e.failures >= failuresInRow:
		e.over = overFailures
		e.tells = wording.Say("It does not run any more, because %d runs in a row failed", failuresInRow)
	case e.job.MostRuns != nil && e.runsMade >= *e.job.MostRuns:
		e.over = overRuns
		e.tells = wording.Say("It does not run any more, because it ran %s", times(e.runsMade))
	case e.job.DueAt == nil:
		e.over = overEnded
		e.tells = wording.Say("It does not run any more, because its next time is after its end. It ran %s", times(e.runsMade))
	}
}

func times(count int32) wording.Text {
	return wording.Counted(count, wording.Say("once"), wording.Say("%d times", count))
}

func (s *Service) tellOver(ctx context.Context, ended ending) {
	s.push(ctx, ended.job, uuid.Nil, ended.tells.Changed(func(_ wording.Language, told string) string { return shorten.Printable(told, messageLimit) }), "")
}
