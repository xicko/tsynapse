package node

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var thisMachine = nodelink.Machine{Kind: nodelink.KindLaptop, Model: "Test Book", System: "Test OS 3"}

var errNoTool = errors.New("the tool is not installed")

type fakeExecutor struct {
	capability nodelink.Capability

	mutex    sync.Mutex
	obstacle error
	hangs    chan struct{}
	prepared int
	checked  int
	runs     int
	watched  int
	closed   int
}

func (e *fakeExecutor) Capability() nodelink.Capability { return e.capability }

func (e *fakeExecutor) become(obstacle error) {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	e.obstacle = obstacle
}

func (e *fakeExecutor) count(counter *int) int {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	return *counter
}

func (e *fakeExecutor) add(counter *int) error {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	*counter++
	return e.obstacle
}

func (e *fakeExecutor) Available(ctx context.Context) error {
	if e.hangs != nil {
		select {
		case <-e.hangs:
		case <-ctx.Done():
		}
	}
	return e.add(&e.prepared)
}

func (e *fakeExecutor) Check(context.Context) error { return e.add(&e.checked) }
func (e *fakeExecutor) Close()                      { _ = e.add(&e.closed) }

func (e *fakeExecutor) Watch(ctx context.Context) {
	_ = e.add(&e.watched)
	<-ctx.Done()
}

func (e *fakeExecutor) Run(ctx context.Context, _ Caller) error {
	_ = e.add(&e.runs)
	<-ctx.Done()
	return ctx.Err()
}

func (e *fakeExecutor) Handlers(Caller) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{string(e.capability) + ".do": func(context.Context, json.RawMessage, *nodelink.Stream) (any, error) {
		return "done", nil
	}}
}

type told struct {
	method  string
	offered nodelink.Offer
	machine *nodelink.Machine
}

type fakeHub struct {
	mutex  sync.Mutex
	told   []told
	answer func(method string) error
}

func (h *fakeHub) Call(_ context.Context, method string, parameters, _ any) error {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	heard := told{method: method}
	switch said := parameters.(type) {
	case nodelink.Hello:
		heard.offered = nodelink.Offer{Capabilities: said.Capabilities, Unavailable: said.Unavailable}
		heard.machine = said.Machine
	case nodelink.Offer:
		heard.offered = said
	}
	h.told = append(h.told, heard)
	if h.answer == nil {
		return nil
	}
	return h.answer(method)
}

func (h *fakeHub) heard() []told {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	return slices.Clone(h.told)
}

func (h *fakeHub) wantLast(t *testing.T, count int, method string, capabilities []nodelink.Capability, lacks ...nodelink.Unavailable) {
	t.Helper()
	heard := h.heard()
	if len(heard) != count {
		t.Fatalf("the hub heard %+v, want %d messages", heard, count)
	}
	last := heard[count-1]
	if last.method != method || !slices.Equal(last.offered.Capabilities, capabilities) || !slices.Equal(last.offered.Unavailable, lacks) {
		t.Fatalf("the hub heard %+v, want %s with %v and without %v", last, method, capabilities, lacks)
	}
}

type offerBench struct {
	node *Node
	hub  *fakeHub
	log  *bytes.Buffer
}

func follow(t *testing.T, hub *fakeHub, executors ...*fakeExecutor) offerBench {
	t.Helper()
	settings := config.Node{HubURL: "http://hub.test"}
	given := make([]Executor, 0, len(executors))
	for _, executor := range executors {
		settings.Capabilities = append(settings.Capabilities, string(executor.capability))
		given = append(given, executor)
	}
	log := &bytes.Buffer{}
	made, err := New(t.Context(), settings, given, slog.New(slog.NewTextHandler(log, nil)))
	if err != nil {
		t.Fatal(err)
	}
	made.about = func() nodelink.Machine { return thisMachine }
	for index, offer := range made.offers {
		go offer.follow(t.Context(), made.checks[index])
		go offer.watch(t.Context())
	}
	linked := &announcer{node: made, hub: hub, run: func(offer *offer) { go func() { _ = offer.executor.Run(t.Context(), hub) }() }}
	go func() { _ = linked.keep(t.Context()) }()
	synctest.Wait()
	return offerBench{node: made, hub: hub, log: log}
}

func pass(duration time.Duration) {
	time.Sleep(duration)
	synctest.Wait()
}

