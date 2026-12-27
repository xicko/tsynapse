package rules

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/until"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	deskID  = "desk"
	phoneID = "phone"
	jobID   = "0197f0a0-0000-7000-8000-000000000001"
	tagID   = "0197f0a0-0000-7000-8000-00000000000a"
)

var (
	wakeDesk  = core.Action{Kind: core.ActionWake, DeviceID: deskID}
	runReport = core.Action{Kind: core.ActionRunJob, JobID: jobID}
	sayUrgent = core.Action{Kind: core.ActionMessage, Text: "This is urgent"}

	comesHome = RuleTrigger{Kind: core.MomentHome, DeviceID: phoneID}
	deskOn    = RuleTrigger{Kind: core.MomentDeviceOn, DeviceID: deskID}
	deskOff   = RuleTrigger{Kind: core.MomentDeviceOff, DeviceID: deskID}
)

const (
	comingFor  = 4 * time.Minute
	workingFor = 24 * time.Hour
)

type actionsStandIn struct {
	names    map[core.Action]wording.Text
	worksOn  string
	ran      []core.Action
	callers  []string
	sources  []core.ActionSource
	failures map[core.Action]error
}

func (a *actionsStandIn) Target(_ context.Context, action core.Action) (core.ActionTarget, error) {
	name, found := a.names[action]
	if !found {
		return core.ActionTarget{}, core.ErrNotFound
	}
	return core.ActionTarget{Name: name, StartsAgent: action.Kind == core.ActionRunJob}, nil
}

func (a *actionsStandIn) Preview(ctx context.Context, action core.Action) (wording.Text, error) {
	target, err := a.Target(ctx, action)
	if err != nil {
		return wording.Text{}, err
	}
	return wording.Join([]wording.Text{wording.AsIs("Does"), target.Name}, " "), a.failures[action]
}

func (a *actionsStandIn) Run(ctx context.Context, source core.ActionSource, action core.Action) (core.Deed, error) {
	target, err := a.Target(ctx, action)
	if err != nil {
		return core.Deed{}, err
	}
	a.ran = append(a.ran, action)
	a.callers = append(a.callers, loginOf(ctx))
	a.sources = append(a.sources, source)
	return core.Deed{Said: wording.Join([]wording.Text{wording.AsIs("Did"), target.Name}, " "), Effects: a.effectsOf(source, action)}, a.failures[action]
}

func (a *actionsStandIn) effectsOf(source core.ActionSource, action core.Action) []core.Effect {
	switch action.Kind {
	case core.ActionWake:
		return []core.Effect{{Moment: core.Moment{Kind: core.MomentDeviceOn, DeviceID: action.DeviceID}, For: comingFor}}
	case core.ActionRunJob:
		effects := []core.Effect{
			{Moment: core.Moment{Kind: core.MomentJobDone, JobID: action.JobID}, For: workingFor, JobID: action.JobID},
			{Moment: core.Moment{Kind: core.MomentJobFailed, JobID: action.JobID}, For: workingFor, JobID: action.JobID},
		}
		if a.worksOn != "" {
			effects = append(effects, core.Effect{Moment: core.Moment{Kind: core.MomentDeviceOn, DeviceID: a.worksOn}, For: workingFor, JobID: action.JobID, Afterwards: comingFor})
		}
		return effects
	case core.ActionMessage, core.ActionSendPage:
		shown := core.Moment{Kind: core.MomentMessage, Texts: []string{source.Name + " " + action.Text + action.URL}}
		return []core.Effect{{Moment: shown, For: workingFor, IsEcho: true}}
	default:
		return nil
	}
}

type phonesStandIn struct {
	ownerLogin string
}

func (p *phonesStandIn) MayFollow(ctx context.Context, deviceID string) error {
	if deviceID != phoneID || loginOf(ctx) != p.ownerLogin {
		return huma.Error404NotFound("the device does not exist")
	}
	return nil
}

type tagNames map[string]string

func (n tagNames) NameOf(_ context.Context, id string) (string, error) {
	name, found := n[id]
	if !found {
		return "", core.ErrNotFound
	}
	return name, nil
}

