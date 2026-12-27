package jobs

import (
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/jobs/store"
)

func (s *Service) TellMoments(tell core.TellMoment) {
	s.tell = tell
}

func (s *Service) tellEnd(jobID uuid.UUID, failed, isNews bool) {
	kind := core.MomentJobDone
	if failed {
		kind = core.MomentJobFailed
	}
	s.tell(core.Moment{Kind: kind, JobID: jobID.String(), IsNoNews: !isNews})
}

func (o outcome) isNews(job store.Job) bool {
	return o.healthy == nil || job.Healthy != nil && *job.Healthy != *o.healthy
}
