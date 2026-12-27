package agents

import (
	"context"
	"net/http"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

var wakeQuestion = nodelink.AgentCrewQuestion{Title: "Wake a device", Text: `device: attic "Ada’s attic" (linux)`}

type fakeDeviceTools struct {
	mutex sync.Mutex
	asked []core.DeviceAsk
}

func (d *fakeDeviceTools) Use(_ context.Context, asked core.DeviceAsk) (core.DeviceAnswer, error) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	d.asked = append(d.asked, asked)
	switch {
	case asked.Tool == nodelink.DeviceList:
		return core.DeviceAnswer{Text: "The devices"}, nil
	case asked.Tool == nodelink.DeviceSend:
		return core.DeviceAnswer{Recipient: &nodelink.AgentRecipient{ID: "phone", Name: "phone"}}, nil
	case asked.Approved != nil && *asked.Approved == wakeQuestion:
		return core.DeviceAnswer{Text: "attic is on now."}, nil
	default:
		return core.DeviceAnswer{Question: &wakeQuestion}, nil
	}
}

func newDeviceBench(t *testing.T, also ...map[string]any) (*crewBench, *fakeDeviceTools) {
	t.Helper()
	b := newCrewBench(t, also...)
	tools := &fakeDeviceTools{}
	b.service.UseDeviceTools(tools)
	return b, tools
}

func (b *crewBench) wakeWith(session AgentSession, approvalID string) nodelink.AgentCrewAnswer {
	b.t.Helper()
	var answer nodelink.AgentCrewAnswer
	asked := nodelink.AgentCrewAsk{SessionID: session.ID, Run: b.runOf(session.ID), Tool: nodelink.DeviceWake, Arguments: []byte(`{"device":"attic"}`), ApprovalID: approvalID}
	if err := b.link(b.t.Context(), workshop, nodelink.MethodAgentCrew, asked, &answer); err != nil {
		b.t.Fatal(err)
	}
	return answer
}

func (b *crewBench) answered(session AgentSession, question nodelink.AgentCrewQuestion, decision string) string {
	b.t.Helper()
	asked := b.askFor(nodelink.AgentApproval{
		ID: uuid.Must(uuid.NewV7()).String(), SessionID: session.ID, Run: b.runOf(session.ID), Tool: question.Title, Summary: question.Text, AnswerSeconds: 600,
	})
	coretest.WantStatus(b.t, b.decide(b.phone, asked.id, decision, ""), http.StatusOK)
	until.Received(b.t, asked.result)
	return asked.id
}

func TestDevicesAreOfferedToSessionsThatMayDoMoreThanRead(t *testing.T) {
	t.Parallel()
	b, tools := newDeviceBench(t)
	reads := b.startAt(workshop, "/work/other", map[string]any{"approvalPolicy": "read_only"})
	b.startAt(workshop, "/work/other", map[string]any{"approvalPolicy": "auto"})
	if started := b.node.started; started[0].Devices || started[1].Devices || !started[2].Devices {
		t.Fatalf("who begins with the devices: %t, %t, %t", started[0].Devices, started[1].Devices, started[2].Devices)
	}
	if answer := b.use(workshop, reads, nodelink.DeviceList, struct{}{}); !answer.Failed || len(tools.asked) != 0 {
		t.Fatalf("a session that only reads got %+v", answer)
	}
	b.manage(nodelink.DeviceList, struct{}{}, "The devices")
	if asked := tools.asked[0]; asked.NodeID != workshop || asked.Approved != nil || asked.Asker.Login != coretest.Caller.Login {
		t.Fatalf("asked %+v", asked)
	}
}

func TestAnUnapprovedPlanOnlySeesTheDevices(t *testing.T) {
	t.Parallel()
	b, _ := newDeviceBench(t, map[string]any{"planFirst": true})
	b.manage(nodelink.DeviceList, struct{}{}, "The devices")
	b.refused(nodelink.DeviceWake, nodelink.DeviceWakeAsk{Device: "attic"}, "has not approved your plan")
}

func TestOnlyTheRightYesCounts(t *testing.T) {
	t.Parallel()
	b, _ := newDeviceBench(t)
	other := b.startAt(workshop, "/work/other", map[string]any{"approvalPolicy": "ask"})
	b.deliver(other.ID, state(1, 1, stateWorking))
	if answer := b.wakeWith(b.manager, ""); answer.Question == nil || *answer.Question != wakeQuestion {
		t.Fatalf("without a yes: %+v", answer)
	}
	elsewhere := nodelink.AgentCrewQuestion{Title: wakeQuestion.Title, Text: "device: desk (linux)"}
	for name, approvalID := range map[string]string{
		"an unknown request":       uuid.NewString(),
		"a no":                     b.answered(b.manager, wakeQuestion, "deny"),
		"a yes for another":        b.answered(b.manager, elsewhere, "allow"),
		"a yes of another session": b.answered(other, wakeQuestion, "allow"),
	} {
		if answer := b.wakeWith(b.manager, approvalID); answer.Question == nil {
			t.Errorf("%s was enough: %+v", name, answer)
		}
	}
	if answer := b.wakeWith(b.manager, b.answered(b.manager, wakeQuestion, "allow")); answer.Failed || answer.Text != "attic is on now." {
		t.Fatalf("after the yes: %+v", answer)
	}
}
