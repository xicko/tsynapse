package nodelink

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
)

func holdBody(ctx context.Context, body json.RawMessage, _ *Stream) (any, error) {
	<-ctx.Done()
	return len(body), ctx.Err()
}

func TestAFloodOfLargeRequestsUsesLittleMemory(t *testing.T) {
	const requests, size = 12, 1 << 20
	client := connectClient(t, map[string]Handler{MethodAgentEvents: holdBody})
	allowed := limitsOf(MethodAgentEvents).bytes / size
	body := text(size)
	before := heldMemory()

	refused := make(chan struct{})
	go func() {
		defer close(refused)
		for range requests - allowed {
			if answer, err := client.read(); err != nil || answer.Error == nil || answer.Error.Code != CodeUnavailable {
				t.Errorf("answer = %+v, %v, want unavailable", answer, err)
			}
		}
	}()
	for number := range requests {
		client.request(number, MethodAgentEvents, body)
	}
	until.Received(t, refused)
	if held := heldMemory() - before; held > limitsOf(MethodAgentEvents).bytes+2*size {
		t.Fatalf("%d MiB are held after %d MiB were sent", held>>20, requests*size>>20)
	}
	runtime.KeepAlive(body)
}

func TestARequestWithARepeatedBodyIsCountedInFull(t *testing.T) {
	const size = 1 << 20
	client := connectClient(t, map[string]Handler{MethodAgentEvents: holdBody})
	allowed := limitsOf(MethodAgentEvents).bytes / size
	for number := range allowed + 1 {
		client.sendRepeated(`{"kind":"request","id":"n`+strconv.Itoa(number)+`","method":"`+MethodAgentEvents+`"`, text(size))
	}
	if answer := client.answer(); answer.ID != "n"+strconv.Itoa(allowed) || answer.Error == nil || answer.Error.Code != CodeUnavailable {
		t.Fatalf("answer = %+v, want a refusal of the last request", answer)
	}
}

func TestAFloodOfSmallRequestsStartsFewHandlers(t *testing.T) {
	const requests = 2000
	client := connectClient(t, map[string]Handler{MethodAgentEvents: holdBody})
	before := runtime.NumGoroutine()
	go func() {
		methods := []string{MethodAgentEvents, "no.such"}
		for number := range 2 * requests {
			if client.write(frame{Kind: kindRequest, ID: strconv.Itoa(number), Method: methods[number%2]}) != nil {
				return
			}
		}
	}()
	most := 0
	for range 2*requests - limitsOf(MethodAgentEvents).requests {
		if answer := client.answer(); answer.Error == nil {
			t.Fatalf("answer = %+v, want a refusal", answer)
		}
		most = max(most, runtime.NumGoroutine()-before)
	}
	if allowed := 4 * limitsOf(MethodAgentEvents).requests; most > allowed {
		t.Fatalf("%d goroutines were started, want at most %d", most, allowed)
	}
}

func TestASenderWhoNeverReadsLosesTheLink(t *testing.T) {
	withoutBuffers(t, map[string]Handler{MethodAgentEvents: holdBody}, func(t *testing.T, client *client) {
		methods := []string{MethodAgentEvents, "no.such"}
		sent := 0
		for client.write(frame{Kind: kindRequest, ID: "n" + strconv.Itoa(sent), Method: methods[sent%2]}) == nil {
			sent++
		}
		client.wantEnd(errFlooded)
		if sent < refusalLimit || sent > 2*refusalLimit {
			t.Fatalf("the link took %d requests, want about %d", sent, refusalLimit)
		}
	})
}

func TestAnswersNobodyReadsUseLittleMemory(t *testing.T) {
	quick := func(context.Context, json.RawMessage, *Stream) (any, error) { return struct{}{}, nil }
	withoutBuffers(t, map[string]Handler{MethodBatteryReport: quick}, func(t *testing.T, client *client) {
		const requests, size = 5, 1 << 20
		body := text(size)
		before := heldMemory()
		for number := range requests {
			client.request(number, MethodBatteryReport, body)
		}
		synctest.Wait()
		if held := heldMemory() - before; held > 2*size {
			t.Fatalf("%d MiB are held after %d MiB were sent", held>>20, requests*size>>20)
		}
		room := client.peer.rooms[MethodBatteryReport]
		for number := range 4 * answerLimit {
			if number%room.limits.requests == 0 {
				synctest.Wait()
			}
			client.request(requests+number, MethodBatteryReport, nil)
		}
		synctest.Wait()
		if most := answerLimit + room.limits.requests; room.running != 0 || room.answering < answerLimit || room.answering > most {
			t.Fatalf("%d requests run and %d answers wait, want 0 and from %d to %d", room.running, room.answering, answerLimit, most)
		}
		runtime.KeepAlive(body)
	})
}

