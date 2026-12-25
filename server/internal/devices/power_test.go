package devices

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type powerBench struct {
	*bench
	mutex  sync.Mutex
	asked  []nodelink.PowerChange
	answer error
	linked bool
}

func (b *powerBench) take() []nodelink.PowerChange {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	taken := b.asked
	b.asked = nil
	return taken
}

func (b *powerBench) link(isLinked bool) {
	b.t.Helper()
	b.linked = isLinked
	delete(b.Nodes.Capable, nodelink.CapabilityPower)
	b.Nodes.Linked = nil
	if isLinked {
		b.Nodes.Linked = []string{laptopID, serverID}
		b.Nodes.Capable[nodelink.CapabilityPower] = []string{laptopID, serverID}
	}
}

func (b *powerBench) returns() {
	b.t.Helper()
	b.link(true)
	b.service.NodeChanged(b.t.Context(), serverID, []nodelink.Capability{nodelink.CapabilityPower})
}

func (b *powerBench) tell(method string, message any) error {
	b.t.Helper()
	body, err := json.Marshal(message)
	if err != nil {
		b.t.Fatal(err)
	}
	_, err = b.service.LinkHandlers(serverID)[method](b.t.Context(), body, nil)
	return err
}

func (b *powerBench) ask(status int, deviceID string, body map[string]any) {
	b.t.Helper()
	coretest.WantStatus(b.t, b.api.Post("/devices/"+deviceID+"/power", body).Code, status)
}

func (b *powerBench) change(status int, action string, options ...string) {
	b.t.Helper()
	body := map[string]any{"action": action}
	for _, option := range options {
		body[option] = true
	}
	b.ask(status, serverID, body)
}

func (b *powerBench) polls(times int, apart time.Duration) {
	b.t.Helper()
	for range times {
		b.clock.advance(apart)
		b.service.lookAtPower()
	}
}

func (b *powerBench) wantState(state powerState) PowerChange {
	b.t.Helper()
	found := b.device(serverID).PowerChange
	if found == nil || found.State != state {
		b.t.Fatalf("the change = %+v, want %s", found, state)
	}
	return *found
}

func (b *powerBench) wantNoState() {
	b.t.Helper()
	if found := b.device(serverID).PowerChange; found != nil {
		b.t.Fatalf("the change = %+v, want none", *found)
	}
}

func newPowerBench(t *testing.T) *powerBench {
	t.Helper()
	current := &powerBench{bench: newBench(t, phone(), server())}
	current.Nodes.Capable = map[nodelink.Capability][]string{nodelink.CapabilityWake: {laptopID}}
	current.link(true)
	current.Nodes.Handlers[nodelink.MethodPowerChange] = func(nodeID string, parameters any) (any, error) {
		current.mutex.Lock()
		defer current.mutex.Unlock()
		if nodeID != serverID && nodeID != laptopID {
			t.Errorf("asked %s", nodeID)
		}
		current.asked = append(current.asked, parameters.(nodelink.PowerChange))
		return nil, current.answer
	}
	if err := current.tell(nodelink.MethodPowerOffer, nodelink.PowerOffer{Actions: nodelink.PowerActions, Forces: true}); err != nil {
		t.Fatal(err)
	}
	current.events.take()
	return current
}

func TestAComputerSleepsAndComesBack(t *testing.T) {
	t.Parallel()
	bench := newPowerBench(t)
	started := bench.clock.read()
	bench.change(http.StatusAccepted, "sleep")
	bench.wantEvents(updated(serverID))
	if got := bench.wantState(powerLeaving); got.Action != nodelink.PowerSleep || got.Forced || !got.StartedAt.Equal(started) {
		t.Fatalf("the change = %+v", got)
	}
	if asked := bench.take(); !slices.Equal(asked, []nodelink.PowerChange{{Action: nodelink.PowerSleep}}) {
		t.Fatalf("asked %+v", asked)
	}

	bench.polls(3, powerCheckInterval)
	bench.wantState(powerLeaving)
	bench.link(false)
	bench.polls(1, powerCheckInterval)
	bench.wantState(powerLeaving)
	bench.wantEvents()
	bench.polls(1, powerCheckInterval)
	bench.wantEvents(updated(serverID))
	bench.wantState(powerGone)
	if device := bench.device(serverID); device.Online || device.Power != nil {
		t.Fatalf("a computer that sleeps = %+v", device)
	}
	if found, err := bench.service.Find(t.Context(), serverID); err != nil || found.Online {
		t.Fatalf("the other modules see %+v, %v", found, err)
	}

	bench.sync(phone(), offline(server()))
	bench.polls(3, time.Hour)
	bench.wantState(powerGone)
	bench.events.take()
	bench.returns()
	bench.wantEvents(updated(serverID))
	bench.wantNoState()
}

