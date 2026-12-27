//go:build darwin || linux

package agent

import (
	"context"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/livetext"
	"github.com/xicko/tsynapse/server/internal/livetext/livetexttest"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) linkToPeer() *nodelink.Peer {
	b.t.Helper()
	quiet := slog.New(slog.DiscardHandler)
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		connection, err := websocket.Accept(response, request, nil)
		if err != nil {
			b.t.Error(err)
			return
		}
		_ = nodelink.NewPeer(connection, "n", b.executor.Handlers(nil), quiet).Run(request.Context())
	}))
	b.t.Cleanup(server.Close)
	connection, _, err := websocket.Dial(b.t.Context(), strings.Replace(server.URL, "http", "ws", 1), nil)
	if err != nil {
		b.t.Fatal(err)
	}
	peer := nodelink.NewPeer(connection, "h", nil, quiet)
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		_ = peer.Run(ctx)
	}()
	b.t.Cleanup(func() {
		cancel()
		until.Received(b.t, finished)
	})
	return peer
}

func (b *bench) watch(peer *nodelink.Peer, sessionID string) (screen *livetexttest.Screen, leave func()) {
	b.t.Helper()
	stream, err := peer.Open(b.t.Context(), nodelink.MethodAgentWatch, nodelink.AgentWatch{SessionID: sessionID})
	if err != nil {
		b.t.Fatal(err)
	}
	screen = livetexttest.NewScreen()
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		for {
			var frame livetext.Frame
			if stream.Receive(context.Background(), &frame) != nil {
				return
			}
			screen.Show(frame)
		}
	}()
	b.t.Cleanup(func() {
		if err := screen.Fault(); err != nil {
			b.t.Error(err)
		}
	})
	leave = func() {
		stream.Close()
		until.Received(b.t, finished)
	}
	return screen, leave
}

func (b *bench) eventNumbered(sessionID string, number int64) nodelink.AgentEvent {
	b.t.Helper()
	events := b.waitFor(sessionID, "the event that replaces the block", func(event nodelink.AgentEvent) bool { return event.Number == number })
	return events[number-1]
}

func TestAnAnswerIsWatchedWhileItIsWritten(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			folder := b.computer.Folder("app")
			script := "think weighing the options\nprint one\\ntwo\\n\nwrite The private answer | goes on\nsay The end"
			if name == claudeName {
				script = "abandon this is lost\n" + script
			}
			request := b.request(name, folder, script)
			screen, leave := b.watch(b.linkToPeer(), request.SessionID)
			defer leave()
			id := b.start(request)
			until.True(t, "the first half", func() bool { return screen.Text(livetext.Message) == "The private answer " })
			for _, event := range b.hub.received(id) {
				if strings.Contains(event.Text, "private answer") && event.Kind != "prompt" {
					t.Fatalf("a half answer became the event %+v", event)
				}
			}
			second, leaveSecond := b.watch(b.linkToPeer(), id)
			until.True(t, "a late viewer sees the same", func() bool { return second.Text(livetext.Message) == "The private answer " })
			leaveSecond()

			agenttest.GoOn(t, folder)
			b.waitForState(id, stateIdle)
			until.True(t, "nothing is open any more", func() bool { return len(screen.Open()) == 0 })
			blocks, places := screen.Ended(livetext.Message)
			at := slices.IndexFunc(blocks, func(block livetext.Block) bool { return strings.HasPrefix(block.Text, "The private") })
			if at < 0 || blocks[at].Text != "The private answer  goes on" {
				t.Fatalf("the blocks were %+v", blocks)
			}
			if stored := b.eventNumbered(id, places[at]); stored.Kind != "message" || stored.Text != blocks[at].Text {
				t.Fatalf("the block is replaced by %+v", stored)
			}
			wantNothingLeft(t, b, id)
		})
	}
}