func TestLargeAnswersNobodyReadsUseLittleMemory(t *testing.T) {
	const size = 1 << 20
	body := text(size)
	large := func(context.Context, json.RawMessage, *Stream) (any, error) { return body, nil }
	withoutBuffers(t, map[string]Handler{MethodAgentSync: large}, func(t *testing.T, client *client) {
		allowed := limitsOf(MethodAgentSync).bytes
		requests := 3 * allowed / size
		before := heldMemory()
		for number := range requests {
			client.request(number, MethodAgentSync, nil)
			synctest.Wait()
		}
		if held := heldMemory() - before; held > allowed+2*size {
			t.Fatalf("%d MiB are held after %d requests with an answer of 1 MiB", held>>20, requests)
		}
		if waiting := client.peer.rooms[MethodAgentSync].answering; waiting < allowed/size {
			t.Fatalf("%d answers wait, want at least %d", waiting, allowed/size)
		}
	})
	runtime.KeepAlive(body)
}

func TestBothSidesCanFloodEachOther(t *testing.T) {
	busy := func(_ context.Context, body json.RawMessage, _ *Stream) (any, error) {
		<-time.After(time.Millisecond)
		return len(body), nil
	}
	var approvals gate
	hubHandlers := map[string]Handler{MethodAgentEvents: busy, MethodAgentApproval: approvals.handle}
	nodeHandlers := map[string]Handler{MethodAgentSend: busy, MethodTerminalOpen: echoTerminal}
	withoutBuffers(t, hubHandlers, func(t *testing.T, client *client) {
		approvals.open = make(chan struct{})
		hub, node := client.peer, client.join(nodeHandlers)
		terminal := openTerminal(t, hub)
		approval, err := node.Open(t.Context(), MethodAgentApproval, AgentApproval{ID: "a"})
		if err != nil {
			t.Fatal(err)
		}
		const callers = 500
		var answered, refused atomic.Int64
		var flood sync.WaitGroup
		for method, caller := range map[string]*Peer{MethodAgentEvents: node, MethodAgentSend: hub} {
			for range callers {
				flood.Go(func() {
					switch err := caller.Call(t.Context(), method, text(1<<10), nil); {
					case err == nil:
						answered.Add(1)
					case HasCode(err, CodeUnavailable):
						refused.Add(1)
					default:
						t.Errorf("%s = %v", method, err)
					}
				})
			}
		}
		terminal.exchange(t, 20)
		flood.Wait()
		if answered.Load() == 0 || refused.Load() == 0 {
			t.Fatalf("%d requests were answered and %d refused, want some of both", answered.Load(), refused.Load())
		}
		terminal.exchange(t, 20)
		close(approvals.open)
		var asked AgentApproval
		if err := approval.Result(t.Context(), &asked); err != nil || asked.ID != "a" {
			t.Fatalf("the approval got %+v, %v", asked, err)
		}
	})
}

func TestAFullLinkEndsAtOnce(t *testing.T) {
	client := connectClient(t, map[string]Handler{MethodAgentApproval: untilCancelled})
	for number := range 2 * limitsOf(MethodAgentApproval).requests {
		client.request(number, MethodAgentApproval, nil)
	}
	stream, err := client.peer.Open(t.Context(), MethodAgentStop, AgentStop{})
	if err != nil {
		t.Fatal(err)
	}
	_ = client.connection.CloseNow()
	client.wantEnd(nil)
	if err := stream.Result(t.Context(), nil); !errors.Is(err, ErrDisconnected) {
		t.Fatalf("Result() = %v, want ErrDisconnected", err)
	}
	if _, err := client.peer.Open(t.Context(), MethodAgentStop, AgentStop{}); !errors.Is(err, ErrNeverSent) {
		t.Fatalf("Open() = %v on a link that ended, want ErrNeverSent", err)
	}
	if left := len(client.peer.serving); left != 0 {
		t.Fatalf("%d requests are still served", left)
	}
}

func TestABrokenFrameEndsTheLink(t *testing.T) {
	long := strings.Repeat("a", nameLimit+1)
	for name, broken := range map[string]struct {
		frame frame
		want  error
	}{
		"a repeated id": {frame{Kind: kindRequest, ID: "n1", Method: MethodAgentEvents}, errRepeatedID},
		"a long id":     {frame{Kind: kindRequest, ID: long, Method: MethodAgentEvents}, errLongName},
		"a long method": {frame{Kind: kindRequest, ID: "n2", Method: long}, errLongName},
		"long data":     {frame{Kind: kindData, ID: long}, errLongName},
	} {
		t.Run(name, func(t *testing.T) {
			client := connectClient(t, map[string]Handler{MethodAgentEvents: holdBody})
			client.request(1, MethodAgentEvents, nil)
			client.send(broken.frame)
			client.wantEnd(broken.want)
		})
	}
}

func heldMemory() int {
	var stats runtime.MemStats
	runtime.GC()
	runtime.GC()
	runtime.ReadMemStats(&stats)
	return int(stats.HeapAlloc)
}

func TestACallOnABrokenLinkSaysThatTheOtherSideIsAway(t *testing.T) {
	client := connectClient(t, nil)
	_ = client.connection.CloseNow()
	broken := NewPeer(client.connection, "n", nil, slog.New(slog.DiscardHandler))
	if _, err := broken.Open(t.Context(), MethodAgentStop, AgentStop{}); !errors.Is(err, ErrDisconnected) || errors.Is(err, ErrNeverSent) {
		t.Fatalf("Open() = %v before anybody noticed that the link ended, want ErrDisconnected", err)
	}
}