func TestTailscaleSaysThatAComputerIsBack(t *testing.T) {
	t.Parallel()
	bench := newPowerBench(t)
	bench.change(http.StatusAccepted, "restart")
	bench.link(false)
	bench.polls(2, powerCheckInterval)
	bench.sync(phone(), server())
	bench.wantState(powerGone)
	bench.sync(phone(), offline(server()))
	bench.wantState(powerGone)
	bench.sync(phone(), server())
	bench.wantNoState()
	if !bench.device(serverID).Online {
		t.Fatal("the computer is back, and the list still says that it is off")
	}
}

func TestARestartThatNeverComesBackEnds(t *testing.T) {
	t.Parallel()
	for action, ends := range map[string]bool{"restart": true, "sleep": false, "shut-down": false} {
		t.Run(action, func(t *testing.T) {
			t.Parallel()
			bench := newPowerBench(t)
			bench.leaves(action)
			bench.sync(phone(), offline(server()))
			bench.polls(1, powerTail-syncInterval-time.Second)
			bench.wantState(powerGone)
			bench.events.take()
			if bench.service.power.isOpen() != ends {
				t.Fatalf("the hub goes on looking: %t", !ends)
			}
			bench.polls(1, time.Second)
			if !ends {
				bench.wantState(powerGone)
				return
			}
			bench.wantNoState()
			bench.wantEvents(updated(serverID))
			if bench.service.power.isOpen() || bench.device(serverID).Online {
				t.Fatal("the restart is not over")
			}
		})
	}
}

func TestAComputerThatStaysOnIsSaidToBeOn(t *testing.T) {
	t.Parallel()
	bench := newPowerBench(t)
	bench.change(http.StatusAccepted, "shut-down")
	bench.polls(1, powerPatience-time.Second)
	bench.wantState(powerLeaving)
	bench.events.take()
	bench.polls(1, time.Second)
	bench.wantEvents(updated(serverID))
	bench.wantState(powerStayed)

	bench.change(http.StatusAccepted, "shut-down", "force")
	if got := bench.wantState(powerLeaving); !got.Forced {
		t.Fatalf("the change = %+v", got)
	}
	if asked := bench.take(); len(asked) != 2 || !asked[1].Force {
		t.Fatalf("asked %+v", asked)
	}
	bench.polls(1, powerPatience)
	bench.wantState(powerStayed)
	bench.link(false)
	bench.polls(2, powerCheckInterval)
	bench.wantState(powerGone)
}

func TestAMessageDoesNotStayForever(t *testing.T) {
	t.Parallel()
	bench := newPowerBench(t)
	bench.change(http.StatusAccepted, "sleep")
	bench.polls(2, powerShown/2)
	bench.wantNoState()

	for action, want := range map[string]powerState{"sleep": powerStayed, "restart": ""} {
		bench.link(true)
		bench.change(http.StatusAccepted, action)
		bench.link(false)
		bench.polls(2, powerCheckInterval)
		bench.wantState(powerGone)
		bench.polls(1, powerTail)
		if want == "" {
			bench.wantNoState()
		} else {
			bench.wantState(want)
		}
		if !bench.device(serverID).Online {
			t.Errorf("Tailscale still sees the computer after %s, and the list says that it is off", action)
		}
	}
}

func TestAComputerSaysWhyItCannot(t *testing.T) {
	t.Parallel()
	bench := newPowerBench(t)
	failed := nodelink.PowerFailed{Action: nodelink.PowerShutDown, Reason: strings.Repeat("ü", powerReasonLimit+1), Blocked: true}
	if err := bench.tell(nodelink.MethodPowerFailed, failed); err != nil {
		t.Fatal(err)
	}
	bench.wantNoState()
	bench.wantEvents()
	bench.change(http.StatusAccepted, "shut-down")
	bench.events.take()
	if err := bench.tell(nodelink.MethodPowerFailed, nodelink.PowerFailed{Action: nodelink.PowerSleep, Reason: "late"}); err != nil {
		t.Fatal(err)
	}
	bench.wantState(powerLeaving)
	if err := bench.tell(nodelink.MethodPowerFailed, failed); err != nil {
		t.Fatal(err)
	}
	bench.wantEvents(updated(serverID))
	if got := bench.wantState(powerFailed); !got.Blocked || got.Reason != strings.Repeat("ü", powerReasonLimit)+"…" {
		t.Fatalf("the change = %+v", got)
	}
	bench.change(http.StatusAccepted, "shut-down")
	bench.wantState(powerLeaving)
	for _, method := range []string{nodelink.MethodPowerFailed, nodelink.MethodPowerOffer} {
		if err := bench.tell(method, "nonsense"); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("%s with nonsense = %v", method, err)
		}
	}
}

