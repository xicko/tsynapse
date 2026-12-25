package actions

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

const reportID = "0197f0a0-0000-7000-8000-000000000001"

type doer struct {
	did []string
	err error
}

func (d *doer) Wake(_ context.Context, deviceID string) error {
	d.did = append(d.did, "wake "+deviceID)
	return d.err
}

func (d *doer) Startable(_ context.Context, jobID uuid.UUID) (core.ActionTarget, error) {
	if jobID.String() != reportID {
		return core.ActionTarget{}, core.ErrNotFound
	}
	return core.ActionTarget{Name: "Report", StartsAgent: true}, nil
}

func (d *doer) Start(_ context.Context, jobID uuid.UUID) error {
	d.did = append(d.did, "start "+jobID.String())
	return d.err
}

func newService() (*Service, *doer) {
	devices := &coretest.Devices{Items: []core.Device{{ID: "n1", Name: "desk.example.ts.net"}}}
	hands := &doer{}
	return New(devices, hands, hands), hands
}

func TestActionsAreDone(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		action core.Action
		target core.ActionTarget
		done   string
		did    string
	}{
		{core.Action{Kind: core.ActionWake, DeviceID: "n1"}, core.ActionTarget{Name: "desk"}, "Waking desk", "wake n1"},
		{core.Action{Kind: core.ActionRunJob, JobID: reportID}, core.ActionTarget{Name: "Report", StartsAgent: true}, "Started Report", "start " + reportID},
	} {
		service, hands := newService()
		if target, err := service.Target(t.Context(), test.action); err != nil || target != test.target {
			t.Errorf("Target(%v) = %+v, %v", test.action, target, err)
		}
		if len(hands.did) != 0 {
			t.Errorf("looking at %v did %q", test.action, hands.did)
		}
		if done, err := service.Run(t.Context(), test.action); err != nil || done != test.done || !slices.Equal(hands.did, []string{test.did}) {
			t.Errorf("Run(%v) = %q, %v and did %q", test.action, done, err, hands.did)
		}
		hands.err = errors.New("no")
		if _, err := service.Run(t.Context(), test.action); !errors.Is(err, hands.err) {
			t.Errorf("Run(%v) hid the failure: %v", test.action, err)
		}
	}
}

func TestWrongActionsAreNotDone(t *testing.T) {
	t.Parallel()
	service, hands := newService()
	for _, action := range []core.Action{
		{},
		{Kind: "explode", DeviceID: "n1"},
		{Kind: core.ActionWake},
		{Kind: core.ActionWake, DeviceID: "n1", JobID: reportID},
		{Kind: core.ActionRunJob},
		{Kind: core.ActionRunJob, JobID: reportID, DeviceID: "n1"},
	} {
		_, err := service.Run(t.Context(), action)
		var status huma.StatusError
		if !errors.As(err, &status) || status.GetStatus() != http.StatusUnprocessableEntity {
			t.Errorf("Run(%v) = %v", action, err)
		}
	}
	for _, action := range []core.Action{
		{Kind: core.ActionWake, DeviceID: "n2"},
		{Kind: core.ActionRunJob, JobID: uuid.NewString()},
	} {
		if _, err := service.Run(t.Context(), action); !errors.Is(err, core.ErrNotFound) {
			t.Errorf("Run(%v) = %v", action, err)
		}
	}
	if len(hands.did) != 0 {
		t.Fatalf("did %q", hands.did)
	}
}
