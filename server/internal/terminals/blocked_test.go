package terminals

import (
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (c *client) paste(message string, times int) {
	go func() {
		for range times {
			if c.connection.Write(c.t.Context(), websocket.MessageBinary, []byte(message)) != nil {
				return
			}
		}
	}()
}

func (s *shell) waitUntilBlocked(t *testing.T) {
	t.Helper()
	waitUntil(t, "the window is full", func() bool { return len(s.inputs) == nodelink.TerminalWindow })
}

func (s *shell) acknowledge(t *testing.T) {
	t.Helper()
	if err := s.stream.Send(t.Context(), nodelink.TerminalOutput{Acknowledged: 1}); err != nil {
		t.Fatal(err)
	}
}

func TestALostSocketIsNoticedWhileItsInputIsBlocked(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		message string
		times   int
		leave   func(*client)
	}{
		"a dropped paste":         {numbered(messageLimit)(0), 1, (*client).drop},
		"many dropped pastes":     {numbered(messageLimit)(0), 16, (*client).drop},
		"many silent pastes":      {numbered(messageLimit)(0), 16, func(*client) {}},
		"a held key, then a drop": {"x", 20_000, (*client).drop},
		"a paste, then a goodbye": {numbered(messageLimit)(0), 1, func(client *client) {
			_ = client.connection.Close(websocket.StatusNormalClosure, "")
		}},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			rig := newRig(t)
			rig.service.limits = limits{grace: 300 * time.Millisecond, ping: 50 * time.Millisecond, silence: 300 * time.Millisecond}
			opened, shell := rig.open()
			shell.acknowledgeByHand()
			client := rig.join(opened.ID)
			client.paste(testCase.message, testCase.times)
			waitUntil(t, "input arrives", func() bool { return len(shell.inputs) > 0 })
			time.Sleep(100 * time.Millisecond)
			testCase.leave(client)
			shell.wantClosed(t)
			waitUntil(t, "the socket's handler ended", func() bool { return rig.sockets.Load() == 0 })
		})
	}
}

func TestASlowProgramKeepsItsSocket(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	rig.service.limits = limits{grace: time.Minute, ping: 50 * time.Millisecond, silence: 4 * time.Second}
	opened, shell := rig.open()
	shell.acknowledgeByHand()
	client := rig.join(opened.ID)
	ended := make(chan error, 1)
	go func() {
		_, _, err := client.read()
		for err == nil {
			_, _, err = client.read()
		}
		ended <- err
	}()
	const times = 4
	pasted := numbered(messageLimit)(0)
	client.paste(pasted, times)

	var received strings.Builder
	for slowUntil := time.Now().Add(6 * time.Second); received.Len() < times*len(pasted); {
		received.Write(shell.input(t).Data)
		shell.acknowledge(t)
		if time.Now().Before(slowUntil) {
			time.Sleep(10 * time.Millisecond)
		}
	}
	if received.String() != strings.Repeat(pasted, times) {
		t.Fatal("the pasted text was changed or reordered")
	}
	select {
	case err := <-ended:
		t.Fatalf("the socket ended with %v", err)
	default:
	}
}

func TestAReplacedSocketCannotTypeAnyMore(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, shell := rig.open()
	shell.acknowledgeByHand()
	first := rig.join(opened.ID)
	first.paste(strings.Repeat("a", messageLimit), 16)
	shell.waitUntilBlocked(t)

	second := rig.join(opened.ID)
	waitUntil(t, "the first socket's handler ended", func() bool { return rig.sockets.Load() == 1 })
	second.send(websocket.MessageBinary, "SECOND")

	var received strings.Builder
	for !strings.HasSuffix(received.String(), "SECOND") {
		received.Write(shell.input(t).Data)
		shell.acknowledge(t)
	}
	if text := strings.TrimSuffix(received.String(), "SECOND"); text != strings.Repeat("a", len(text)) {
		t.Fatal("the new input arrived in the middle of the old")
	}
	time.Sleep(100 * time.Millisecond)
	if len(shell.inputs) != 0 {
		t.Fatalf("the first socket still types, for example %q", shell.input(t).Data[:1])
	}
}