func TestARepeatedRequestIsHarmless(t *testing.T) {
	t.Parallel()
	bench := newPowerBench(t)
	var group sync.WaitGroup
	for range 8 {
		group.Go(func() {
			if code := bench.api.Post("/devices/"+serverID+"/power", map[string]any{"action": "sleep"}).Code; code != http.StatusAccepted {
				t.Errorf("status = %d", code)
			}
		})
	}
	group.Wait()
	if asked := bench.take(); len(asked) != 1 {
		t.Fatalf("asked %d times", len(asked))
	}
	bench.link(false)
	bench.polls(2, powerCheckInterval)
	bench.change(http.StatusAccepted, "sleep")
	if asked := bench.take(); len(asked) != 0 {
		t.Fatalf("asked %+v although it sleeps", asked)
	}
}

func TestARefusalChangesNothing(t *testing.T) {
	t.Parallel()
	bench := newPowerBench(t)
	bench.change(http.StatusAccepted, "sleep")
	bench.polls(1, powerPatience)
	bench.events.take()
	bench.answer = nodelink.Errorf(nodelink.CodeUnavailable, "this computer already began another change of its power")
	bench.change(http.StatusServiceUnavailable, "restart")
	bench.wantEvents()
	if got := bench.wantState(powerStayed); got.Action != nodelink.PowerSleep {
		t.Fatalf("the change = %+v", got)
	}
	bench.answer = nodelink.ErrDisconnected
	bench.change(http.StatusServiceUnavailable, "lock")
	bench.answer = nodelink.Errorf(nodelink.CodeUnknownMethod, "an old node")
	bench.change(http.StatusServiceUnavailable, "lock")

	bench.take()
	bench.change(http.StatusUnprocessableEntity, "sleep", "force")
	bench.change(http.StatusUnprocessableEntity, "explode")
	bench.ask(http.StatusNotFound, "nobody", map[string]any{"action": "sleep"})
	if asked := bench.take(); len(asked) != 0 {
		t.Fatalf("asked %+v", asked)
	}
}

func TestALockLeavesNoState(t *testing.T) {
	t.Parallel()
	bench := newPowerBench(t)
	bench.change(http.StatusAccepted, "lock")
	bench.wantEvents()
	bench.wantNoState()
	if asked := bench.take(); !slices.Equal(asked, []nodelink.PowerChange{{Action: nodelink.PowerLock}}) {
		t.Fatalf("asked %+v", asked)
	}
}

func TestTheComputerOfTheHubAlwaysStaysOn(t *testing.T) {
	t.Parallel()
	bench := newPowerBench(t)
	if !bench.device(laptopID).HostsHub || bench.device(serverID).HostsHub {
		t.Fatal("the hub does not know on which computer it runs")
	}
	offer := json.RawMessage(`{"actions":["sleep","shut-down","restart","lock"],"forces":true}`)
	if _, err := bench.service.offerHandler(laptopID)(t.Context(), offer, nil); err != nil {
		t.Fatal(err)
	}
	if shown := bench.device(laptopID); shown.Power != nil || shown.WakeHelp != nil {
		t.Fatalf("the computer of the hub offers %+v and %+v", shown.Power, shown.WakeHelp)
	}
	for _, action := range nodelink.PowerActions {
		bench.ask(http.StatusConflict, laptopID, map[string]any{"action": action})
		bench.ask(http.StatusConflict, laptopID, map[string]any{"action": action, "includingHub": true})
	}
	for _, action := range []nodelink.PowerAction{nodelink.PowerShutDown, nodelink.PowerRestart} {
		bench.ask(http.StatusConflict, laptopID, map[string]any{"action": action, "force": true, "includingHub": true})
	}
	if asked := bench.take(); len(asked) != 0 {
		t.Fatalf("asked %+v", asked)
	}
	if answer := bench.api.Post("/devices/" + laptopID + "/wake"); answer.Code != http.StatusConflict {
		t.Fatalf("waking the computer of the hub answered %d", answer.Code)
	}
}

