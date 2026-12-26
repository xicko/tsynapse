//go:build darwin || linux

package agent

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var wakeQuestion = nodelink.AgentCrewQuestion{Title: "Wake a device", Text: "device: attic (linux)"}

func (b *bench) startWithDevices(provider, policy, prompt string) string {
	b.t.Helper()
	request := b.request(provider, b.computer.Folder("app"), prompt)
	request.Crew, request.Devices, request.ApprovalPolicy = nodelink.CrewNone, true, policy
	return b.start(request)
}

func TestTheDevicesAreOffered(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	for _, provider := range []string{"claude", "codex"} {
		b.waitForText(b.startWithDevices(provider, policyAsk, "crew"), "You can see list_devices send_file wake_device")
		b.waitForText(b.startWithDevices(provider, policyReadOnly, "crew"), "no tools")
	}
}

func TestReadingNotificationsComesAndGoesWhileTheAgentRuns(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	for _, provider := range []string{"claude", "codex"} {
		request := b.request(provider, b.computer.Folder("app"), "crew")
		request.Crew, request.Notifications = nodelink.CrewNone, true
		sessionID := b.start(request)
		b.waitForText(sessionID, "With read_notifications you read_notifications")
		b.waitForState(sessionID, stateIdle)
		if err := b.call(nodelink.MethodAgentCrewRole, nodelink.AgentCrewRole{SessionID: sessionID, Run: 1, Role: nodelink.CrewNone}, nil); err != nil {
			t.Fatal(err)
		}
		if err := b.call(nodelink.MethodAgentSend, nodelink.AgentSend{SessionID: sessionID, Run: 1, Text: "crew"}, nil); err != nil {
			t.Fatal(err)
		}
		b.waitForText(sessionID, "With read_notifications you")
	}
}

func TestTheOwnerIsAskedBeforeADeviceIsUsed(t *testing.T) {
	t.Parallel()
	for provider, policy := range map[string]string{"claude": policyAuto, "codex": policyAsk} {
		for _, isAllowed := range []bool{true, false} {
			b := startBench(t, nil)
			b.hub.set(func() {
				b.hub.answer = func(nodelink.AgentApproval) (nodelink.AgentDecision, error) {
					return nodelink.AgentDecision{Allowed: isAllowed, Reason: "it is night"}, nil
				}
				b.hub.crew = func(_ context.Context, ask nodelink.AgentCrewAsk) (nodelink.AgentCrewAnswer, error) {
					if ask.ApprovalID == "" {
						return nodelink.AgentCrewAnswer{Question: &wakeQuestion}, nil
					}
					return nodelink.AgentCrewAnswer{Text: "woken with " + ask.ApprovalID}, nil
				}
			})
			sessionID := b.startWithDevices(provider, policy, `crew wake_device {"device":"attic"}`)
			b.waitForState(sessionID, stateIdle)
			asked := b.hub.requests()
			if len(asked) != 1 || asked[0].Tool != wakeQuestion.Title || asked[0].Summary != wakeQuestion.Text || asked[0].SessionID != sessionID || asked[0].Repeatable {
				t.Fatalf("%s: the owner was asked %+v", provider, asked)
			}
			if isAllowed {
				b.waitForText(sessionID, "answered: woken with "+asked[0].ID)
			} else {
				b.waitForText(sessionID, "failed: This request was denied: it is night")
			}
		}
	}
}

func TestAYesThatNoLongerFitsIsNotAskedAgain(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	calls := atomic.Int64{}
	b.hub.set(func() {
		b.hub.answer = func(nodelink.AgentApproval) (nodelink.AgentDecision, error) {
			return nodelink.AgentDecision{Allowed: true}, nil
		}
		b.hub.crew = func(context.Context, nodelink.AgentCrewAsk) (nodelink.AgentCrewAnswer, error) {
			calls.Add(1)
			return nodelink.AgentCrewAnswer{Question: &wakeQuestion}, nil
		}
	})
	b.waitForText(b.startWithDevices("claude", policyAsk, `crew wake_device {"device":"attic"}`), "failed: "+errAskedInVain.Error())
	if len(b.hub.requests()) != 1 || calls.Load() != 2 {
		t.Fatalf("the owner was asked %d times, and the hub %d times", len(b.hub.requests()), calls.Load())
	}
}

func TestAnAgentWaitsAsLongAsTheOwnerMayTake(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	for provider, limit := range map[string]string{"claude": `"timeout":87000000`, "codex": "tool_timeout_sec=87000"} {
		sessionID := b.startWithDevices(provider, policyAsk, "arguments")
		b.waitFor(sessionID, "the limit of a tool", func(event nodelink.AgentEvent) bool { return strings.Contains(event.Text, limit) })
	}
}
