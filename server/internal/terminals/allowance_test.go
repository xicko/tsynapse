package terminals

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/scrollback"
)

func (r *rig) joinWithWindow(id string, window int) (*client, replay) {
	r.t.Helper()
	joined, _, err := r.dialWith(me, id, fmt.Sprintf("?window=%d", window))
	if err != nil {
		r.t.Fatal(err)
	}
	kind, message, err := joined.read()
	if err != nil || kind != websocket.MessageText {
		r.t.Fatalf("the socket began with %v %q, %v, want the replay notice", kind, message, err)
	}
	var notice replayNotice
	if err := json.Unmarshal(message, &notice); err != nil {
		r.t.Fatal(err)
	}
	joined.wantRoom(waitingInput)
	joined.reports = window == largestWindow
	return joined, notice.Replay
}

func (c *client) acknowledge(count int) {
	c.t.Helper()
	c.send(websocket.MessageText, fmt.Sprintf(`{"acknowledged":%d}`, count))
}

func (c *client) wantNothingButTests(count int) {
	c.t.Helper()
	for range count {
		kind, message, err := c.read()
		if err != nil || kind != websocket.MessageBinary || len(message) != 0 {
			c.t.Fatalf("the hub sent %v and %d bytes, %v, want only tests of the connection", kind, len(message), err)
		}
	}
}

func (r *rig) runImpatiently() {
	r.t.Helper()
	r.run(time.Minute, 50*time.Millisecond, patience)
}

func TestOutputWaitsForAcknowledgements(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	rig.runImpatiently()
	opened, shell := rig.open()
	client, _ := rig.joinWithWindow(opened.ID, smallestWindow)
	printed := shell.printUntilBlocked(t, numbered(nodelink.TerminalFrameSize))
	client.waitForBytes(smallestWindow)
	client.wantNothingButTests(5)

	client.acknowledge(1000)
	client.waitForBytes(smallestWindow + 1000)
	client.wantNothingButTests(5)

	for client.shown.Len() < len(printed) {
		before := client.shown.Len()
		client.acknowledge(1000)
		client.waitForBytes(min(before+1000, len(printed)))
	}
	if client.shown.String() != printed {
		t.Fatal("the output arrived out of order")
	}
}

func TestLittleOutputWaitsInTheHubForASlowScreen(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	rig.runImpatiently()
	opened, shell := rig.open()
	rig.joinWithWindow(opened.ID, smallestWindow)
	printed := shell.printUntilBlocked(t, numbered(nodelink.TerminalFrameSize))
	const most = nodelink.TerminalOutputAhead * nodelink.TerminalFrameSize
	if len(printed) > most {
		t.Fatalf("%d bytes are on their way to a screen that stands still, want at most %d", len(printed), most)
	}
}

func TestTheExitCodeWaitsForTheOutputBeforeIt(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	rig.runImpatiently()
	opened, shell := rig.open()
	client, _ := rig.joinWithWindow(opened.ID, smallestWindow)
	output := numbered(smallestWindow + nodelink.TerminalFrameSize)(0)
	for sent := 0; sent < len(output); sent += nodelink.TerminalFrameSize {
		shell.mustPrint(t, output[sent:sent+nodelink.TerminalFrameSize])
	}
	shell.exit <- 7
	client.waitForBytes(smallestWindow)
	client.wantNothingButTests(5)

	client.acknowledge(smallestWindow)
	client.waitForBytes(len(output))
	client.wantExit(7)
	if client.shown.String() != output {
		t.Fatal("some output was lost before the exit code")
	}
}

func TestASocketCannotAcknowledgeWhatItDidNotReceive(t *testing.T) {
	t.Parallel()
	for name, message := range map[string]string{
		"too much":     `{"acknowledged":6}`,
		"nothing":      `{"acknowledged":0}`,
		"less":         `{"acknowledged":-1}`,
		"not a number": `{"acknowledged":"5"}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			rig := newRig(t)
			opened, shell := rig.open()
			client, _ := rig.joinWithWindow(opened.ID, smallestWindow)
			shell.mustPrint(t, "hello")
			client.waitFor("hello")
			client.send(websocket.MessageText, message)
			client.wantClosed(websocket.StatusPolicyViolation)
			shell.wantOpen(t)
		})
	}
	t.Run("without a window", func(t *testing.T) {
		t.Parallel()
		rig := newRig(t)
		opened, shell := rig.open()
		client := rig.join(opened.ID)
		shell.mustPrint(t, "hello")
		client.waitFor("hello")
		client.acknowledge(5)
		client.wantClosed(websocket.StatusPolicyViolation)
	})
}

func TestTheWindowHasLimits(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, _ := rig.open()
	for window, want := range map[string]int{
		"":                                 http.StatusBadRequest,
		"many":                             http.StatusBadRequest,
		"-1":                               http.StatusBadRequest,
		"0":                                http.StatusBadRequest,
		fmt.Sprint(smallestWindow - 1):     http.StatusBadRequest,
		fmt.Sprint(largestWindow + 1):      http.StatusBadRequest,
		"99999999999999999999999999999999": http.StatusBadRequest,
		fmt.Sprint(smallestWindow):         http.StatusSwitchingProtocols,
		fmt.Sprint(largestWindow):          http.StatusSwitchingProtocols,
	} {
		_, status, _ := rig.dialWith(me, opened.ID, "?window="+window)
		if status != want {
			t.Errorf("a window of %q answered %d, want %d", window, status, want)
		}
	}
}

func TestTheReplayNoticeNamesWhatWasSeenBefore(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, shell := rig.open()
	shell.mustPrint(t, "before anybody looked")
	first, notice := rig.joinWithWindow(opened.ID, smallestWindow)
	if want := (replay{Complete: true}); notice != want {
		t.Fatalf("the first socket was told %+v, want %+v", notice, want)
	}
	first.waitFor("before anybody looked")
	first.drop()
	rig.waitUntilAlone(opened.ID)

	shell.mustPrint(t, " and after")
	second, notice := rig.joinWithWindow(opened.ID, largestWindow)
	if want := (replay{Bytes: len("before anybody looked"), Complete: true}); notice != want {
		t.Fatalf("the second socket was told %+v, want %+v", notice, want)
	}
	second.waitFor("before anybody looked and after")

	long := strings.Repeat("x", nodelink.TerminalFrameSize)
	for range scrollback.Size/len(long) + 1 {
		shell.mustPrint(t, long)
		second.waitForBytes(second.shown.Len() + len(long))
	}
	second.drop()
	rig.waitUntilAlone(opened.ID)
	third, notice := rig.joinWithWindow(opened.ID, largestWindow)
	if want := (replay{Bytes: scrollback.Size}); notice != want {
		t.Fatalf("the third socket was told %+v, want %+v", notice, want)
	}
	third.waitForBytes(scrollback.Size)
}
