package node

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"sync"
	"testing"
	"testing/synctest"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type fakeUpkeep struct {
	mutex   sync.Mutex
	now     nodelink.Update
	changes chan struct{}
	heard   []nodelink.HubRelease
	ended   int
}

func (u *fakeUpkeep) Update() nodelink.Update {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	return u.now
}

func (u *fakeUpkeep) Changes() <-chan struct{} { return u.changes }

func (u *fakeUpkeep) Linked(release nodelink.HubRelease) { u.Told(release) }

func (u *fakeUpkeep) Told(release nodelink.HubRelease) {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	u.heard = append(u.heard, release)
}

func (u *fakeUpkeep) Unlinked() {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	u.ended++
}

func (u *fakeUpkeep) become(now nodelink.Update) {
	u.mutex.Lock()
	u.now = now
	u.mutex.Unlock()
	u.changes <- struct{}{}
}

type updateHub struct {
	mutex   sync.Mutex
	updates []nodelink.Update
	failure error
}

func (h *updateHub) Call(_ context.Context, _ string, parameters, _ any) error {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.updates = append(h.updates, parameters.(nodelink.Update))
	return h.failure
}

func (h *updateHub) fail(failure error) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.failure = failure
}

func (h *updateHub) wants(t *testing.T, want ...nodelink.Update) {
	t.Helper()
	h.mutex.Lock()
	defer h.mutex.Unlock()
	if !slices.Equal(h.updates, want) {
		t.Fatalf("the hub heard %+v, want %+v", h.updates, want)
	}
}

func TestTheHubHearsHowTheUpdateGoes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		none, waiting, running := nodelink.Update{State: nodelink.UpdateNone}, nodelink.Update{State: nodelink.UpdateWaiting, Reason: "a terminal is open"}, nodelink.Update{State: nodelink.UpdateRunning}
		upkeep := &fakeUpkeep{now: none, changes: make(chan struct{}, 1)}
		hub := &updateHub{}
		reports := &updateReports{upkeep: upkeep, hub: hub, greeted: make(chan struct{}), logger: slog.New(slog.DiscardHandler)}
		ended := make(chan error, 1)
		go func() { ended <- reports.keep(t.Context()) }()
		if first := reports.first(); first == nil || *first != none {
			t.Fatalf("the greeting says %+v", first)
		}
		upkeep.become(waiting)
		synctest.Wait()
		hub.wants(t)

		told := nodelink.HubRelease{Version: "2.0.0"}
		reports.begin(nodelink.Welcome{Release: &told})
		synctest.Wait()
		hub.wants(t, waiting)
		if !slices.Equal(upkeep.heard, []nodelink.HubRelease{told}) {
			t.Fatalf("the node heard %+v", upkeep.heard)
		}

		hub.fail(errors.New("busy"))
		upkeep.become(running)
		synctest.Wait()
		hub.wants(t, waiting, running)
		hub.fail(nil)
		pass(announceAgain)
		hub.wants(t, waiting, running, running)
		pass(announceAgain)
		hub.wants(t, waiting, running, running)

		hub.fail(nodelink.Errorf(nodelink.CodeUnknownMethod, "an older hub"))
		upkeep.become(none)
		if err := <-ended; err != nil {
			t.Fatalf("an older hub ends the link: %v", err)
		}
	})
}

func TestAHubThatSaysNothingAboutItsReleaseIsAnOldOne(t *testing.T) {
	t.Parallel()
	upkeep := &fakeUpkeep{changes: make(chan struct{}, 1)}
	reports := &updateReports{upkeep: upkeep, greeted: make(chan struct{})}
	reports.begin(nodelink.Welcome{})
	reports.end()
	if !slices.Equal(upkeep.heard, []nodelink.HubRelease{{}}) || upkeep.ended != 1 {
		t.Fatalf("the node heard %+v and %d ends", upkeep.heard, upkeep.ended)
	}
}

func TestTheHubTellsItsReleaseAgain(t *testing.T) {
	t.Parallel()
	upkeep := &fakeUpkeep{changes: make(chan struct{}, 1)}
	made := &Node{}
	if _, err := made.releaseChanged(t.Context(), json.RawMessage(`{}`), nil); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
		t.Fatalf("a node that nobody accompanies answers %v", err)
	}
	made.Accompany(upkeep)
	if _, err := made.releaseChanged(t.Context(), json.RawMessage(`{"version":1}`), nil); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Fatalf("a release that is none gets %v", err)
	}
	if _, err := made.releaseChanged(t.Context(), json.RawMessage(`{"version":"2.0.0","hold":true,"later":1}`), nil); err != nil {
		t.Fatal(err)
	}
	if want := (nodelink.HubRelease{Version: "2.0.0", Hold: true}); !slices.Equal(upkeep.heard, []nodelink.HubRelease{want}) {
		t.Fatalf("the node heard %+v", upkeep.heard)
	}
}

type heldExecutor struct {
	fakeExecutor
	entered chan struct{}
	leave   chan struct{}
	reason  string
	goesOn  bool
}

func (e *heldExecutor) Holds() string { return e.reason }

func (e *heldExecutor) Handlers(Caller) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{"terminal.do": func(ctx context.Context, _ json.RawMessage, _ *nodelink.Stream) (any, error) {
		if e.goesOn {
			LetRest(ctx)
			LetRest(ctx)
		}
		e.entered <- struct{}{}
		<-e.leave
		return "done", nil
	}}
}

