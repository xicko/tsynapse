//go:build darwin || linux

package agents_test

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/livetext"
	"github.com/xicko/tsynapse/server/internal/livetext/livetexttest"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
)

func (s *system) watch(id string) (screen *livetexttest.Screen, closed <-chan struct{}) {
	s.t.Helper()
	address := strings.Replace(s.phone.URL, "http", "ws", 1) + httpx.BasePath + "/agent-sessions/" + id + "/live"
	connection, _, err := websocket.Dial(s.t.Context(), address, nil)
	if err != nil {
		s.t.Fatal(err)
	}
	connection.SetReadLimit(8 << 20)
	screen = livetexttest.NewScreen()
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		for {
			_, message, err := connection.Read(context.Background())
			var frame livetext.Frame
			if err != nil || json.Unmarshal(message, &frame) != nil {
				return
			}
			screen.Show(frame)
		}
	}()
	s.t.Cleanup(func() {
		_ = connection.CloseNow()
		until.Received(s.t, finished)
		if err := screen.Fault(); err != nil {
			s.t.Error(err)
		}
	})
	return screen, finished
}

func (s *system) reads(screen *livetexttest.Screen, text string) {
	s.t.Helper()
	until.True(s.t, "the phone reads "+text, func() bool { return screen.Text(livetext.Message) == text })
}

func longestStandstill() (stop func() time.Duration) {
	over, found := make(chan struct{}), make(chan time.Duration, 1)
	go func() {
		tick := time.NewTicker(5 * time.Millisecond)
		defer tick.Stop()
		longest, last := time.Duration(0), time.Now()
		for {
			select {
			case <-over:
				found <- longest
				return
			case <-tick.C:
				now := time.Now()
				longest, last = max(longest, now.Sub(last)), now
			}
		}
	}()
	return func() time.Duration {
		close(over)
		return <-found
	}
}

func (s *system) waitForTurn(id string) {
	s.t.Helper()
	s.waitForState(id, "idle")
}

func TestThePhoneReadsWordsSoonAfterTheAgentWroteThem(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	for _, provider := range []string{"claude", "codex"} {
		folder := computer.Folder(provider)
		id := s.start("say ready", target("workshop", provider, folder))[0].ID
		s.waitForTurn(id)
		screen, _ := s.watch(id)
		until.True(t, "the phone is connected", func() bool { frames, _ := screen.Frames(); return len(frames) > 0 })
		standstill := longestStandstill()
		coretest.WantStatus(t, s.say(id, "clock 200"), http.StatusAccepted)
		until.True(t, provider+" finishes", func() bool { blocks, _ := screen.Ended(livetext.Message); return len(blocks) == 1 })
		paused := standstill()
		delays := delaysOf(t, screen)
		slices.Sort(delays)
		middle, slowest := delays[len(delays)/2], delays[len(delays)-1]
		t.Logf("%s: %d pieces, the middle one took %s, the slowest %s, and this process stood still for %s", provider, len(delays), middle, slowest, paused)
		if len(delays) != 200 || slowest-paused > 500*time.Millisecond {
			t.Fatalf("%d pieces arrived, the slowest after %s while this process stood still for %s", len(delays), slowest, paused)
		}
		frames, times := screen.Frames()
		lasted := times[len(times)-1].Sub(times[0])
		if most := 10 + int(lasted/(30*time.Millisecond)); len(frames) > most {
			t.Fatalf("200 pieces within %s became %d frames, want at most %d", lasted, len(frames), most)
		}
	}
}

func delaysOf(t *testing.T, screen *livetexttest.Screen) []time.Duration {
	t.Helper()
	var delays []time.Duration
	frames, times := screen.Frames()
	for index, frame := range frames {
		if frame.Type != livetext.Text && frame.Type != livetext.Open {
			continue
		}
		for stamp := range strings.FieldsSeq(frame.Text) {
			written, err := strconv.ParseInt(stamp, 10, 64)
			if err != nil {
				t.Fatal(err)
			}
			delays = append(delays, times[index].Sub(time.UnixMicro(written)))
		}
	}
	return delays
}

func TestAnAnswerGoesOnAfterALostConnection(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	stopNode := s.startNode("workshop", computer)
	defer stopNode()
	folder := computer.Folder("app")
	id := s.start("say first\nwrite secret half | and the rest\nsay last", target("workshop", "claude", folder))[0].ID
	before, closed := s.watch(id)
	s.reads(before, "secret half ")
	s.stopHub()
	until.Received(t, closed)
	s.startHub()
	s.waitForAgents("workshop")
	after, _ := s.watch(id)
	s.reads(after, "secret half ")
	if first, second := before.Open()[0], after.Open()[0]; first.ID != second.ID {
		t.Fatalf("the block %s came back as %s", first.ID, second.ID)
	}
	agenttest.GoOn(t, folder)
	s.waitForTurn(id)
	until.True(t, "nothing is open any more", func() bool { return len(after.Open()) == 0 })
	timeline := s.timeline(id)
	if got := messages(timeline); !slices.Equal(got, []string{"first", "secret half  and the rest", "last"}) {
		t.Fatalf("messages = %q", got)
	}
	blocks, places := after.Ended(livetext.Message)
	for index, block := range blocks {
		if stored := timeline[places[index]-1]; stored.Kind != "message" || stored.Text != block.Text {
			t.Errorf("the block %q is replaced by %+v", block.Text, stored)
		}
	}
	if strings.Contains(s.log.String(), "secret") {
		t.Fatal("the log holds live text")
	}
}

func TestATurnIsStoppedFromThePhone(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	for _, provider := range []string{"claude", "codex"} {
		folder := computer.Folder(provider)
		id := s.start("write Half an answer | never", target("workshop", provider, folder))[0].ID
		screen, _ := s.watch(id)
		s.reads(screen, "Half an answer ")
		coretest.WantStatus(t, s.request(http.MethodPost, "/agent-sessions/"+id+"/interrupt", nil, nil), http.StatusAccepted)
		s.waitForTurn(id)
		coretest.WantStatus(t, s.say(id, "say and more"), http.StatusAccepted)
		until.True(t, "the conversation goes on", func() bool { return slices.Contains(messages(s.timeline(id)), "and more") })
		s.waitForTurn(id)
		timeline := s.timeline(id)
		if got := messages(timeline); len(got) != 2 || !strings.HasPrefix(got[0], "Half an answer") || strings.Contains(got[0], "never") {
			t.Fatalf("%s said %q", provider, got)
		}
		if at := slices.IndexFunc(timeline, func(event agents.AgentEvent) bool { return event.Detail == "the turn was stopped" }); at < 0 {
			t.Fatalf("the timeline does not say that the turn was stopped: %+v", timeline)
		}

		waiting := s.start("use Bash {\"command\":\"make\"}\nsay not said", target("workshop", provider, folder))[0].ID
		approval := s.pending(1)[0]
		coretest.WantStatus(t, s.request(http.MethodPost, "/agent-sessions/"+waiting+"/interrupt", nil, nil), http.StatusAccepted)
		s.waitForTurn(waiting)
		coretest.WantStatus(t, s.decide(approval.ID, "allow"), http.StatusConflict)
		if agenttest.Used(t, folder, "Bash") || len(messages(s.timeline(waiting))) > 0 {
			t.Fatal("the agent went on after the stop")
		}
	}
	finished := slices.DeleteFunc(s.current.Load().fixture.Push.Sent(), func(message core.Message) bool { return message.Body.String() != "Finished on workshop" })
	if len(finished) != 2 {
		t.Fatalf("%d turns are told as finished, want the 2 that were", len(finished))
	}
}
