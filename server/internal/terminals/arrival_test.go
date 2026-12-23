package terminals

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

const (
	phone          = "?viewer=phone"
	returningPhone = "?viewer=phone&takeover=false"
	desktop        = "?viewer=desktop"
)

func (r *rig) joinAs(id, query string) *client {
	r.t.Helper()
	joined, _, err := r.dialWith(me, id, query)
	if err != nil {
		r.t.Fatal(err)
	}
	return joined
}

func TestAReturningSocketDoesNotTakeATerminalFromAnotherViewer(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, shell := rig.open()
	rig.joinAs(opened.ID, phone).drop()
	rig.waitUntilAlone(opened.ID)
	inUse := rig.joinAs(opened.ID, desktop)
	shell.mustPrint(t, "vim ")
	inUse.waitFor("vim ")

	rig.joinAs(opened.ID, returningPhone).wantClosed(statusReplaced)
	rig.joinAs(opened.ID, "?takeover=false").wantClosed(statusReplaced)
	shell.mustPrint(t, "goes on")
	inUse.waitFor("vim goes on")
	inUse.send(websocket.MessageBinary, "typed")
	if got := shell.input(t); string(got.Data) != "typed" {
		t.Fatalf("the shell received %q", got.Data)
	}

	rig.joinAs(opened.ID, phone).waitFor("vim goes on")
	inUse.wantClosed(statusReplaced)
}

func TestAReturningSocketTakesATerminalThatNobodyShows(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, shell := rig.open()
	shell.mustPrint(t, "hello")
	rig.joinAs(opened.ID, desktop).drop()
	rig.waitUntilAlone(opened.ID)
	rig.joinAs(opened.ID, returningPhone).waitFor("hello")
}

func TestAReturningSocketReplacesTheOneItLost(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	rig.run(2*time.Second, defaultLimits.ping, defaultLimits.silence)
	opened, shell := rig.open()
	lost := rig.joinAs(opened.ID, phone)
	shell.mustPrint(t, "hello")
	lost.waitFor("hello")

	back := rig.joinAs(opened.ID, returningPhone)
	back.waitFor("hello")
	lost.wantClosed(statusReplaced)
	time.Sleep(3 * time.Second)
	shell.wantOpen(t)
}

func TestAnArrivalIsChecked(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, _ := rig.open()
	for query, want := range map[string]int{
		"?viewer=":                               http.StatusBadRequest,
		"?viewer=my%20phone":                     http.StatusBadRequest,
		"?viewer=" + strings.Repeat("a", 65):     http.StatusBadRequest,
		"?takeover=":                             http.StatusBadRequest,
		"?takeover=no":                           http.StatusBadRequest,
		"?takeover=true":                         http.StatusSwitchingProtocols,
		"?viewer=a-1&window=32768&takeover=true": http.StatusSwitchingProtocols,
	} {
		if _, status, _ := rig.dialWith(me, opened.ID, query); status != want {
			t.Errorf("%s answered %d, want %d", query, status, want)
		}
	}
}
