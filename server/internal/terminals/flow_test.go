package terminals

import (
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/scrollback"
	"github.com/xicko/tsynapse/server/internal/until"
)

func TestASlowReaderHoldsTheShellBack(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, shell := rig.open()
	client := rig.join(opened.ID)
	printed := shell.printUntilBlocked(t, numbered(nodelink.TerminalFrameSize))
	if got := client.waitForBytes(len(printed)); got != printed {
		t.Fatalf("the client received %d bytes, want all %d in order", len(got), len(printed))
	}
	shell.exit <- 0
	client.wantExit(0)
}

func TestABusyShellHoldsTheInputBack(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, shell := rig.open()
	shell.acknowledgeByHand()
	client := rig.join(opened.ID)
	pasted := numbered(messageLimit)(0)
	client.send(websocket.MessageBinary, pasted)
	shell.waitUntilBlocked(t)
	time.Sleep(100 * time.Millisecond)
	if got := len(shell.inputs); got != nodelink.TerminalWindow {
		t.Fatalf("%d input frames arrived, want %d until some are acknowledged", got, nodelink.TerminalWindow)
	}
	shell.mustPrint(t, "output still flows")
	client.waitFor("output still flows")

	var received strings.Builder
	for received.Len() < len(pasted) {
		received.Write(shell.input(t).Data)
		shell.acknowledge(t)
	}
	if received.String() != pasted {
		t.Fatal("the pasted text arrived out of order")
	}
}

func TestABlockedPasteDoesNotDelayTheEnd(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, shell := rig.open()
	shell.acknowledgeByHand()
	client := rig.join(opened.ID)
	for range 3 {
		client.send(websocket.MessageBinary, numbered(messageLimit)(0))
	}
	shell.waitUntilBlocked(t)
	shell.exit <- 1
	client.wantExit(1)
}

func TestASilentSocketIsLeft(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	rig.run(2*time.Second, 50*time.Millisecond, 200*time.Millisecond)
	opened, shell := rig.open()
	rig.join(opened.ID)
	shell.wantClosed(t)
}

func TestAQuietSocketIsKept(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	rig.run(time.Minute, 20*time.Millisecond, patience)
	opened, shell := rig.open()
	client := rig.join(opened.ID)
	if kind, message, err := client.read(); err != nil || kind != websocket.MessageBinary || len(message) != 0 {
		t.Fatalf("the hub tested the connection with %v %q, %v, want an empty binary frame", kind, message, err)
	}
	go func() {
		<-time.After(time.Second)
		_ = shell.print(t.Context(), "still here")
	}()
	client.waitFor("still here")
	shell.wantOpen(t)
}

func TestBlockedInputDelaysNoOutput(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	rig.run(time.Minute, 20*time.Millisecond, patience)
	opened, shell := rig.open()
	shell.acknowledgeByHand()
	client := rig.join(opened.ID)
	client.send(websocket.MessageBinary, numbered(messageLimit)(0))
	shell.waitUntilBlocked(t)
	for _, output := range []string{"first", "second", "third"} {
		time.Sleep(2 * time.Second)
		printed := time.Now()
		shell.mustPrint(t, output)
		client.waitFor(output)
		if waited := time.Since(printed); waited > patience/4 {
			t.Fatalf("the output arrived after %s", waited)
		}
	}
}

func TestANodeThatIgnoresTheWindowLosesTheTerminal(t *testing.T) {
	t.Parallel()
	cases := map[string]func(*shell){
		"too much output": func(shell *shell) {
			for range 2*scrollback.Size/nodelink.TerminalFrameSize + 2*nodelink.TerminalWindow {
				_ = shell.stream.Send(t.Context(), nodelink.TerminalOutput{Data: make([]byte, nodelink.TerminalFrameSize)})
			}
		},
		"a frame that is too large": func(shell *shell) {
			_ = shell.stream.Send(t.Context(), nodelink.TerminalOutput{Data: make([]byte, nodelink.TerminalFrameSize+1)})
		},
		"too many acknowledgements": func(shell *shell) {
			_ = shell.stream.Send(t.Context(), nodelink.TerminalOutput{Acknowledged: 1})
		},
	}
	for name, misbehave := range cases {
		t.Run(name, func(t *testing.T) {
			rig := newRig(t)
			opened, shell := rig.open()
			rig.joinWithWindow(opened.ID, smallestWindow)
			misbehave(shell)
			shell.wantClosed(t)
			rig.wantAudit(audited(openAction, core.Succeeded), audited(closeAction, core.Failed))
		})
	}
}

func TestSocketsThatCompeteLoseNothing(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, shell := rig.open()
	const parts, size = 600, 4 << 10
	printing := make(chan struct{})
	go func() {
		defer close(printing)
		for index := range parts {
			if shell.print(t.Context(), numbered(size)(index)) != nil {
				return
			}
		}
	}()
	var group sync.WaitGroup
	for range 8 {
		group.Go(func() {
			for range 5 {
				client, _, err := rig.dial(me, opened.ID)
				if err != nil {
					t.Error(err)
					return
				}
				for range 3 {
					_, _, _ = client.connection.Read(t.Context())
				}
				client.drop()
			}
		})
	}
	group.Wait()

	var everything strings.Builder
	for index := range parts {
		everything.WriteString(numbered(size)(index))
	}
	client := rig.join(opened.ID)
	client.waitFor(numbered(size)(parts - 1))
	until.Received(t, printing)
	if got := client.shown.String(); len(got) < scrollback.Size || !strings.HasSuffix(everything.String(), got) {
		t.Fatalf("the last socket received %d bytes that are not the end of the output", len(got))
	}
	shell.wantOpen(t)
}
