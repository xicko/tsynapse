package terminals

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (c *client) wantRoom(count int) {
	c.t.Helper()
	kind, message, err := c.read()
	for err == nil && kind == websocket.MessageBinary && len(message) == 0 {
		kind, message, err = c.read()
	}
	if err != nil || kind != websocket.MessageText {
		c.t.Fatalf("the hub sent %v %q, %v, want room for input", kind, message, err)
	}
	if got := roomIn(c.t, message); got != count {
		c.t.Fatalf("the hub has room for %d bytes, want %d", got, count)
	}
}

func roomIn(t *testing.T, message []byte) int {
	t.Helper()
	var notice inputNotice
	if err := json.Unmarshal(message, &notice); err != nil {
		t.Fatal(err)
	}
	return notice.Input
}

func (c *client) typeWhileItIsShown(text string, room int) error {
	for {
		count := min(room, len(text), smallestRoom)
		if err := c.connection.Write(c.t.Context(), websocket.MessageBinary, []byte(text[:count])); err != nil {
			return err
		}
		text, room = text[count:], room-count
		if len(text) > 0 && room > 0 {
			continue
		}
		kind, message, err := c.read()
		if err != nil {
			return err
		}
		if kind == websocket.MessageText {
			room += roomIn(c.t, message)
		} else if len(message) > 0 {
			shown := fmt.Appendf(nil, `{"acknowledged":%d}`, len(message))
			if err := c.connection.Write(c.t.Context(), websocket.MessageText, shown); err != nil {
				return err
			}
		}
	}
}

func TestALongPasteIntoAProgramThatPrintsMoreThanItReadsArrives(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, shell := rig.open()
	shell.acknowledgeByHand()
	client, _ := rig.joinWithWindow(opened.ID, 8*smallestWindow)
	pasted := numbered(3 * waitingInput)(0)
	go func() { _ = client.typeWhileItIsShown(pasted, waitingInput) }()

	var received strings.Builder
	redrawn := strings.Repeat("x", nodelink.TerminalFrameSize)
	for received.Len() < len(pasted) {
		data := shell.input(t).Data
		received.Write(data)
		for printed := 0; printed < 10*len(data); printed += len(redrawn) {
			shell.mustPrint(t, redrawn)
		}
		shell.acknowledge(t)
	}
	if received.String() != pasted {
		t.Fatal("the pasted text was changed or reordered")
	}
}

func (c *client) showWindow() {
	c.t.Helper()
	for shown := 0; shown < smallestWindow; {
		kind, message, err := c.read()
		if err != nil {
			c.t.Fatalf("after %d of %d bytes: %v", shown, smallestWindow, err)
		}
		if kind == websocket.MessageBinary {
			shown += len(message)
		}
	}
	c.acknowledge(smallestWindow)
}

func TestAnEmptyMessageDoesNotWaitForRoom(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, shell := rig.open()
	shell.acknowledgeByHand()
	client, _ := rig.joinWithWindow(opened.ID, smallestWindow)
	client.send(websocket.MessageBinary, numbered(waitingInput)(0))
	client.send(websocket.MessageBinary, numbered(waitingInput)(0))
	client.send(websocket.MessageBinary, "")
	for range 3 {
		for range smallestWindow / nodelink.TerminalFrameSize {
			shell.mustPrint(t, strings.Repeat("x", nodelink.TerminalFrameSize))
		}
		client.showWindow()
	}
}

func TestTheHubPromisesOnlyTheRoomItHas(t *testing.T) {
	t.Parallel()
	const taken = nodelink.TerminalWindow * inputSize
	rig := newRig(t)
	rig.service.limits = impatient()
	opened, shell := rig.open()
	shell.acknowledgeByHand()
	first, _ := rig.joinWithWindow(opened.ID, smallestWindow)
	first.send(websocket.MessageBinary, numbered(waitingInput)(0))
	shell.waitUntilBlocked(t)
	first.drop()
	rig.waitUntilAlone(opened.ID)

	second, _, err := rig.dialWith(me, opened.ID, "?window=32768")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := second.read(); err != nil {
		t.Fatal(err)
	}
	second.wantRoom(taken)
	second.wantNothingButTests(3)
	for range smallestRoom / inputSize {
		shell.acknowledge(t)
	}
	second.wantRoom(smallestRoom)
	second.wantNothingButTests(3)
}