func lacks(capability nodelink.Capability, reason error) nodelink.Unavailable {
	return nodelink.Unavailable{Capability: capability, Reason: reason.Error()}
}

func offers(capabilities ...nodelink.Capability) []nodelink.Capability {
	return append([]nodelink.Capability{}, capabilities...)
}

func TestTheGreetingSaysWhatThisComputerIs(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		bench := follow(t, &fakeHub{})
		heard := bench.hub.heard()
		if len(heard) != 1 || heard[0].machine == nil || *heard[0].machine != thisMachine {
			t.Fatalf("the hub heard %+v", heard)
		}
	})
}

func TestWhatWasNotReadyAtTheStartComesWithoutANewLink(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		wake := &fakeExecutor{capability: nodelink.CapabilityWake}
		files := &fakeExecutor{capability: nodelink.CapabilityFiles, obstacle: errNoTool}
		b := follow(t, &fakeHub{}, wake, files)
		b.hub.wantLast(t, 1, nodelink.MethodHello, offers(nodelink.CapabilityWake), lacks(nodelink.CapabilityFiles, errNoTool))
		if files.count(&files.runs) != 0 || files.count(&files.watched) != 0 {
			t.Fatal("a capability that is off is running")
		}
		pass(time.Hour)
		b.hub.wantLast(t, 1, nodelink.MethodHello, offers(nodelink.CapabilityWake), lacks(nodelink.CapabilityFiles, errNoTool))
		if tries := files.count(&files.prepared); tries < 60 || tries > 70 {
			t.Fatalf("tried %d times in an hour, want about one a minute", tries)
		}
		if lines := strings.Count(b.log.String(), "a capability is off"); lines != 1 {
			t.Fatalf("the log says %d times that it is off", lines)
		}

		files.become(nil)
		pass(checkInterval)
		b.hub.wantLast(t, 2, nodelink.MethodOffer, offers(nodelink.CapabilityWake, nodelink.CapabilityFiles))
		if files.count(&files.runs) != 1 || files.count(&files.watched) != 1 || wake.count(&wake.runs) != 1 {
			t.Fatalf("files run %d times and wake %d times, want once each", files.count(&files.runs), wake.count(&wake.runs))
		}
		prepared := files.count(&files.prepared)
		pass(time.Hour)
		if files.count(&files.prepared) != prepared || files.count(&files.checked) == 0 {
			t.Fatal("what works was prepared again")
		}
		if !strings.Contains(b.log.String(), "a capability is on again") {
			t.Fatalf("the log does not say that it is on: %s", b.log)
		}
	})
}

func TestAShortFailureDoesNotTurnACapabilityOff(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		agent := &fakeExecutor{capability: nodelink.CapabilityAgent}
		b := follow(t, &fakeHub{}, agent)
		pass(10 * time.Minute)
		checked := agent.count(&agent.checked)
		agent.become(errNoTool)
		for agent.count(&agent.checked) == checked {
			pass(time.Second)
		}
		agent.become(nil)
		pass(10 * time.Minute)
		b.hub.wantLast(t, 1, nodelink.MethodHello, offers(nodelink.CapabilityAgent))

		agent.become(errNoTool)
		pass(3 * checkInterval)
		b.hub.wantLast(t, 2, nodelink.MethodOffer, offers(), lacks(nodelink.CapabilityAgent, errNoTool))
		agent.become(nil)
		pass(2 * checkInterval)
		b.hub.wantLast(t, 3, nodelink.MethodOffer, offers(nodelink.CapabilityAgent))
		if runs := agent.count(&agent.runs); runs != 1 {
			t.Fatalf("started %d times on one link", runs)
		}
	})
}

func TestACheckThatHangsDoesNotHoldUpTheOthers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		started := time.Now()
		files := &fakeExecutor{capability: nodelink.CapabilityFiles, hangs: make(chan struct{})}
		b := follow(t, &fakeHub{}, &fakeExecutor{capability: nodelink.CapabilityWake}, files)
		if waited := time.Since(started); waited != checkPatience {
			t.Fatalf("the node waited %v for the check", waited)
		}
		b.hub.wantLast(t, 1, nodelink.MethodHello, offers(nodelink.CapabilityWake), lacks(nodelink.CapabilityFiles, errUndecided))
		pass(time.Hour)
		if files.count(&files.prepared) != 0 {
			t.Fatal("a second check started")
		}
		close(files.hangs)
		synctest.Wait()
		b.hub.wantLast(t, 2, nodelink.MethodOffer, offers(nodelink.CapabilityWake, nodelink.CapabilityFiles))
	})
}

func TestWhatCannotChangeIsNotTriedAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		executor := &fakeExecutor{capability: nodelink.CapabilityNotifications, obstacle: Final(errNoTool)}
		b := follow(t, &fakeHub{}, executor)
		pass(time.Hour)
		if tries := executor.count(&executor.prepared); tries != 1 {
			t.Fatalf("tried %d times", tries)
		}
		b.hub.wantLast(t, 1, nodelink.MethodHello, offers(), lacks(nodelink.CapabilityNotifications, errNoTool))
	})
}

func TestAnOlderHubKeepsItsLink(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		files := &fakeExecutor{capability: nodelink.CapabilityFiles, obstacle: errNoTool}
		older := &fakeHub{answer: func(method string) error {
			if method == nodelink.MethodOffer {
				return nodelink.Errorf(nodelink.CodeUnknownMethod, "not here")
			}
			return nil
		}}
		b := follow(t, older, files)
		files.become(nil)
		pass(time.Hour)
		b.hub.wantLast(t, 2, nodelink.MethodOffer, offers(nodelink.CapabilityFiles))
		if files.count(&files.runs) != 0 {
			t.Fatal("the hub does not know the capability, and it runs")
		}
	})
}

func TestAHubThatIsBusyIsToldAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		files := &fakeExecutor{capability: nodelink.CapabilityFiles, obstacle: errNoTool}
		var refused int
		busy := &fakeHub{answer: func(method string) error {
			if method == nodelink.MethodOffer && refused < 3 {
				refused++
				return nodelink.Errorf(nodelink.CodeInternal, "the database is away")
			}
			return nil
		}}
		b := follow(t, busy, files)
		files.become(nil)
		pass(2 * time.Minute)
		b.hub.wantLast(t, 5, nodelink.MethodOffer, offers(nodelink.CapabilityFiles))
		if runs := files.count(&files.runs); runs != 1 {
			t.Fatalf("started %d times", runs)
		}
	})
}

func TestAGreetingAlwaysFitsAnOlderHub(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		long := errors.New(strings.Repeat("ө", 1<<10))
		var executors []*fakeExecutor
		for _, capability := range []nodelink.Capability{
			nodelink.CapabilityADB, nodelink.CapabilityAgent, nodelink.CapabilityBattery, nodelink.CapabilityFiles,
			nodelink.CapabilityNotifications, nodelink.CapabilityTerminal, nodelink.CapabilityWake,
		} {
			executors = append(executors, &fakeExecutor{capability: capability, obstacle: long})
		}
		b := follow(t, &fakeHub{}, executors...)
		heard := b.hub.heard()
		if len(heard) != 2 || len(heard[0].offered.Unavailable) != 0 || len(heard[1].offered.Unavailable) != len(executors) {
			t.Fatalf("the hub heard %d messages: %+v", len(heard), heard)
		}
	})
}

func TestAHandlerOfWhatIsOffSaysWhy(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		executor := &fakeExecutor{capability: nodelink.CapabilityADB, obstacle: errNoTool}
		b := follow(t, &fakeHub{}, executor)
		handle := b.node.offers[0].handlers(nil)["adb.do"]
		if _, err := handle(t.Context(), nil, nil); !nodelink.HasCode(err, nodelink.CodeUnavailable) || !strings.Contains(err.Error(), errNoTool.Error()) {
			t.Fatalf("the handler answers %v", err)
		}
		executor.become(nil)
		pass(checkInterval)
		if answer, err := handle(t.Context(), nil, nil); err != nil || answer != "done" {
			t.Fatalf("the handler answers %v, %v", answer, err)
		}
	})
}

func TestOnlyWhatWasPreparedIsClosed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		on := &fakeExecutor{capability: nodelink.CapabilityWake}
		off := &fakeExecutor{capability: nodelink.CapabilityFiles, obstacle: errNoTool}
		follow(t, &fakeHub{}, on, off).node.close()
		if on.count(&on.closed) != 1 || off.count(&off.closed) != 0 {
			t.Fatalf("closed %d and %d times", on.closed, off.closed)
		}
	})
}
