package node

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/lookout"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

type offeredHere struct {
	bench     offerBench
	executors []*fakeExecutor
}

func (h *offeredHere) adapt(settings config.Node) {
	executors := make([]Executor, 0, len(h.executors))
	for index, executor := range h.executors {
		h.executors[index] = &fakeExecutor{capability: executor.capability}
		executors = append(executors, h.executors[index])
	}
	h.bench.node.Adapt(settings, executors)
	synctest.Wait()
}

func TestOneSettingChangesOnlyItsCapability(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		wake := &fakeExecutor{capability: nodelink.CapabilityWake}
		files := &fakeExecutor{capability: nodelink.CapabilityFiles}
		b := follow(t, &fakeHub{}, wake, files)
		here := &offeredHere{bench: b, executors: []*fakeExecutor{wake, files}}
		settings := b.node.settings

		here.adapt(settings)
		b.hub.wantLast(t, 1, nodelink.MethodHello, offers(nodelink.CapabilityWake, nodelink.CapabilityFiles))

		settings.ReceiveDir = "/another"
		here.adapt(settings)
		if files.count(&files.closed) != 1 || wake.count(&wake.closed) != 0 || wake.count(&wake.runs) != 1 {
			t.Fatalf("files were closed %d times and wake %d times", files.closed, wake.closed)
		}
		newer := here.executors[1]
		if newer.count(&newer.prepared) != 1 || newer.count(&newer.runs) != 1 || newer.count(&newer.watched) != 1 {
			t.Fatalf("the new folder is not used: %+v", newer)
		}

		settings.Capabilities = []string{"wake"}
		here.adapt(settings)
		b.hub.wantLast(t, len(b.hub.heard()), nodelink.MethodOffer, offers(nodelink.CapabilityWake))
		if newer.count(&newer.closed) != 1 {
			t.Fatal("what was turned off is still open")
		}
		if _, err := b.node.handlers(nil)["files.do"](t.Context(), nil, nil); !nodelink.HasCode(err, nodelink.CodeUnavailable) || !strings.Contains(err.Error(), "turned off") {
			t.Fatalf("the handler answers %v", err)
		}

		settings.Capabilities = []string{"wake", "files"}
		here.adapt(settings)
		b.hub.wantLast(t, len(b.hub.heard()), nodelink.MethodOffer, offers(nodelink.CapabilityWake, nodelink.CapabilityFiles))
		if !strings.Contains(b.log.String(), `msg="a capability is on again" capability=files`) {
			t.Fatalf("the log does not say that files are on: %s", b.log)
		}
		if wake.count(&wake.runs) != 1 || wake.count(&wake.closed) != 0 {
			t.Fatal("a capability that did not change was disturbed")
		}
		b.node.finish()
		here.adapt(config.Node{})
	})
}

func TestAChangeBeforeTheStartBeginsOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		quiet := slog.New(slog.DiscardHandler)
		made, err := New(t.Context(), config.Node{HubURL: "http://hub.test"}, nil, quiet)
		if err != nil {
			t.Fatal(err)
		}
		files := &fakeExecutor{capability: nodelink.CapabilityFiles}
		made.Adapt(config.Node{Capabilities: []string{"files"}}, []Executor{files})
		synctest.Wait()
		if files.count(&files.watched) != 0 {
			t.Fatal("something begins before the node does")
		}
		made.begin()
		synctest.Wait()
		if files.count(&files.watched) != 1 {
			t.Fatalf("files began %d times", files.watched)
		}
	})
}

type examined struct {
	fakeExecutor
	examine func()
}

func (e *examined) Available(ctx context.Context) error {
	e.examine()
	return e.fakeExecutor.Available(ctx)
}

func TestWhatIsTurnedOnIsKnownBeforeItIsExamined(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := follow(t, &fakeHub{})
		for range 50 {
			isKnown := false
			files := &examined{fakeExecutor: fakeExecutor{capability: nodelink.CapabilityFiles}}
			files.examine = func() { isKnown = b.node.find(nodelink.CapabilityFiles) != nil }
			b.node.Adapt(config.Node{Capabilities: []string{"files"}}, []Executor{files})
			synctest.Wait()
			if !isKnown {
				t.Fatal("the hub is told before the node knows what is new")
			}
			b.hub.wantLast(t, len(b.hub.heard()), nodelink.MethodOffer, offers(nodelink.CapabilityFiles))
			b.node.Adapt(config.Node{}, []Executor{files})
			synctest.Wait()
		}
	})
}

