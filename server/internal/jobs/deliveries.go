package jobs

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/jobs/store"
)

const (
	longestUseful = 24 * time.Hour
	partSeparator = "/"
)

func referenceTo(jobID, runID uuid.UUID) string {
	if runID == uuid.Nil {
		return ""
	}
	return jobID.String() + partSeparator + runID.String()
}

func (s *Service) NoteDeliveries(ctx context.Context, reference string, deliveries []core.Delivery) {
	job, run, _ := strings.Cut(reference, partSeparator)
	jobID, err := uuid.Parse(job)
	if err == nil {
		err = s.noteDeliveries(ctx, jobID, run, deliveries)
	}
	if err != nil {
		s.dependencies.Logger.Warn("a job run does not say where its message went", "run", reference, "error", err)
	}
}

func (s *Service) noteDeliveries(ctx context.Context, jobID uuid.UUID, run string, deliveries []core.Delivery) error {
	runID, err := uuid.Parse(run)
	if err != nil {
		return fmt.Errorf("read which run it is: %w", err)
	}
	states := map[string]string{}
	isNews := len(deliveries) == 0
	for _, one := range deliveries {
		states[one.Provider+partSeparator+one.DeviceID] = one.State
		isNews = isNews || one.State != core.DeliveryWaiting
	}
	encoded, err := json.Marshal(states)
	if err != nil {
		return fmt.Errorf("write where the message of a job went: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, storeTimeout)
	defer cancel()
	noted, err := s.queries.NoteRunDeliveries(ctx, store.NoteRunDeliveriesParams{JobID: jobID, ID: runID, Deliveries: encoded})
	if err != nil {
		return fmt.Errorf("store where the message of a job went: %w", err)
	}
	if noted > 0 && isNews {
		s.publish(jobID)
	}
	return nil
}

func (s *Service) deliveryOf(run store.JobRun) *RunDelivery {
	if run.Deliveries == nil {
		return nil
	}
	var states map[string]string
	if err := json.Unmarshal(run.Deliveries, &states); err != nil {
		s.dependencies.Logger.Warn("read where the message of a job went", "run", run.ID, "error", err)
		return nil
	}
	isOver := s.dependencies.Now().Sub(run.StartedAt) > longestUseful
	targets := make([]DeliveryTarget, 0, len(states))
	for to, state := range states {
		provider, deviceID, _ := strings.Cut(to, partSeparator)
		if state == core.DeliveryWaiting && isOver {
			state = core.DeliveryDropped
		}
		targets = append(targets, DeliveryTarget{Provider: provider, DeviceID: deviceID, State: state})
	}
	slices.SortFunc(targets, func(one, other DeliveryTarget) int {
		return cmp.Or(strings.Compare(one.DeviceID, other.DeviceID), strings.Compare(one.Provider, other.Provider))
	})
	return &RunDelivery{Targets: targets}
}
