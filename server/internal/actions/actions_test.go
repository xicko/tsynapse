package actions

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	reportID = "0197f0a0-0000-7000-8000-000000000001"
	because  = "\n\nA rule of the owner asks this, because the disk is full. Nobody may be there to answer at once."
)

type doer struct {
	did     []string
	worksOn string
	err     error
}

func (d *doer) Wakeable(context.Context, string) error {
	return d.err
}

func (d *doer) Wake(_ context.Context, deviceID string) error {
	d.did = append(d.did, "wake "+deviceID)
	return d.err
}

func (d *doer) Startable(_ context.Context, jobID uuid.UUID) (core.ActionTarget, error) {
	if jobID.String() != reportID {
		return core.ActionTarget{}, core.ErrNotFound
	}
	return core.ActionTarget{Name: wording.AsIs("Report"), StartsAgent: true}, nil
}

func (d *doer) MayStart(context.Context, uuid.UUID) error {
	return d.err
}

func (d *doer) Start(_ context.Context, jobID uuid.UUID, source core.ActionSource) (string, error) {
	d.did = append(d.did, "start "+jobID.String()+" for "+source.Name.String())
	return d.worksOn, d.err
}

func (d *doer) Ringable(context.Context, string) error {
	return d.err
}

func (d *doer) Ring(_ context.Context, deviceID string, title wording.Text) error {
	d.did = append(d.did, "ring "+deviceID+" for "+title.String())
	return d.err
}

func (d *doer) PauseAgents(context.Context) error {
	d.did = append(d.did, "pause")
	return d.err
}

func (d *doer) ResumeAgents(context.Context) error {
	d.did = append(d.did, "resume")
	return d.err
}

func (d *doer) PageAt(address string) (string, error) {
	if !strings.HasPrefix(address, "https://") {
		return "", errors.New("not a page")
	}
	return address, nil
}

func (d *doer) TakesPages(context.Context, string) error {
	return d.err
}

func (d *doer) SendPage(_ context.Context, deviceID, page string, from wording.Text) error {
	d.did = append(d.did, "send "+page+" to "+deviceID+" from "+from.String())
	return d.err
}

func (d *doer) WhyNoAgent(context.Context, string) error {
	return d.err
}

func (d *doer) StartAgent(_ context.Context, task core.AgentTask) (wording.Text, error) {
	d.did = append(d.did, fmt.Sprintf("start %+v", task))
	return wording.AsIs("Codex on attic"), d.err
}

var source = core.ActionSource{Key: "tag:1", Name: wording.AsIs("Door"), Data: map[string]string{"ruleId": "1"}, DeviceID: "n5", Happened: "the disk is full"}

func newService() (*Service, *doer, *coretest.Fixture) {
	fixture := coretest.New(nil)
	fixture.Devices.Items = []core.Device{{ID: "n1", Name: "desk.example.ts.net"}}
	hands := &doer{}
	return New(fixture.Dependencies, Hands{Waker: hands, Jobs: hands, Ringer: hands, Pauser: hands, Pages: hands, Agents: hands}), hands, fixture
}

func TestActionsAreDone(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		action core.Action
		target string
		starts bool
		would  string
		done   string
		did    string
	}{
		{core.Action{Kind: core.ActionWake, DeviceID: "n1"}, "desk", false, "Wakes desk", "Waking desk", "wake n1"},
		{core.Action{Kind: core.ActionRunJob, JobID: reportID}, "Report", true, "Runs Report", "Started Report", "start " + reportID + " for Door"},
		{core.Action{Kind: core.ActionRing, DeviceID: "n1"}, "desk", false, "Rings desk", "Rang desk", "ring n1 for Door"},
		{core.Action{Kind: core.ActionSendPage, DeviceID: "n1", URL: "https://example.com/"}, "example.com to desk", false, "Sends example.com to desk", "Sent example.com to desk", "send https://example.com/ to n1 from Door"},
		{core.Action{Kind: core.ActionStartAgent, Task: "Look"}, "“Look”", true, "Asks an agent “Look”", "Asked Codex on attic", "start {Text:Look" + because + " Title:Look NodeID:n5 OnlyHere:false}"},
		{core.Action{Kind: core.ActionStartAgent, Task: "Look", DeviceID: "n1"}, "on desk “Look”", true, "Asks an agent on desk “Look”", "Asked Codex on attic", "start {Text:Look" + because + " Title:Look NodeID:n1 OnlyHere:true}"},
		{core.Action{Kind: core.ActionPauseAgents}, "all agents", false, "Pauses all agents", "Paused all agents", "pause"},
		{core.Action{Kind: core.ActionResumeAgents}, "all agents", true, "Lets all agents continue", "Let all agents continue", "resume"},
	} {
		service, hands, _ := newService()
		if target, err := service.Target(t.Context(), test.action); err != nil || target.Name.String() != test.target || target.StartsAgent != test.starts {
			t.Errorf("Target(%v) = %+v, %v", test.action, target, err)
		}
		if would, err := service.Preview(t.Context(), test.action); err != nil || would.String() != test.would {
			t.Errorf("Preview(%v) = %q, %v", test.action, would, err)
		}
		if len(hands.did) != 0 {
			t.Errorf("looking at %v did %q", test.action, hands.did)
		}
		if done, err := service.Run(t.Context(), source, test.action); err != nil || done.Said.String() != test.done || !slices.Equal(hands.did, []string{test.did}) {
			t.Errorf("Run(%v) = %+v, %v and did %q", test.action, done, err, hands.did)
		}
		hands.err = errors.New("no")
		if _, err := service.Run(t.Context(), source, test.action); !errors.Is(err, hands.err) {
			t.Errorf("Run(%v) hid the failure: %v", test.action, err)
		}
	}
}