func (e *heldExecutor) Work(by Asker) []Work {
	if e.reason == "" {
		return nil
	}
	return []Work{{What: e.reason, Own: by.InTerminal}}
}

func TestANodeRestsForAnInstallationAndWakesWithoutIt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		held := &heldExecutor{fakeExecutor: fakeExecutor{capability: nodelink.CapabilityTerminal}, entered: make(chan struct{}, 1), leave: make(chan struct{}, 1), reason: "a terminal is open"}
		made, err := New(t.Context(), config.Node{HubURL: "http://hub.test", Capabilities: []string{"terminal"}}, []Executor{held}, slog.New(slog.DiscardHandler))
		if err != nil {
			t.Fatal(err)
		}
		made.begin()
		synctest.Wait()
		handle := made.handlers(nil)["terminal.do"]
		wantResting := func(want bool) {
			t.Helper()
			held.leave <- struct{}{}
			_, err := handle(t.Context(), nil, nil)
			if nodelink.HasCode(err, nodelink.CodeUnavailable) != want {
				t.Fatalf("the node answers %v", err)
			}
			if want {
				<-held.leave
			} else {
				<-held.entered
			}
		}
		connected, leave := context.WithCancel(t.Context())
		if work := made.RestWhile(connected, Asker{}); !slices.Equal(work, []Work{{What: held.reason}}) {
			t.Fatalf("the node said %+v", work)
		}
		wantResting(false)
		if work := made.RestWhile(connected, Asker{InTerminal: true}); len(work) != 0 {
			t.Fatalf("its own terminal holds an installation up: %+v", work)
		}
		wantResting(true)
		leave()
		synctest.Wait()
		wantResting(false)

		held.reason = ""
		if obstacle := made.Rest(); obstacle != "" {
			t.Fatalf("Rest() = %q", obstacle)
		}
		connected, leave = context.WithCancel(t.Context())
		if work := made.RestWhile(connected, Asker{}); len(work) != 0 {
			t.Fatalf("the node said %+v", work)
		}
		leave()
		synctest.Wait()
		wantResting(true)
	})
}

func TestANodeRestsWhileSomethingRunsThatGoesOnWithoutIt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		held := &heldExecutor{fakeExecutor: fakeExecutor{capability: nodelink.CapabilityTerminal}, goesOn: true, entered: make(chan struct{}), leave: make(chan struct{})}
		made, err := New(t.Context(), config.Node{HubURL: "http://hub.test", Capabilities: []string{"terminal"}}, []Executor{held}, slog.New(slog.DiscardHandler))
		if err != nil {
			t.Fatal(err)
		}
		made.begin()
		synctest.Wait()
		handle := made.handlers(nil)["terminal.do"]
		answered := make(chan error, 2)
		begin := func() {
			go func() {
				_, err := handle(t.Context(), nil, nil)
				answered <- err
			}()
			<-held.entered
		}
		begin()
		held.goesOn = false
		begin()
		if obstacle := made.Rest(); obstacle == "" {
			t.Fatal("the node rests during a request that needs it")
		}
		held.goesOn = true
		held.leave <- struct{}{}
		held.leave <- struct{}{}
		for range 2 {
			if err := <-answered; err != nil {
				t.Fatal(err)
			}
		}
		begin()
		if obstacle := made.Rest(); obstacle != "" {
			t.Fatalf("Rest() = %q", obstacle)
		}
		held.leave <- struct{}{}
		if err := <-answered; err != nil {
			t.Fatal(err)
		}
	})
}

func TestANodeRestsOnlyWhenNothingRuns(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		held := &heldExecutor{fakeExecutor: fakeExecutor{capability: nodelink.CapabilityTerminal}, entered: make(chan struct{}), leave: make(chan struct{})}
		made, err := New(t.Context(), config.Node{HubURL: "http://hub.test", Capabilities: []string{"terminal"}}, []Executor{held}, slog.New(slog.DiscardHandler))
		if err != nil {
			t.Fatal(err)
		}
		made.begin()
		synctest.Wait()
		held.reason = "a terminal is open"
		if could, does := made.CouldRest(), made.Rest(); could != held.reason || does != held.reason {
			t.Fatalf("CouldRest() = %q, Rest() = %q", could, does)
		}
		held.reason = ""

		handle := made.handlers(nil)["terminal.do"]
		answered := make(chan error, 1)
		go func() {
			_, err := handle(t.Context(), nil, nil)
			answered <- err
		}()
		<-held.entered
		if could, does := made.CouldRest(), made.Rest(); could == "" || does != could {
			t.Fatalf("during a request of the hub CouldRest() = %q, Rest() = %q", could, does)
		}
		held.leave <- struct{}{}
		if err := <-answered; err != nil {
			t.Fatal(err)
		}
		if obstacle := made.CouldRest(); obstacle != "" {
			t.Fatalf("CouldRest() = %q", obstacle)
		}
		go func() { <-held.entered; held.leave <- struct{}{} }()
		if _, err := handle(t.Context(), nil, nil); err != nil {
			t.Fatalf("the question alone made it refuse work: %v", err)
		}
		if obstacle := made.Rest(); obstacle != "" {
			t.Fatalf("Rest() = %q", obstacle)
		}
		if _, err := handle(t.Context(), nil, nil); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
			t.Fatalf("a node that rests answers %v", err)
		}
	})
}
