//go:build darwin || linux

package agent

import (
	"io"
	"os"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func countMessages(events []nodelink.AgentEvent) int {
	count := 0
	for _, event := range events {
		if event.Kind == "message" {
			count++
		}
	}
	return count
}

func TestNothingIsLostWhenAnAgentEndsWithoutALink(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	b.unlink()
	const written = outboxEvents + 200
	id := b.start(b.request(claudeName, b.computer.Folder("app"), "flood "+strconv.Itoa(written)+"\ncrash boom"))
	running := b.executor.find(id)
	until.Received(t, running.process.exited)
	time.Sleep(drainTimeout + time.Second)
	b.link()
	events := b.waitForState(id, stateFailed)
	wantInOrder(t, events)
	if count := countMessages(events); count != written {
		t.Fatalf("%d of %d messages arrived", count, written)
	}
}

func TestAStopWithoutRoomForTheOutputSaysSo(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	b.unlink()
	id := b.start(b.request(claudeName, b.computer.Folder("app"), "flood 20000"))
	running := b.executor.find(id)
	grown := time.Now()
	for waiting := 0; waiting < outboxEvents; time.Sleep(10 * time.Millisecond) {
		running.box.mutex.Lock()
		before := waiting
		waiting = len(running.box.pending)
		running.box.mutex.Unlock()
		if waiting > before {
			grown = time.Now()
		}
		if time.Since(grown) > until.Patience() {
			t.Fatalf("the outbox stopped growing at %d events", waiting)
		}
	}
	if err := b.call(nodelink.MethodAgentStop, nodelink.AgentStop{SessionID: id, Run: 1}, nil); err != nil {
		t.Fatal(err)
	}
	b.link()
	lines := outline(b.waitForState(id, stateStopped))
	if !slices.Contains(lines, "error "+missingReason) {
		t.Fatalf("the gap is not visible, the session ends with %q", lines[len(lines)-2:])
	}
}

func TestAnOpenOutputDoesNotHoldTheSession(t *testing.T) {
	t.Parallel()
	for name, writes := range map[string]bool{"silent": false, "talking": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			output, held, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = held.Close() }()
			left := &process{output: output, drained: make(chan struct{})}
			go left.read(io.Discard)
			if writes {
				go func() {
					for err := error(nil); err == nil; <-time.After(time.Millisecond) {
						_, err = held.WriteString("still here\n")
					}
				}()
			}
			ended := make(chan struct{})
			go func() {
				defer close(ended)
				left.drain()
			}()
			select {
			case <-ended:
			case <-time.After(2 * drainTimeout):
				t.Fatal("the session waits for a process that is not its own")
			}
		})
	}
}
