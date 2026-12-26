package agents

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/coder/websocket"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/livetext"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func writing(id, text string) livetext.Frame {
	return livetext.Frame{ID: id, Kind: livetext.Message, Text: text}
}

func TestViewersShareOneStreamThatEndsWithThem(t *testing.T) {
	t.Parallel()
	b := newLiveBench(t)
	id := b.startOne().ID
	b.board.Open(writing("1-1", "Hel"))
	if _, ever := b.watches(); ever != 0 {
		t.Fatal("the node sends live text that nobody watches")
	}
	first := b.view(id)
	b.reads(first, "Hel")
	b.board.Append("1-1", "lo")
	second := b.view(id)
	b.reads(first, "Hello")
	b.reads(second, "Hello")
	if now, ever := b.watches(); now != 1 || ever != 1 {
		t.Fatalf("%d of %d streams are open", now, ever)
	}
	_ = first.Close(websocket.StatusNormalClosure, "")
	b.board.Append("1-1", " there")
	b.reads(second, "Hello there")
	_ = second.Close(websocket.StatusNormalClosure, "")
	until.True(b.t, "the node stops sending", func() bool {
		now, _ := b.watches()
		return now == 0
	})
	b.service.live.mutex.Lock()
	defer b.service.live.mutex.Unlock()
	if len(b.service.live.views) != 0 {
		t.Fatal("the hub keeps live text that nobody watches")
	}
}

func TestTheEndOfABlockNamesTheStoredEvent(t *testing.T) {
	t.Parallel()
	b := newLiveBench(t)
	id := b.startOne().ID
	b.deliver(id, state(1, 1, "working"))
	viewer := b.view(id)
	b.board.Open(writing("early", "one"))
	b.board.Open(writing("late", "two"))
	b.board.Open(writing("lost", "secret draft"))
	b.board.Open(livetext.Frame{ID: "blank", Kind: livetext.Output, Tool: "command", Text: "x"})
	until.True(b.t, "every block is open", func() bool { return len(viewer.screen.Open()) == 4 })

	b.board.End("early", 3)
	b.board.End("lost", 0)
	until.True(b.t, "the lost block goes", func() bool { _, over := viewer.screen.Place("lost"); return over })
	if _, over := viewer.screen.Place("early"); over {
		t.Fatal("a block ends before its event is stored")
	}
	b.deliver(id, state(2, 1, ""), said(3, "one"), said(4, "two"), nodelink.AgentEvent{Number: 5, Run: 1, Kind: "unknown"})
	b.board.End("late", 4)
	b.board.End("blank", 5)
	until.True(b.t, "every block is over", func() bool { return len(viewer.screen.Open()) == 0 })
	events := b.events(id)
	for block, text := range map[string]string{"early": "one", "late": "two", "lost": "", "blank": ""} {
		sequence, _ := viewer.screen.Place(block)
		if text == "" && sequence == 0 {
			continue
		}
		if sequence == 0 || events[sequence-1].Text != text {
			t.Errorf("%s is replaced by the event %d of %+v", block, sequence, events)
		}
	}
	if lines := strings.Join(outline(events), "\n") + b.log.String(); strings.Contains(lines, "secret") {
		t.Fatal("live text was stored or logged")
	}
}