func wantNothingLeft(t *testing.T, b *bench, id string) {
	t.Helper()
	if strings.Contains(b.log.String(), "private") {
		t.Fatal("the log holds live text")
	}
	err := fs.WalkDir(os.DirFS(b.executor.stateDirectory), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := fs.ReadFile(os.DirFS(b.executor.stateDirectory), path)
		if strings.Contains(string(content), "this is lost") {
			t.Errorf("%s holds text that was never an event", path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, event := range b.hub.received(id) {
		if strings.Contains(event.Text, "this is lost") && event.Kind != "prompt" {
			t.Fatalf("a text that was thrown away became %+v", event)
		}
	}
}

func TestTheOutputOfACommandIsWatched(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Folder("app")
	request := b.request(codexName, folder, "print building\\n | done\\n")
	screen, leave := b.watch(b.linkToPeer(), request.SessionID)
	defer leave()
	id := b.start(request)
	until.True(t, "the output shows", func() bool { return screen.Text(livetext.Output) == "building\n " })
	agenttest.GoOn(t, folder)
	b.waitForState(id, stateIdle)
	until.True(t, "the output is replaced", func() bool {
		_, places := screen.Ended(livetext.Output)
		return len(places) == 1 && b.eventNumbered(id, places[0]).Kind == "result"
	})
}

func TestNothingIsSentWhenNobodyWatches(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	peer := b.linkToPeer()
	request := b.request(claudeName, b.computer.Folder("app"), "clock 40\nsay end")
	screen, leave := b.watch(peer, request.SessionID)
	id := b.start(request)
	until.True(t, "the first piece", func() bool { return screen.Text(livetext.Message) != "" })
	leave()
	until.True(t, "the node stops reading", func() bool {
		b.executor.live.mutex.Lock()
		defer b.executor.live.mutex.Unlock()
		shared := b.executor.live.boards[id]
		return shared == nil || shared.users == 1
	})
	before, _ := screen.Frames()
	b.waitForState(id, stateIdle)
	if after, _ := screen.Frames(); len(after) != len(before) {
		t.Fatalf("%d frames came after the viewer left", len(after)-len(before))
	}
	if err := b.call(nodelink.MethodAgentStop, nodelink.AgentStop{SessionID: id, Run: 1}, nil); err != nil {
		t.Fatal(err)
	}
	until.True(t, "nothing is kept", func() bool {
		b.executor.live.mutex.Lock()
		defer b.executor.live.mutex.Unlock()
		return len(b.executor.live.boards) == 0
	})
	if err := b.call(nodelink.MethodAgentWatch, nodelink.AgentWatch{SessionID: "x"}, nil); err == nil {
		t.Fatal("a session without a valid id is watched")
	}
}

func (b *bench) interrupt(id string, run int64) error {
	b.t.Helper()
	return b.call(nodelink.MethodAgentInterrupt, nodelink.AgentInterrupt{SessionID: id, Run: run}, nil)
}

func TestAStoppedTurnLeavesTheAgentIdle(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		for kind, script := range map[string]string{
			"writing": "write Half an answer | never\nsay not said",
			"working": "say Half an answer\nhang\nsay not said",
			"asking":  "say Half an answer\nuse Bash {\"command\":\"make\"}\nsay not said",
		} {
			t.Run(name+" "+kind, func(t *testing.T) {
				t.Parallel()
				b := startBench(t, nil)
				folder := b.computer.Folder("app")
				request := b.request(name, folder, script)
				screen, leave := b.watch(b.linkToPeer(), request.SessionID)
				defer leave()
				id := b.start(request)
				until.True(t, "the agent is in the middle", func() bool {
					switch kind {
					case "writing":
						return screen.Text(livetext.Message) != ""
					case "asking":
						return len(b.hub.requests()) == 1
					default:
						return slices.Contains(outline(b.hub.received(id)), "message Half an answer")
					}
				})
				if err := b.interrupt(id, 1); err != nil {
					t.Fatal(err)
				}
				if err := b.call(nodelink.MethodAgentSend, nodelink.AgentSend{SessionID: id, Run: 1, Text: "say and more"}, nil); err != nil {
					t.Fatal(err)
				}
				events := b.waitFor(id, "the next turn", func(event nodelink.AgentEvent) bool { return event.Text == "and more" })
				wantStoppedTurn(t, events)
				if agenttest.Used(t, folder, "Bash") {
					t.Fatal("the tool ran after the stop")
				}
				if running := b.executor.find(id); running == nil || running.run != 1 {
					t.Fatal("the next message started the agent again")
				}
			})
		}
	}
}

func wantStoppedTurn(t *testing.T, events []nodelink.AgentEvent) {
	t.Helper()
	at := slices.IndexFunc(events, func(event nodelink.AgentEvent) bool { return event.State == stateIdle })
	if at < 0 || !events[at].Interrupted || events[at].Detail != stoppedTurn || events[at].Tool != "" {
		t.Fatalf("the turn did not end as stopped: %+v", events)
	}
	lines := outline(events)
	if !slices.ContainsFunc(lines, func(line string) bool { return strings.HasPrefix(line, "message Half an answer") }) {
		t.Fatalf("what the agent said is lost: %q", lines)
	}
	for _, line := range lines {
		if strings.Contains(line, "message not said") || strings.HasPrefix(line, "error") || line == "state failed" {
			t.Fatalf("the agent went on or failed: %q", lines)
		}
	}
}

func TestAnAgentThatEndsLeavesItsHalfWrittenAnswer(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			request := b.request(name, b.computer.Folder("app"), "write Half an answer | never")
			screen, leave := b.watch(b.linkToPeer(), request.SessionID)
			defer leave()
			id := b.start(request)
			until.True(t, "the agent writes", func() bool { return screen.Text(livetext.Message) == "Half an answer " })
			if err := b.call(nodelink.MethodAgentStop, nodelink.AgentStop{SessionID: id, Run: 1}, nil); err != nil {
				t.Fatal(err)
			}
			events := b.waitFor(id, "the end", func(event nodelink.AgentEvent) bool { return event.State == stateStopped })
			said, ended := slices.Index(outline(events), "message Half an answer "), slices.Index(outline(events), "state stopped")
			if said < 0 || said > ended {
				t.Fatalf("the half answer is not before the end: %q", outline(events))
			}
		})
	}
}