func TestAnActionNamesWhatItCauses(t *testing.T) {
	t.Parallel()
	onOrOff := func(deviceID string) []string { return []string{"device-on " + deviceID, "device-off " + deviceID} }
	ends := []string{"job-done " + reportID, "job-failed " + reportID}
	for _, test := range []struct {
		action  core.Action
		worksOn string
		want    []string
	}{
		{core.Action{Kind: core.ActionWake, DeviceID: "n1"}, "", []string{"device-on n1"}},
		{core.Action{Kind: core.ActionRunJob, JobID: reportID}, "", ends},
		{core.Action{Kind: core.ActionRunJob, JobID: reportID}, "n1", slices.Concat(ends, onOrOff("n1"))},
		{core.Action{Kind: core.ActionMessage, Text: "Hello"}, "", []string{"message Door Hello, an echo"}},
		{core.Action{Kind: core.ActionSendPage, DeviceID: "n1", URL: "https://example.com/"}, "", []string{"message A page from Door https://example.com/, an echo", "message Door хуудас илгээлээ https://example.com/, an echo"}},
		{core.Action{Kind: core.ActionRing, DeviceID: "n1"}, "", nil},
		{core.Action{Kind: core.ActionPauseAgents}, "", nil},
	} {
		service, hands, _ := newService()
		hands.worksOn = test.worksOn
		done, err := service.Run(t.Context(), source, test.action)
		var got []string
		for _, effect := range done.Effects {
			told := strings.TrimSpace(string(effect.Moment.Kind) + " " + effect.Moment.DeviceID + effect.Moment.JobID + strings.Join(effect.Moment.Texts, " "))
			if effect.IsEcho {
				told += ", an echo"
			}
			outlastsJob := effect.JobID != "" && effect.Moment.DeviceID != ""
			if effect.For <= core.WakePatience || outlastsJob && effect.Afterwards <= core.WakePatience {
				t.Errorf("Run(%v) causes %s for %s and %s after its job", test.action, told, effect.For, effect.Afterwards)
			}
			got = append(got, told)
		}
		if err != nil || !slices.Equal(got, test.want) {
			t.Errorf("Run(%v) causes %q, %v, want %q", test.action, got, err, test.want)
		}
	}
}

func TestWrongActionsAreNotDone(t *testing.T) {
	t.Parallel()
	service, hands, fixture := newService()
	for _, action := range []core.Action{
		{},
		{Kind: "explode", DeviceID: "n1"},
		{Kind: core.ActionWake},
		{Kind: core.ActionWake, DeviceID: "n1", JobID: reportID},
		{Kind: core.ActionRunJob},
		{Kind: core.ActionRunJob, JobID: "report"},
		{Kind: core.ActionRunJob, JobID: reportID, DeviceID: "n1"},
		{Kind: core.ActionRing},
		{Kind: core.ActionRing, DeviceID: "n1", Text: "Hello"},
		{Kind: core.ActionPauseAgents, DeviceID: "n1"},
		{Kind: core.ActionSendPage, DeviceID: "n1"},
		{Kind: core.ActionSendPage, URL: "https://example.com"},
		{Kind: core.ActionSendPage, DeviceID: "n1", URL: "file:///etc/passwd"},
		{Kind: core.ActionSendPage, DeviceID: "n1", URL: "https://example.com", Text: "Look"},
		{Kind: core.ActionStartRules},
		{Kind: core.ActionStartAgent, DeviceID: "n1"},
		{Kind: core.ActionStartAgent, Task: "Look", URL: "https://example.com"},
		{Kind: core.ActionStartAgent, Task: strings.Repeat("a", longestTask+1)},
		{Kind: core.ActionMessage, Text: strings.Repeat("a", longestMessage+1)},
		{Kind: core.ActionMessage, Text: "  "},
		{Kind: core.ActionMessage, Text: "Hello", DeviceID: "n1"},
	} {
		_, err := service.Run(t.Context(), source, action)
		var status huma.StatusError
		if !errors.As(err, &status) || status.GetStatus() != http.StatusUnprocessableEntity {
			t.Errorf("Run(%v) = %v", action, err)
		}
	}
	for _, action := range []core.Action{
		{Kind: core.ActionWake, DeviceID: "n2"},
		{Kind: core.ActionRing, DeviceID: "n2"},
		{Kind: core.ActionStartAgent, Task: "Look", DeviceID: "n2"},
		{Kind: core.ActionSendPage, DeviceID: "n2", URL: "https://example.com"},
		{Kind: core.ActionRunJob, JobID: uuid.NewString()},
	} {
		if _, err := service.Run(t.Context(), source, action); !errors.Is(err, core.ErrNotFound) {
			t.Errorf("Run(%v) = %v", action, err)
		}
	}
	if len(hands.did) != 0 || len(fixture.Push.Sent()) != 0 {
		t.Fatalf("did %q and sent %v", hands.did, fixture.Push.Sent())
	}
}

