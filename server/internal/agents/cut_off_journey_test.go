//go:build darwin || linux

package agents_test

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type cut struct {
	mutex   sync.Mutex
	method  string
	isTaken bool
	stop    func()
	made    chan struct{}
}

func (c *cut) arm(method string, isTaken bool) <-chan struct{} {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.method, c.isTaken, c.made = method, isTaken, make(chan struct{})
	return c.made
}

func (c *cut) takes(method string) (made chan struct{}, isTaken, isHere bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.method != method {
		return nil, false, false
	}
	c.method = ""
	return c.made, c.isTaken, true
}

type cutExecutor struct {
	node.Executor
	cut *cut
}

func (e cutExecutor) Handlers(hub node.Caller) map[string]nodelink.Handler {
	handlers := e.Executor.Handlers(hub)
	for method, handle := range handlers {
		handlers[method] = func(ctx context.Context, body json.RawMessage, stream *nodelink.Stream) (any, error) {
			made, isTaken, isHere := e.cut.takes(method)
			if !isHere {
				return handle(ctx, body, stream)
			}
			defer close(made)
			defer e.cut.stop()
			if !isTaken {
				return nil, errors.New("the hub ended before this computer began")
			}
			return handle(context.WithoutCancel(ctx), body, stream)
		}
	}
	return handlers
}

func (e cutExecutor) Close() {
	if closing, isOpen := e.Executor.(interface{ Close() }); isOpen {
		closing.Close()
	}
}

func (s *system) sayUntilCut(id, text, when string) <-chan struct{} {
	s.t.Helper()
	encoded, err := json.Marshal(map[string]any{"text": text, "when": when})
	if err != nil {
		s.t.Fatal(err)
	}
	request, err := http.NewRequestWithContext(s.t.Context(), http.MethodPost, s.phone.URL+httpx.BasePath+"/agent-sessions/"+id+"/messages", bytes.NewReader(encoded))
	if err != nil {
		s.t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", id)
	answered := make(chan struct{})
	go func() {
		defer close(answered)
		if response, err := s.phone.Client().Do(request); err == nil {
			_ = response.Body.Close()
		}
	}()
	return answered
}

func TestAMessageArrivesOnceWhereverTheHubEnds(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	ending := &cut{stop: s.stopHub}
	s.adapt = func(executor node.Executor) node.Executor { return cutExecutor{executor, ending} }
	computer := agenttest.Install(t)
	stopNode := s.startNode("workshop", computer)
	restartNode := func() {
		stopNode()
		stopNode = s.startNode("workshop", computer)
	}
	for _, moment := range []struct {
		name          string
		when          string
		agentEnded    bool
		isTaken       bool
		nodeAlsoStops bool
	}{
		{name: "queued, before the agent has it", when: "after_turn"},
		{name: "queued, after the agent has it", when: "after_turn", isTaken: true},
		{name: "queued, after the agent has it, and the computer restarts", when: "after_turn", isTaken: true, nodeAlsoStops: true},
		{name: "queued, before the agent starts for it", when: "after_turn", agentEnded: true},
		{name: "queued, after the agent started with it", when: "after_turn", agentEnded: true, isTaken: true},
		{name: "queued, after the agent started with it, and the computer restarts", when: "after_turn", agentEnded: true, isTaken: true, nodeAlsoStops: true},
		{name: "now, before the agent has it", when: "now"},
		{name: "now, after the agent has it", when: "now", isTaken: true},
		{name: "now, after the agent has it, and the computer restarts", when: "now", isTaken: true, nodeAlsoStops: true},
		{name: "now, before the agent starts for it", when: "now", agentEnded: true},
		{name: "now, after the agent started with it", when: "now", agentEnded: true, isTaken: true},
		{name: "now, after the agent started with it, and the computer restarts", when: "now", agentEnded: true, isTaken: true, nodeAlsoStops: true},
	} {
		t.Run(moment.name, func(t *testing.T) {
			id := s.start("say 0", target("workshop", "claude", computer.Folder("app")))[0].ID
			s.waitForState(id, "idle")
			method := nodelink.MethodAgentSend
			if moment.when == "after_turn" {
				method = nodelink.MethodAgentSendNext
			}
			if moment.agentEnded {
				restartNode()
				method = nodelink.MethodAgentStart
			}
			made := ending.arm(method, moment.isTaken)
			answered := s.sayUntilCut(id, "say "+moment.name, moment.when)
			for _, reached := range []<-chan struct{}{made, answered} {
				select {
				case <-reached:
				case <-time.After(30 * time.Second):
					t.Fatal("the hub did not end where it should")
				}
			}
			if moment.nodeAlsoStops {
				stopNode()
			}
			s.startHub()
			if moment.nodeAlsoStops {
				stopNode = s.startNode("workshop", computer)
			}
			s.waitForAgents("workshop")
			agenttest.Eventually(t, "the message is answered and nothing waits", func() bool {
				waiting := s.queued(id)
				if waiting.Held == "refused" {
					t.Fatal("the queue is held, because the computer refused the message")
				}
				return len(waiting.Items) == 0 && (moment.nodeAlsoStops || slices.Contains(messages(s.timeline(id)), moment.name))
			})
			s.waitForState(id, "idle")
			if got := slices.DeleteFunc(prompts(s.timeline(id)), func(text string) bool { return text != "say "+moment.name }); len(got) != 1 {
				t.Fatalf("the agent got the message %d times: %q", len(got), states(s.timeline(id)))
			}
		})
	}
}

func TestAnInterruptedTurnGoesOnWhereverTheHubEnds(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	for name, isTaken := range map[string]bool{"before the agent starts again": false, "after the agent started again": true} {
		t.Run(name, func(t *testing.T) {
			s := newSystem(t)
			ending := &cut{stop: s.stopHub}
			s.adapt = func(executor node.Executor) node.Executor { return cutExecutor{executor, ending} }
			computer := agenttest.Install(t)
			stopNode := s.startNode("workshop", computer)
			id := s.start("say 0\nhang", target("workshop", "claude", computer.Folder("app")))[0].ID
			s.waitForMessage(id, "0")
			s.queue(id, "later-"+id, "say later")
			made, isBack := ending.arm(nodelink.MethodAgentStart, isTaken), make(chan struct{})
			go func() {
				defer close(isBack)
				<-made
				s.startHub()
			}()
			stopNode()
			s.startNode("workshop", computer)
			select {
			case <-isBack:
			case <-time.After(30 * time.Second):
				t.Fatal("the hub did not end where it should")
			}
			s.waitForMessage(id, "later")
			s.waitForState(id, "idle")
			var got []string
			for _, event := range s.timeline(id) {
				if event.Kind == "prompt" {
					got = append(got, cmp.Or(event.Detail, event.Text))
				}
			}
			if want := []string{"say 0\nhang", "automatic", "say later"}; !slices.Equal(got, want) {
				t.Fatalf("the agent got %q, want %q", got, want)
			}
		})
	}
}