func TestOutputDoesNotWaitForAnAnswerToTheTest(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	rig.service.limits = limits{grace: time.Minute, ping: 100 * time.Millisecond, silence: 8 * time.Second}
	opened, shell := rig.open()
	shell.acknowledgeByHand()
	client := rig.join(opened.ID)
	time.Sleep(400 * time.Millisecond)
	client.paste(numbered(messageLimit)(0), 3)
	shell.waitUntilBlocked(t)

	printed := time.Now()
	shell.mustPrint(t, "output")
	client.waitFor("output")
	if waited := time.Since(printed); waited > 2*time.Second {
		t.Fatalf("the output arrived after %s", waited)
	}
}

func TestTheHubHoldsALimitedAmountOfInput(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, shell := rig.open()
	shell.acknowledgeByHand()
	rig.join(opened.ID).paste(numbered(messageLimit)(0), 16)
	found, err := rig.service.find(me, opened.ID)
	if err != nil {
		t.Fatal(err)
	}
	waiting := func() int {
		found.mutex.Lock()
		defer found.mutex.Unlock()
		return len(found.typed)
	}
	waitUntil(t, "the input is full", func() bool { return waiting() >= waitingInput })
	time.Sleep(500 * time.Millisecond)
	if got := waiting(); got >= waitingInput+messageLimit {
		t.Fatalf("%d bytes of input wait in the hub, want less than %d", got, waitingInput+messageLimit)
	}
}

func TestANewSizeDoesNotWaitBehindBlockedInput(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, shell := rig.open()
	shell.acknowledgeByHand()
	client := rig.join(opened.ID)
	client.send(websocket.MessageBinary, numbered(messageLimit)(0))
	shell.waitUntilBlocked(t)
	client.send(websocket.MessageText, `{"columns":90,"rows":30}`)
	client.send(websocket.MessageText, `{"columns":120,"rows":40}`)
	found, err := rig.service.find(me, opened.ID)
	if err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "the last size arrived at the hub", func() bool {
		found.mutex.Lock()
		defer found.mutex.Unlock()
		return found.resized != nil && *found.resized == windowSize{Columns: 120, Rows: 40}
	})

	for range nodelink.TerminalWindow {
		shell.input(t)
	}
	shell.acknowledge(t)
	if got := shell.input(t); got.Columns != 120 || got.Rows != 40 || len(got.Data) != 0 {
		t.Fatalf("the shell received %d bytes and the size %dx%d, want only the last size", len(got.Data), got.Columns, got.Rows)
	}
	shell.acknowledge(t)
	if got := shell.input(t); len(got.Data) != inputSize || got.Columns != 0 {
		t.Fatalf("the shell received %d bytes and the size %dx%d, want the rest of the paste", len(got.Data), got.Columns, got.Rows)
	}
}

func TestAReplacedSocketIsToldSoWhileItTypes(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, shell := rig.open()
	client := rig.join(opened.ID)
	client.send(websocket.MessageBinary, "before")
	if got := shell.input(t); string(got.Data) != "before" {
		t.Fatalf("the shell received %q", got.Data)
	}
	found, err := rig.service.find(me, opened.ID)
	if err != nil {
		t.Fatal(err)
	}
	replaced, refusal := found.attach(newViewer(found, nil, defaultLimits, arrival{}))
	if refusal != nil || replaced == nil {
		t.Fatal("the socket was not replaced")
	}
	client.send(websocket.MessageBinary, "after")
	client.send(websocket.MessageText, `{"columns":90,"rows":30}`)
	time.Sleep(100 * time.Millisecond)
	replaced.dismiss(statusReplaced, "the terminal was opened elsewhere")
	client.wantClosed(statusReplaced)
	if len(shell.inputs) != 0 {
		t.Fatalf("the replaced socket still reached the shell with %+v", shell.input(t))
	}
}