func TestAMessageIsNamedAfterWhatSendsIt(t *testing.T) {
	t.Parallel()
	service, _, fixture := newService()
	action := core.Action{Kind: core.ActionMessage, Text: "The door is open"}
	if would, err := service.Preview(t.Context(), action); err != nil || would.String() != "Sends “The door is open”" || len(fixture.Push.Sent()) != 0 {
		t.Fatalf("Preview = %q, %v and sent %v", would, err, fixture.Push.Sent())
	}
	if done, err := service.Run(t.Context(), source, action); err != nil || done.Said.String() != "Sent a message" {
		t.Fatalf("Run = %+v, %v", done, err)
	}
	sent := fixture.Push.Sent()
	if len(sent) != 1 || sent[0].Title.String() != "Door" || sent[0].Body.String() != "The door is open" || sent[0].Key != "tag:1" || sent[0].Data["ruleId"] != "1" || sent[0].ExpiresAt.IsZero() {
		t.Fatalf("sent %+v", sent)
	}
}

func TestAPreviewSaysWhyAJobCannotStart(t *testing.T) {
	t.Parallel()
	service, hands, _ := newService()
	hands.err = errors.New("no")
	if would, err := service.Preview(t.Context(), core.Action{Kind: core.ActionRunJob, JobID: reportID}); would.String() != "Runs Report" || !errors.Is(err, hands.err) {
		t.Fatalf("Preview = %q, %v", would, err)
	}
}

func TestAPreviewSaysWhyAComputerCannotBeWoken(t *testing.T) {
	t.Parallel()
	service, hands, _ := newService()
	hands.err = errors.New("no")
	if would, err := service.Preview(t.Context(), core.Action{Kind: core.ActionWake, DeviceID: "n1"}); would.String() != "Wakes desk" || !errors.Is(err, hands.err) {
		t.Fatalf("Preview = %q, %v", would, err)
	}
}

func TestActionsAreToldInMongolian(t *testing.T) {
	t.Parallel()
	service, _, _ := newService()
	for _, test := range []struct {
		action              core.Action
		target, would, done string
	}{
		{core.Action{Kind: core.ActionWake, DeviceID: "n1"}, "desk", "desk-г асаана", "desk-г асааж байна"},
		{core.Action{Kind: core.ActionSendPage, DeviceID: "n1", URL: "https://example.com/"}, "desk руу example.com", "desk руу example.com-г илгээнэ", "desk руу example.com-г илгээсэн"},
		{core.Action{Kind: core.ActionStartAgent, Task: "Look", DeviceID: "n1"}, "desk дээр “Look”", "Агентаас асууна: desk дээр “Look”", "Агентаас асуусан: Codex on attic"},
		{core.Action{Kind: core.ActionPauseAgents}, "бүх агент", "Бүх агентыг түр зогсооно", "Бүх агентыг түр зогсоосон"},
	} {
		target, targetErr := service.Target(t.Context(), test.action)
		would, wouldErr := service.Preview(t.Context(), test.action)
		done, doneErr := service.Run(t.Context(), source, test.action)
		if err := errors.Join(targetErr, wouldErr, doneErr); err != nil {
			t.Fatal(err)
		}
		if got := []string{target.Name.In(wording.Mongolian), would.In(wording.Mongolian), done.Said.In(wording.Mongolian)}; !slices.Equal(got, []string{test.target, test.would, test.done}) {
			t.Errorf("%v is told as %q", test.action, got)
		}
	}
}
