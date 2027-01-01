package nodelink

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"
)

type gate struct {
	running atomic.Int64
	most    atomic.Int64
	open    chan struct{}
}

func newGate() *gate {
	return &gate{open: make(chan struct{})}
}

func (g *gate) handle(ctx context.Context, body json.RawMessage, _ *Stream) (any, error) {
	running := g.running.Add(1)
	defer g.running.Add(-1)
	for most := g.most.Load(); running > most && !g.most.CompareAndSwap(most, running); most = g.most.Load() {
		continue
	}
	select {
	case <-g.open:
		return body, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (g *gate) fill(t *testing.T, caller *Peer, method string) []*Stream {
	t.Helper()
	streams := make([]*Stream, limitsOf(method).requests)
	for index := range streams {
		stream, err := caller.Open(t.Context(), method, struct{}{})
		if err != nil {
			t.Fatal(err)
		}
		streams[index] = stream
	}
	until.True(t, method+" is full", func() bool { return int(g.running.Load()) == len(streams) })
	return streams
}

func TestRequestsBeyondTheLimitAreRefused(t *testing.T) {
	for _, method := range []string{MethodAgentEvents, MethodAgentApproval, MethodTerminalOpen, "future.method"} {
		t.Run(method, func(t *testing.T) {
			gate := newGate()
			hub, _ := connect(t, nil, map[string]Handler{method: gate.handle})
			limit := limitsOf(method).requests
			const extra = 300
			var answered, refused atomic.Int64
			var group sync.WaitGroup
			for range limit + extra {
				group.Go(func() {
					switch err := hub.Call(t.Context(), method, "a", nil); {
					case err == nil:
						answered.Add(1)
					case HasCode(err, CodeUnavailable):
						refused.Add(1)
					default:
						t.Errorf("Call() = %v", err)
					}
				})
			}
			until.True(t, "the extra requests are refused", func() bool { return refused.Load() == extra })
			close(gate.open)
			group.Wait()
			if answered.Load() != int64(limit) || gate.most.Load() != int64(limit) {
				t.Fatalf("%d requests were answered and %d ran at once, want %d", answered.Load(), gate.most.Load(), limit)
			}
		})
	}
}

func TestAnAnswerMakesRoomAtOnce(t *testing.T) {
	gate := newGate()
	hub, _ := connect(t, nil, map[string]Handler{
		MethodADBRun: func(ctx context.Context, body json.RawMessage, stream *Stream) (any, error) {
			if string(body) == `"quick"` {
				return struct{}{}, nil
			}
			return gate.handle(ctx, body, stream)
		},
	})
	waiting := gate.fill(t, hub, MethodADBRun)
	if err := hub.Call(t.Context(), MethodADBRun, "quick", nil); !HasCode(err, CodeUnavailable) {
		t.Fatalf("Call() = %v while the method is full, want unavailable", err)
	}
	waiting[0].Close()
	until.True(t, "a cancelled request makes room", func() bool {
		return hub.Call(t.Context(), MethodADBRun, "quick", nil) == nil
	})
	for range 500 {
		if err := hub.Call(t.Context(), MethodADBRun, "quick", nil); err != nil {
			t.Fatalf("Call() = %v right after an answer", err)
		}
	}
}

func TestEveryEndingMakesRoom(t *testing.T) {
	leave := func(stream *Stream) { stream.Close() }
	overflow := func(stream *Stream) { _ = stream.Send(t.Context(), text(limitsOf(MethodWakeSend).backlog+1)) }
	wait := func(*Stream) {}
	endings := map[string]struct {
		handle Handler
		end    func(*Stream)
	}{
		"an answer":           {func(context.Context, json.RawMessage, *Stream) (any, error) { return struct{}{}, nil }, wait},
		"an error":            {func(context.Context, json.RawMessage, *Stream) (any, error) { return nil, errors.New("broken") }, wait},
		"an unusable answer":  {func(context.Context, json.RawMessage, *Stream) (any, error) { return make(chan int), nil }, wait},
		"a caller who leaves": {untilCancelled, leave},
		"too much data":       {untilCancelled, overflow},
	}
	for name, ending := range endings {
		t.Run(name, func(t *testing.T) {
			hub, node := connect(t, nil, map[string]Handler{MethodWakeSend: ending.handle})
			for range limitsOf(MethodWakeSend).requests + 1 {
				stream, err := hub.Open(t.Context(), MethodWakeSend, text(1<<10))
				if err != nil {
					t.Fatal(err)
				}
				ending.end(stream)
				_ = stream.Result(t.Context(), nil)
			}
			room := node.rooms[MethodWakeSend]
			until.True(t, "the room is empty again", func() bool {
				room.mutex.Lock()
				defer room.mutex.Unlock()
				return room.running == 0 && room.bytes == 0 && room.answering == 0
			})
		})
	}
}

func TestAFullMethodDoesNotHoldUpOthers(t *testing.T) {
	approvals, events, commands, starts := newGate(), newGate(), newGate(), newGate()
	quick := func(context.Context, json.RawMessage, *Stream) (any, error) { return struct{}{}, nil }
	hub, node := connect(t, map[string]Handler{
		MethodAgentApproval: approvals.handle,
		MethodAgentEvents:   events.handle,
		MethodAgentSync:     quick,
		MethodBatteryReport: quick,
	}, map[string]Handler{
		MethodADBRun:       commands.handle,
		MethodAgentStart:   starts.handle,
		MethodAgentStop:    quick,
		MethodTerminalOpen: echoTerminal,
	})
	terminal := openTerminal(t, hub)
	asked := approvals.fill(t, node, MethodAgentApproval)
	events.fill(t, node, MethodAgentEvents)
	commands.fill(t, hub, MethodADBRun)
	starts.fill(t, hub, MethodAgentStart)

	refusals := map[string]*Peer{MethodAgentApproval: node, MethodAgentEvents: node, MethodADBRun: hub, MethodAgentStart: hub}
	for method, caller := range refusals {
		if err := caller.Call(t.Context(), method, struct{}{}, nil); !HasCode(err, CodeUnavailable) {
			t.Errorf("%s = %v while it is full, want unavailable", method, err)
		}
	}
	others := map[string]*Peer{MethodAgentSync: node, MethodBatteryReport: node, MethodAgentStop: hub}
	for method, caller := range others {
		if err := caller.Call(t.Context(), method, struct{}{}, nil); err != nil {
			t.Errorf("%s = %v while other methods are full", method, err)
		}
	}
	terminal.exchange(t, 200)
	openTerminal(t, hub).exchange(t, 200)
	close(approvals.open)
	for _, approval := range asked {
		if err := approval.Result(t.Context(), nil); err != nil {
			t.Fatalf("an approval that waited got %v", err)
		}
	}
}

func TestTheLimitsFitWhatTheFeaturesSend(t *testing.T) {
	const waitingApprovals, approvalBody, agentsPerNode, longestPrompt = 200, 128 << 10, 20, 600 << 10
	for _, method := range []string{
		MethodHello, MethodBatteryReport, MethodAgentEvents, MethodAgentApproval, MethodAgentSync, MethodWakeSend, MethodADBDevices,
		MethodADBConnect, MethodADBRun, MethodTerminalOpen, MethodAgentStart, MethodAgentSend, MethodAgentStop, MethodAgentList,
		MethodAgentFolders, MethodTerminalFolders, MethodFileSearch,
	} {
		if limits := limitsOf(method); limits.bytes < readLimit || limits.requests < agentsPerNode {
			t.Errorf("%s has the limits %+v, which refuse a single large request or one for every agent", method, limits)
		}
	}
	if limits := limitsOf(MethodAgentApproval); limits.requests < waitingApprovals || limits.bytes < waitingApprovals*approvalBody {
		t.Errorf("%+v refuses approvals that the hub lets wait", limits)
	}
	if limits := limitsOf(MethodAgentStart); limits.bytes < agentsPerNode*longestPrompt {
		t.Errorf("%+v refuses to start all agents with a long prompt", limits)
	}
	output, err := json.Marshal(TerminalOutput{Data: make([]byte, TerminalFrameSize), Acknowledged: TerminalWindow})
	if err != nil {
		t.Fatal(err)
	}
	if limits := limitsOf(MethodTerminalOpen); limits.backlog < TerminalWindow*len(output) {
		t.Errorf("%+v does not hold a full window of output", limits)
	}
}

func TestPicturesOfACameraWaitForTheHub(t *testing.T) {
	picture := CameraOutput{Picture: make([]byte, CameraPictureLimit)}
	sent := make(chan error, 1)
	hub, _ := connect(t, nil, map[string]Handler{
		MethodCameraWatch: func(ctx context.Context, _ json.RawMessage, stream *Stream) (any, error) {
			sent <- errors.Join(stream.Send(ctx, picture), stream.Send(ctx, picture))
			return struct{}{}, nil
		},
	})
	stream, err := hub.Open(t.Context(), MethodCameraWatch, struct{}{})
	if err != nil {
		t.Fatal(err)
	}
	if err := until.Received(t, sent); err != nil {
		t.Fatalf("the pictures cannot be sent: %v", err)
	}
	if err := stream.Result(t.Context(), nil); err != nil {
		t.Fatalf("Result() = %v", err)
	}
	for range 2 {
		var got CameraOutput
		if err := stream.Receive(t.Context(), &got); err != nil || len(got.Picture) != CameraPictureLimit {
			t.Fatalf("the hub gets %d bytes, %v", len(got.Picture), err)
		}
	}
}

type terminal struct {
	stream *Stream
	next   int
}

func echoTerminal(ctx context.Context, _ json.RawMessage, stream *Stream) (any, error) {
	for {
		var typed TerminalInput
		if err := stream.Receive(ctx, &typed); err != nil {
			return nil, err
		}
		if err := stream.Send(ctx, TerminalOutput{Data: typed.Data, Acknowledged: 1}); err != nil {
			return nil, err
		}
	}
}

func openTerminal(t *testing.T, hub *Peer) *terminal {
	t.Helper()
	stream, err := hub.Open(t.Context(), MethodTerminalOpen, TerminalOpen{Columns: 80, Rows: 24})
	if err != nil {
		t.Fatal(err)
	}
	return &terminal{stream: stream}
}

func (o *terminal) exchange(t *testing.T, count int) {
	t.Helper()
	for range count {
		o.next++
		typed := []byte{byte(o.next), byte(o.next >> 8)}
		var shown TerminalOutput
		if err := o.stream.Send(t.Context(), TerminalInput{Data: typed}); err != nil {
			t.Fatal(err)
		}
		if err := o.stream.Receive(t.Context(), &shown); err != nil || string(shown.Data) != string(typed) {
			t.Fatalf("the terminal showed %v, %v, want %v", shown.Data, err, typed)
		}
	}
}