func TestTheTextGoesOnAfterALostLink(t *testing.T) {
	t.Parallel()
	b := newLiveBench(t)
	id := b.startOne().ID
	b.deliver(id, state(1, 1, "working"))
	viewer := b.view(id)
	b.board.Open(writing("1", "first"))
	b.board.Open(livetext.Frame{ID: "2", Kind: livetext.Thinking, Text: "hm"})
	b.board.Open(writing("3", "one "))
	until.True(b.t, "the viewer sees all", func() bool { return len(viewer.screen.Open()) == 3 })
	b.unlink()
	b.board.End("1", 2)
	b.board.End("2", 0)
	b.board.Append("3", "two ")
	b.board.Open(writing("4", "new"))
	b.linkWith(map[string]nodelink.Handler{nodelink.MethodAgentWatch: b.watch})
	b.board.Append("3", "three")
	b.deliver(id, said(2, "first"))
	until.True(b.t, "the viewer has it all", func() bool {
		open := viewer.screen.Open()
		return len(open) == 2 && open[0].Text == "one two three" && open[1].Text == "new"
	})
	if sequence, _ := viewer.screen.Place("1"); b.events(id)[sequence-1].Text != "first" {
		t.Fatalf("the first block is replaced by the event %d", sequence)
	}
	frames, _ := viewer.screen.Frames()
	if snapshots := slices.DeleteFunc(frames, func(frame livetext.Frame) bool { return frame.Type != livetext.Snapshot }); len(snapshots) != 1 {
		t.Fatalf("the viewer got %d snapshots for one lost link", len(snapshots))
	}

	again := b.view(id)
	until.True(b.t, "a viewer that comes back sees the same", func() bool { return len(again.screen.Open()) == 2 })
	b.deliver(id, state(3, 1, "failed"))
	until.True(b.t, "nothing stays when the agent ends", func() bool { return len(viewer.screen.Open()) == 0 && len(again.screen.Open()) == 0 })
}

func TestASlowViewerHoldsNobodyAndEndsWithTheRightText(t *testing.T) {
	t.Parallel()
	b := newLiveBench(t)
	id := b.startOne().ID
	quick, slow := b.view(id), b.dial(id)
	b.board.Open(writing("1", ""))
	piece := strings.Repeat("a", 4000)
	for number := range 4000 {
		b.board.Append("1", piece+strconv.Itoa(number)+" ")
		if number%200 == 0 {
			until.True(b.t, "the quick viewer keeps up", func() bool {
				return strings.HasSuffix(quick.screen.Text(livetext.Message), piece+strconv.Itoa(number)+" ")
			})
		}
	}
	slow.follow()
	until.True(b.t, "the slow viewer catches up", func() bool {
		return strings.HasSuffix(slow.screen.Text(livetext.Message), piece+"3999 ")
	})
	if err := slow.screen.Fault(); err != nil {
		t.Fatal(err)
	}
	if frames, _ := slow.screen.Frames(); len(frames) > 3000 {
		t.Fatalf("the slow viewer got all %d frames", len(frames))
	}
}

func TestAnOlderNodeShowsNoLiveText(t *testing.T) {
	t.Parallel()
	b := newLiveBench(t)
	id := b.startOne().ID
	b.unlink()
	b.linkWith(map[string]nodelink.Handler{})
	for range 2 {
		if status := websocket.CloseStatus(b.view(id).wait(t)); status != statusNotShown {
			t.Fatalf("the socket closed with %d", status)
		}
	}
}

func TestOnlyAKnownSessionIsShown(t *testing.T) {
	t.Parallel()
	b := newLiveBench(t)
	id := b.startOne().ID
	for path, want := range map[string]int{uuid.NewString(): http.StatusNotFound, "x": http.StatusNotFound} {
		if _, response, err := websocket.Dial(t.Context(), b.address+"/agent-sessions/"+path+"/live", nil); err == nil || response.StatusCode != want {
			t.Errorf("%s was answered with %v", path, response)
		}
	}
	stranger := &websocket.DialOptions{HTTPHeader: http.Header{"Stranger": {"yes"}}}
	if _, response, err := websocket.Dial(t.Context(), b.address+"/agent-sessions/"+id+"/live", stranger); err == nil || response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("a stranger was answered with %v", response)
	}
	viewer := b.view(id)
	b.reads(viewer, "")
	until.True(b.t, "the node is asked", func() bool { now, _ := b.watches(); return now == 1 })
	b.service.live.stop()
	if status := websocket.CloseStatus(viewer.wait(t)); status != websocket.StatusGoingAway {
		t.Fatalf("a hub that stops closes with %d", status)
	}
	if _, response, err := websocket.Dial(t.Context(), b.address+"/agent-sessions/"+id+"/live", nil); err == nil || response.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("a hub that stops answered with %v", response)
	}
}