func (n tagNames) Names(context.Context) ([]core.Named, error) {
	var names []core.Named
	for id, name := range n {
		names = append(names, core.Named{ID: id, Name: name})
	}
	return names, nil
}

type bench struct {
	*coretest.Fixture
	t       *testing.T
	actions *actionsStandIn
	phones  *phonesStandIn
	service *Service
	tags    tagNames
	api     humatest.TestAPI
	now     time.Time
}

func newBench(t *testing.T) *bench {
	t.Helper()
	made := &bench{Fixture: coretest.New(databasetest.New(t)), t: t, now: time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)}
	made.actions = &actionsStandIn{names: map[core.Action]wording.Text{wakeDesk: wording.AsIs("desk"), runReport: wording.AsIs("Report"), sayUrgent: wording.AsIs("a message")}, failures: map[core.Action]error{}}
	made.phones = &phonesStandIn{ownerLogin: coretest.Caller.Login}
	made.Devices.Items = []core.Device{{ID: deskID, Name: "desk.example.ts.net"}, {ID: phoneID, Name: "phone.example.ts.net"}}
	made.Dependencies.Now = func() time.Time { return made.now }
	made.Dependencies.Config = config.Hub{AllowedLogins: []string{coretest.Caller.Login}}
	made.service = New(made.Dependencies, made.phones, made.actions)
	made.tags = tagNames{tagID: "Door"}
	made.service.UseTags(made.tags)
	made.service.UseJobs(tagNames{jobID: "Report"})
	made.service.KnowProblems(map[string]wording.Text{"disk": wording.AsIs("The disk of a computer is full"), "heat": wording.Say("A computer is too hot")})
	made.api = made.serve(coretest.Caller)
	return made
}

func (b *bench) serve(caller identity.Caller) humatest.TestAPI {
	b.t.Helper()
	return coretest.Serve(b.t, b.service, caller)
}

func (b *bench) create(name string, trigger RuleTrigger, actions ...core.Action) Rule {
	b.t.Helper()
	response := b.api.Post("/rules", map[string]any{"name": name, "trigger": trigger, "actions": actions, "enabled": true})
	coretest.WantStatus(b.t, response.Code, http.StatusCreated)
	return coretest.Decode[Rule](b.t, response.Body.Bytes())
}

func (b *bench) change(rule Rule, change map[string]any) Rule {
	b.t.Helper()
	response := b.api.Patch("/rules/"+rule.ID, change)
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[Rule](b.t, response.Body.Bytes())
}

func (b *bench) happen(trigger RuleTrigger) {
	b.t.Helper()
	b.tell(core.Moment{Kind: trigger.Kind, DeviceID: trigger.DeviceID})
}

func (b *bench) arrive(appID, title, text string) {
	b.t.Helper()
	b.tell(core.Moment{Kind: core.MomentMessage, DeviceID: phoneID, AppID: appID, Texts: []string{title, text, ""}})
}

func (b *bench) tell(moment core.Moment) {
	b.t.Helper()
	b.service.Note(moment)
	b.service.react(b.t.Context(), until.Received(b.t, b.service.moments))
}

func (b *bench) try(rule Rule) RuleTrial {
	b.t.Helper()
	response := b.api.Post("/rules/" + rule.ID + "/trials")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[RuleTrial](b.t, response.Body.Bytes())
}

func (b *bench) read(rule Rule) Rule {
	b.t.Helper()
	response := b.api.Get("/rules/" + rule.ID)
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[Rule](b.t, response.Body.Bytes())
}

func (b *bench) wantRan(want ...core.Action) {
	b.t.Helper()
	if !slices.Equal(b.actions.ran, want) {
		b.t.Fatalf("ran %v, want %v", b.actions.ran, want)
	}
	b.actions.ran = nil
}

func (b *bench) wantRuns(rule Rule, want ...string) {
	b.t.Helper()
	response := b.api.Get("/rules/" + rule.ID + "/runs")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	var got []string
	for _, run := range coretest.Decode[core.Page[RuleRun]](b.t, response.Body.Bytes()).Items {
		got = append(got, run.State+": "+run.Message)
	}
	if !slices.Equal(got, want) {
		b.t.Fatalf("runs = %q, want %q", got, want)
	}
}
