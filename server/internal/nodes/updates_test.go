package nodes

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/nodes/store"
)

const hubRelease = "2026-12-24-bbbbbbbbbbbb"

func newReleaseHarness(t *testing.T) *harness {
	t.Helper()
	h := newTrustHarness(t)
	h.fixture.Releases.Version = hubRelease
	return h
}

func (n *testNode) greetAs(version string, update *nodelink.Update) nodelink.Welcome {
	n.h.t.Helper()
	var welcome nodelink.Welcome
	if err := n.peer.Call(n.h.t.Context(), nodelink.MethodHello, nodelink.Hello{Version: version, Update: update}, &welcome); err != nil {
		n.h.t.Fatal(err)
	}
	return welcome
}

func (n *testNode) reports(state nodelink.UpdateState, reason string) error {
	return n.peer.Call(n.h.t.Context(), nodelink.MethodUpdate, nodelink.Update{State: state, Reason: reason}, nil)
}

func (h *harness) wantUpdate(caller identity.Caller, state, reason string) {
	h.t.Helper()
	if update := h.node(caller).Update; update == nil || update.State != state || !strings.Contains(update.Reason, reason) {
		h.t.Fatalf("the update of %s is %+v, want %s because of %q", caller.DeviceName, update, state, reason)
	}
}

func (h *harness) follow(caller identity.Caller, nodeID, content string, want int) {
	h.t.Helper()
	if status, detail := h.askWith(caller, http.MethodPut, nodeID+"/updates", content); status != want {
		h.t.Fatalf("PUT /nodes/%s/updates by %s = %d %q, want %d", nodeID, caller.DeviceName, status, detail, want)
	}
}

func TestANodeLearnsTheReleaseAndTheListShowsHowItFollows(t *testing.T) {
	t.Parallel()
	h := newReleaseHarness(t)
	node := h.dial(laptop)
	if err := node.reports(nodelink.UpdateWaiting, ""); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Fatalf("an update before a hello = %v", err)
	}
	if welcome := node.greetAs("1.2.3", &nodelink.Update{State: nodelink.UpdateNone}); welcome.Release == nil || *welcome.Release != (nodelink.HubRelease{Version: hubRelease}) {
		t.Fatalf("the node hears %+v", welcome.Release)
	}
	h.wantUpdate(laptop, updateWaiting, "")

	for _, step := range []struct {
		state          nodelink.UpdateState
		reason         string
		want, wantText string
	}{
		{nodelink.UpdateWaiting, "a terminal\nis open", updateWaiting, "a terminal is open"},
		{nodelink.UpdateRunning, "it downloads", updateRunning, "it downloads"},
		{nodelink.UpdateRunning, "", updateRunning, ""},
		{nodelink.UpdateFailed, "panic: " + strings.Repeat("ө", 1000), updateFailed, "panic: ө"},
		{nodelink.UpdateImpossible, "no key", updateManual, "no key"},
		{nodelink.UpdateOff, "", updateOff, ""},
	} {
		before := len(h.fixture.Events.Published())
		if err := node.reports(step.state, step.reason); err != nil {
			t.Fatal(err)
		}
		h.wantUpdate(laptop, step.want, step.wantText)
		if published := h.fixture.Events.Published()[before:]; !slices.Equal(published, []events.Type{events.NodeUpdated}) {
			t.Fatalf("published %v", published)
		}
	}
	if err := node.reports("exploding", ""); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Fatalf("a state that nobody knows = %v", err)
	}
	node.unlink()
	h.dial(laptop).greetAs(hubRelease, &nodelink.Update{State: nodelink.UpdateNone})
	h.wantUpdate(laptop, updateCurrent, "")
}

func TestAHubWithoutProgramsHasNothingToFollow(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	if welcome := h.dial(laptop).greetAs("1.2.3", nil); welcome.Release != nil {
		t.Fatalf("the node hears %+v", welcome.Release)
	}
	if update := h.node(laptop).Update; update != nil {
		t.Fatalf("the update is %+v", update)
	}
}

