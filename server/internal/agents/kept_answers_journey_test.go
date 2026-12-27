//go:build darwin || linux

package agents_test

import (
	"context"
	"io"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/until"
)

type network struct {
	mutex sync.Mutex
	isOff bool
	open  []net.Conn
}

func (n *network) reach(t *testing.T, address string) string {
	t.Helper()
	listener, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = listener.Close()
		n.turn(false)
	})
	go func() {
		for {
			near, err := listener.Accept()
			if err != nil {
				return
			}
			go n.join(t.Context(), near, address)
		}
	}()
	return listener.Addr().String()
}

func (n *network) join(ctx context.Context, near net.Conn, address string) {
	defer func() { _ = near.Close() }()
	far, err := new(net.Dialer).DialContext(ctx, "tcp", address)
	if err != nil {
		return
	}
	defer func() { _ = far.Close() }()
	n.mutex.Lock()
	isOff := n.isOff
	n.open = append(n.open, near, far)
	n.mutex.Unlock()
	if isOff {
		return
	}
	go func() {
		_, _ = io.Copy(far, near)
		_ = far.Close()
	}()
	_, _ = io.Copy(near, far)
}

func (n *network) turn(on bool) {
	n.mutex.Lock()
	defer n.mutex.Unlock()
	n.isOff = !on
	for _, open := range n.open {
		_ = open.Close()
	}
	n.open = nil
}

func (s *system) startNodeOn(line *network, name string, computer *agenttest.Computer) {
	s.t.Helper()
	s.startNodeWith(name, computer, func(settings *config.Node) {
		settings.HubURL = "http://" + line.reach(s.t, strings.TrimPrefix(settings.HubURL, "http://"))
	})
}

func (s *system) waitUntilAway(nodeID string) {
	s.t.Helper()
	until.True(s.t, nodeID+" is away", func() bool {
		var list agents.AgentProviderList
		return s.get("/agent-providers", &list) == http.StatusOK &&
			!slices.ContainsFunc(list.Items, func(provider agents.AgentProvider) bool { return provider.NodeID == nodeID })
	})
}

func TestAnswersReachAComputerThatWasAway(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer, line := agenttest.Install(t), &network{}
	s.startNodeOn(line, "workshop", computer)
	for _, provider := range []string{"claude", "codex"} {
		folder := computer.Folder(provider)
		commanding := s.start("use Bash {\"command\":\"make\"}\nsay built", target("workshop", provider, folder))[0].ID
		asked := s.pending(1)[0]
		wondering := s.start(privateQuestions+"\nsay done", target("workshop", provider, computer.Folder(provider+"-questions")))[0].ID
		pending := s.pending(2)
		question := pending[slices.IndexFunc(pending, func(one agents.AgentApproval) bool { return one.ID != asked.ID })]

		line.turn(false)
		s.waitUntilAway("workshop")
		coretest.WantStatus(t, s.decide(asked.ID, "allow"), http.StatusServiceUnavailable)
		coretest.WantStatus(t, s.reply(asked.ID, map[string]any{"decision": "allow", "keep": true}), http.StatusOK)
		answers := []map[string]any{{"choices": []int{1}}, {"text": "private words"}}
		coretest.WantStatus(t, s.reply(question.ID, map[string]any{"decision": "allow", "keep": true, "answers": answers}), http.StatusOK)
		s.stopHub()
		s.startHub()
		if kept := s.pending(2); kept[0].KeptAnswer == nil || kept[1].KeptAnswer == nil || agenttest.Used(t, folder, "Bash") {
			t.Fatalf("%s: before the computer is back the hub has %+v", provider, kept)
		}

		line.turn(true)
		s.waitForState(commanding, "idle")
		s.waitForState(wondering, "idle")
		if !agenttest.Used(t, folder, "Bash") || !slices.Equal(messages(s.timeline(commanding)), []string{"built"}) {
			t.Fatalf("%s: the yes did not reach the agent", provider)
		}
		if got := messages(s.timeline(wondering)); !slices.Equal(got, []string{`answers {"Which private name?":"private words","Which private store?":"SQLite"}`, "done"}) {
			t.Fatalf("%s said %q", provider, got)
		}
		s.pending(0)
	}
	if strings.Contains(s.log.String(), "private") {
		t.Fatal("the log holds an answer")
	}
}