func TestAnAgentThatIgnoresTheStopIsEnded(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		b := startBench(t, func(executor *Executor) { executor.timing.halt = 200 * time.Millisecond })
		id := b.start(b.request(name, b.computer.Folder("app"), "defy\nsay Half an answer\nhang"))
		b.waitFor(id, "the first words", func(event nodelink.AgentEvent) bool { return event.Kind == "message" })
		if err := b.interrupt(id, 1); err != nil {
			t.Fatal(err)
		}
		wantStoppedTurn(t, b.waitForState(id, stateIdle))
		until.True(t, "the program ends", func() bool { return b.executor.find(id) == nil })
		if err := b.interrupt(id, 1); err == nil {
			t.Fatal("an agent that does not run was stopped")
		}
	}
}

func TestAStopForATurnThatIsOverLeavesTheNextOneAlone(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		b := startBench(t, nil)
		id := b.start(b.request(name, b.computer.Folder("app"), "say done"))
		first := b.waitForState(id, stateIdle)
		seen := first[slices.IndexFunc(first, func(event nodelink.AgentEvent) bool { return event.State == stateWorking })].Number
		if err := b.call(nodelink.MethodAgentSend, nodelink.AgentSend{SessionID: id, Run: 1, Text: "say more\nhang"}, nil); err != nil {
			t.Fatal(err)
		}
		next := b.waitFor(id, "the next turn", func(event nodelink.AgentEvent) bool { return event.Text == "more" })
		late := nodelink.AgentInterrupt{SessionID: id, Run: 1, SeenThrough: seen}
		if err := b.call(nodelink.MethodAgentInterrupt, late, nil); !nodelink.HasCode(err, nodelink.CodeTurnOver) {
			t.Fatalf("a stop for the turn before is answered with %v", err)
		}
		late.SeenThrough = next[len(next)-1].Number
		if err := b.call(nodelink.MethodAgentInterrupt, late, nil); err != nil {
			t.Fatal(err)
		}
		b.waitFor(id, "the stopped turn", func(event nodelink.AgentEvent) bool { return event.Interrupted })
	}
}

func TestAnIdleAgentHasNothingToStop(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	id := b.start(b.request(claudeName, b.computer.Folder("app"), "say done"))
	before := len(b.waitForState(id, stateIdle))
	if err := b.interrupt(id, 1); err != nil {
		t.Fatal(err)
	}
	if err := b.interrupt(id, 2); err == nil {
		t.Fatal("a run that does not exist was stopped")
	}
	if err := b.call(nodelink.MethodAgentSend, nodelink.AgentSend{SessionID: id, Run: 1, Text: "say more"}, nil); err != nil {
		t.Fatal(err)
	}
	events := b.waitFor(id, "the next turn", func(event nodelink.AgentEvent) bool { return event.Text == "more" })
	if slices.ContainsFunc(events[before:], func(event nodelink.AgentEvent) bool { return event.Interrupted }) {
		t.Fatalf("a turn is marked as stopped: %+v", events[before:])
	}
}