func TestAComputerCanBeToldNotToFollow(t *testing.T) {
	t.Parallel()
	h := newReleaseHarness(t)
	told := make(chan nodelink.HubRelease, 4)
	answer := map[string]nodelink.Handler{nodelink.MethodRelease: func(_ context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
		var release nodelink.HubRelease
		err := json.Unmarshal(body, &release)
		told <- release
		return struct{}{}, err
	}}
	node := h.dialWith(laptop, answer)
	node.greetAs("1.2.3", &nodelink.Update{State: nodelink.UpdateNone})

	h.follow(runner, laptop.DeviceID, `{"automatic":false}`, http.StatusForbidden)
	h.follow(phone, laptop.DeviceID, `{}`, http.StatusUnprocessableEntity)
	h.follow(phone, server.DeviceID, `{"automatic":false}`, http.StatusNotFound)
	h.follow(phone, laptop.DeviceID, `{"automatic":false}`, http.StatusNoContent)
	if heard := until.Received(t, told); heard != (nodelink.HubRelease{Version: hubRelease, Hold: true}) {
		t.Fatalf("the node hears %+v", heard)
	}
	h.wantUpdate(laptop, updateOff, "")
	if automatic := h.node(laptop).Update.Automatic; automatic == nil || *automatic {
		t.Fatal("the switch is still on")
	}
	node.unlink()
	h.restart()
	node = h.dialWith(laptop, answer)
	if welcome := node.greetAs("1.2.3", &nodelink.Update{State: nodelink.UpdateNone}); !welcome.Release.Hold {
		t.Fatal("the choice is lost after a restart")
	}

	h.follow(phone, laptop.DeviceID, `{"automatic":true}`, http.StatusNoContent)
	if heard := until.Received(t, told); heard != (nodelink.HubRelease{Version: hubRelease, Retry: true}) {
		t.Fatalf("the node hears %+v", heard)
	}
	h.wantUpdate(laptop, updateWaiting, "")
	var outcomes []core.Outcome
	for _, entry := range h.fixture.Audit.Entries() {
		if entry.Action == updatesAction {
			outcomes = append(outcomes, entry.Outcome)
		}
	}
	if !slices.Equal(outcomes, []core.Outcome{core.Refused, core.Refused, core.Succeeded, core.Succeeded}) {
		t.Fatalf("audit = %+v", h.fixture.Audit.Entries())
	}
}

func TestAnOlderNodeKeepsItsLinkWhenItIsTold(t *testing.T) {
	t.Parallel()
	h := newReleaseHarness(t)
	h.dial(laptop).greetAs("1.2.3", nil)
	h.follow(phone, laptop.DeviceID, `{"automatic":false}`, http.StatusNoContent)
	if !h.node(laptop).Connected {
		t.Fatal("the link was closed")
	}
	h.wantUpdate(laptop, updateManual, "too old to update itself")
}

func TestARemovedComputerFollowsAgain(t *testing.T) {
	t.Parallel()
	h := newReleaseHarness(t)
	node := h.dial(laptop)
	node.greetAs("1.2.3", &nodelink.Update{State: nodelink.UpdateNone})
	h.follow(phone, laptop.DeviceID, `{"automatic":false}`, http.StatusNoContent)
	node.unlink()
	until.True(h.t, "the laptop is removed", func() bool {
		status, _ := h.ask(phone, http.MethodDelete, laptop.DeviceID)
		return status == http.StatusNoContent
	})
	if welcome := h.dial(laptop).greetAs("1.2.3", &nodelink.Update{State: nodelink.UpdateNone}); welcome.Release.Hold {
		t.Fatal("a computer that was added again is held back")
	}
}

func TestWhatTheListSaysAboutAnUpdate(t *testing.T) {
	t.Parallel()
	now := time.Now()
	justNow, longAgo := now.Add(-time.Minute), now.Add(-time.Hour)
	for name, test := range map[string]struct {
		row       store.Node
		isLinked  bool
		want      string
		canChoose bool
	}{
		"an old node, same version":       {store.Node{Version: hubRelease}, true, updateCurrent, false},
		"an old node, another version":    {store.Node{Version: "1"}, true, updateManual, false},
		"the desktop app, same version":   {store.Node{Version: hubRelease, UpdateState: "impossible"}, true, updateCurrent, false},
		"the desktop app, another":        {store.Node{Version: "1", UpdateState: "impossible"}, true, updateManual, false},
		"switched off there":              {store.Node{Version: hubRelease, UpdateState: "off"}, true, updateOff, false},
		"held here":                       {store.Node{Version: "1", UpdateState: "none", UpdatesHeld: true}, true, updateOff, true},
		"held here, same version":         {store.Node{Version: hubRelease, UpdateState: "none", UpdatesHeld: true}, true, updateCurrent, true},
		"held here after a failure":       {store.Node{Version: "1", UpdateState: "failed", UpdatesHeld: true, DisconnectedAt: &longAgo}, false, updateOff, true},
		"off since before the release":    {store.Node{Version: "1", UpdateState: "none", DisconnectedAt: &longAgo}, false, updateWaiting, true},
		"the new program is on trial":     {store.Node{Version: hubRelease, UpdateState: "updating"}, true, updateRunning, true},
		"between both programs":           {store.Node{Version: "1", UpdateState: "updating", DisconnectedAt: &justNow}, false, updateRunning, true},
		"switched off during the update":  {store.Node{Version: "1", UpdateState: "updating", DisconnectedAt: &longAgo}, false, updateWaiting, true},
		"a failure, and then the release": {store.Node{Version: hubRelease, UpdateState: "failed"}, true, updateCurrent, true},
	} {
		update := updateOf(test.row, hubRelease, test.isLinked, now)
		if update.State != test.want || (update.Automatic != nil) != test.canChoose {
			t.Errorf("%s: %+v, want %s", name, update, test.want)
		}
	}
	if update := updateOf(store.Node{Version: "1"}, "", true, now); update != nil {
		t.Errorf("a hub without programs says %+v", update)
	}
}

var _ core.Releases = (*coretest.Releases)(nil)