type openEnded struct{ fakeExecutor }

func (e *openEnded) Handlers(Caller) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{nodelink.MethodTerminalOpen: func(ctx context.Context, _ json.RawMessage, _ *nodelink.Stream) (any, error) {
		<-ctx.Done()
		return nil, context.Cause(ctx)
	}}
}

func TestWhatIsTurnedOffEndsItsCalls(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := follow(t, &fakeHub{})
		settings := config.Node{Capabilities: []string{"terminal"}}
		b.node.methods[nodelink.MethodTerminalOpen] = nodelink.CapabilityTerminal
		b.node.Adapt(settings, []Executor{&openEnded{fakeExecutor{capability: nodelink.CapabilityTerminal}}})
		synctest.Wait()
		ended := make(chan error, 1)
		go func() {
			_, err := b.node.handlers(nil)[nodelink.MethodTerminalOpen](t.Context(), nil, nil)
			ended <- err
		}()
		synctest.Wait()
		settings.AgentRoots = []string{"/work"}
		b.node.Adapt(settings, []Executor{&openEnded{fakeExecutor{capability: nodelink.CapabilityTerminal}}})
		synctest.Wait()
		if len(ended) != 0 {
			t.Fatal("a terminal ended with a setting that is not its own")
		}
		b.node.Adapt(config.Node{}, []Executor{&openEnded{fakeExecutor{capability: nodelink.CapabilityTerminal}}})
		if err := <-ended; !nodelink.HasCode(err, nodelink.CodeUnavailable) || !strings.Contains(err.Error(), "turned off") {
			t.Fatalf("the terminal ended with %v", err)
		}
	})
}

type pickyExecutor struct {
	fakeExecutor
	roots []string
}

func (e *pickyExecutor) Adapt(settings config.Node) { e.roots = settings.AgentRoots }

func TestAnExecutorThatCanAdaptIsKept(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := follow(t, &fakeHub{})
		agent := &pickyExecutor{fakeExecutor: fakeExecutor{capability: nodelink.CapabilityAgent, obstacle: errNoTool}}
		settings := config.Node{Capabilities: []string{"agent"}}
		b.node.Adapt(settings, []Executor{agent})
		until.StillAfter(10 * time.Minute)
		agent.become(nil)
		settings.AgentRoots = []string{"/work"}
		b.node.Adapt(settings, []Executor{&pickyExecutor{fakeExecutor: fakeExecutor{capability: nodelink.CapabilityAgent}}})
		synctest.Wait()
		if !slices.Equal(agent.roots, settings.AgentRoots) || agent.count(&agent.closed) != 0 {
			t.Fatalf("roots = %q, closed %d times", agent.roots, agent.closed)
		}
		b.hub.wantLast(t, len(b.hub.heard()), nodelink.MethodOffer, offers(nodelink.CapabilityAgent))
	})
}

func TestAnotherHubDeviceGetsNoAnswerBeforeTheLinkEnds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := follow(t, &fakeHub{}, &fakeExecutor{capability: nodelink.CapabilityWake})
		handle := b.node.handlers(&link{device: "nHUB1CNTRL"})["wake.do"]
		for device, answers := range map[string]bool{"": true, "nHUB1CNTRL": true, "nOTHER9CNTRL": false} {
			b.node.agreeOn(device)
			if _, err := handle(t.Context(), nil, nil); (err == nil) != answers {
				t.Errorf("with %q agreed on, the handler answers %v", device, err)
			}
		}
	})
}

func TestAnotherHubDeviceEndsTheLink(t *testing.T) {
	b := &Node{news: make(chan struct{}, 1), lookout: lookout.New(lookout.Surroundings{}, lookout.DefaultPace, slog.New(slog.DiscardHandler))}
	ended := make(chan error, 3)
	link := func(reason error) { ended <- reason }
	if !b.meet("nHUB1CNTRL", link) {
		t.Fatal("any device is fine while none is agreed on")
	}
	b.agreeOn("nHUB1CNTRL")
	b.agreeOn("")
	if len(ended) != 0 {
		t.Fatal("the link ended although the device is the same")
	}
	b.agreeOn("nOTHER9CNTRL")
	if err := until.Received(t, ended); !errors.Is(err, errAnotherDevice) {
		t.Fatalf("the link ended with %v", err)
	}
	if b.meet("nHUB1CNTRL", link) {
		t.Fatal("the node links to a device that nobody agreed on")
	}
}