func TestWhoChangedThePowerIsRecorded(t *testing.T) {
	t.Parallel()
	bench := newPowerBench(t)
	bench.change(http.StatusAccepted, "shut-down")
	bench.change(http.StatusAccepted, "shut-down", "force")
	bench.answer = errors.New("broken")
	bench.change(http.StatusInternalServerError, "lock")
	bench.ask(http.StatusConflict, laptopID, map[string]any{"action": "sleep"})
	want := []coretest.AuditEntry{
		{Action: "device.power.shut-down", Target: serverID, Outcome: core.Succeeded},
		{Action: "device.power.shut-down.forced", Target: serverID, Outcome: core.Succeeded},
		{Action: "device.power.lock", Target: serverID, Outcome: core.Failed},
		{Action: "device.power.sleep", Target: laptopID, Outcome: core.Refused},
	}
	if got := bench.Audit.Entries(); !slices.Equal(got, want) {
		t.Fatalf("audit = %v, want %v", got, want)
	}
}

func TestADeviceSaysWhatCanBeDone(t *testing.T) {
	t.Parallel()
	bench := newPowerBench(t)
	offer := nodelink.PowerOffer{
		Actions: []nodelink.PowerAction{nodelink.PowerLock, "hibernate", nodelink.PowerSleep},
		Missing: []nodelink.MissingPower{{Action: nodelink.PowerRestart, Reason: "it asks first"}, {Action: "hibernate", Reason: "no"}},
	}
	if err := bench.tell(nodelink.MethodPowerOffer, offer); err != nil {
		t.Fatal(err)
	}
	bench.wantEvents(updated(serverID))
	found := bench.device(serverID).Power
	if found == nil || !slices.Equal(found.Actions, []nodelink.PowerAction{nodelink.PowerSleep, nodelink.PowerLock}) || found.Forces ||
		!slices.Equal(found.Missing, []MissingPower{{Action: nodelink.PowerRestart, Reason: "it asks first"}}) {
		t.Fatalf("power = %+v", found)
	}
	if bench.device(phoneID).Power != nil {
		t.Fatal("the phone offers something")
	}
	bench.service.NodeChanged(t.Context(), serverID, []nodelink.Capability{nodelink.CapabilityWake})
	bench.wantEvents(updated(serverID))
	if found := bench.device(serverID).Power; found != nil {
		t.Fatalf("after it was turned off, power = %+v", found)
	}
}

func TestWhetherAComputerCouldBeWoken(t *testing.T) {
	t.Parallel()
	bench := newPowerBench(t)
	want := func(expected WakeUp) {
		t.Helper()
		if got := bench.device(serverID).Power.WakeUp; got != expected {
			t.Errorf("wakeUp = %s, want %s", got, expected)
		}
	}
	want(wakeUpNoCard)
	bench.serverReports(cardOf("01", "Ethernet", nodelink.MediumWired))
	want(wakeUpUnsure)
	bench.reportNetworks(laptopID, homeNetwork(homeRouter))
	want(wakeUpLikely)
	bench.Nodes.Capable[nodelink.CapabilityWake] = []string{serverID}
	want(wakeUpNoNode)
	bench.Settings.Values.WakeEnabled = false
	want(wakeUpTurnedOff)
}

func TestAWakeWaitsForAComputerThatJustWentToSleep(t *testing.T) {
	t.Parallel()
	bench := newPowerBench(t)
	bench.bench.change(serverID, map[string]any{"macAddress": serverMAC})
	bench.Nodes.Handlers[nodelink.MethodWakeSend] = func(string, any) (any, error) { return nodelink.WakeSent{}, nil }
	bench.change(http.StatusAccepted, "sleep")
	bench.link(false)
	bench.polls(2, powerCheckInterval)
	bench.wake(http.StatusAccepted)
	bench.clock.advance(wakeCheckInterval)
	bench.follow(phone(), server())
	if got := bench.lastWake(); got.FinishedAt != nil {
		t.Fatalf("Tailscale is late, and the wake = %+v", got)
	}
	bench.follow(phone(), offline(server()))
	bench.follow(phone(), server())
	if got := bench.lastWake(); !got.CameOnline {
		t.Fatalf("the computer is back, and the wake = %+v", got)
	}
	bench.wantNoState()
}

func TestTheHubWatchesWhileAComputerLeaves(t *testing.T) {
	t.Parallel()
	bench := newPowerBench(t)
	bench.service.interval, bench.service.powerInterval = time.Hour, time.Millisecond
	bench.link(false)
	ctx, stop := context.WithCancel(t.Context())
	ended := make(chan error, 1)
	go func() { ended <- bench.service.Run(ctx) }()
	bench.change(http.StatusAccepted, "sleep")
	deadline := time.Now().Add(20 * time.Second)
	for bench.device(serverID).PowerChange.State != powerGone {
		if time.Now().After(deadline) {
			t.Fatal("nobody noticed that the computer has left")
		}
		time.Sleep(10 * time.Millisecond)
	}
	stop()
	if err := <-ended; err != nil {
		t.Fatal(err)
	}
}
