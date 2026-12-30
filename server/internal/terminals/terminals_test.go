package terminals

import (
	"context"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/coder/websocket"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/scrollback"
)

func TestOpenListAndClose(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	body := map[string]any{
		"nodeId": nodeID, "directory": "~/work", "columns": 100, "rows": 30,
		"withoutTmux": true, "foreground": "#102030", "background": "#F0E0D0",
	}
	status, header, answer, err := rig.call(t.Context(), me, http.MethodPost, "/terminals", body)
	if err != nil {
		t.Fatal(err)
	}
	coretest.WantStatus(t, status, http.StatusCreated)
	opened := coretest.Decode[Terminal](t, answer)
	shell := until.Received(t, rig.shells)
	if got := shell.request; got.Directory != "~/work" || got.Columns != 100 || got.Rows != 30 || len(got.Command) != 0 {
		t.Fatalf("the node was asked for %+v", got)
	}
	if got := shell.request; !got.WithoutTmux || got.Foreground != "#102030" || got.Background != "#F0E0D0" {
		t.Fatalf("the node was told %+v of the screen", got)
	}
	rig.request(me, http.MethodPost, "/terminals", map[string]any{"nodeId": nodeID, "background": "red;#(id)"}, http.StatusUnprocessableEntity)
	if opened.NodeID != nodeID || opened.Directory != "~/work" || time.Since(opened.CreatedAt) > time.Minute {
		t.Fatalf("unexpected terminal %+v", opened)
	}
	if got, want := header.Get("Location"), "/api/v1/terminals/"+opened.ID; got != want {
		t.Fatalf("Location = %q, want %q", got, want)
	}

	second, other := rig.open()
	if other.request.Columns != 80 || other.request.Rows != 24 {
		t.Fatalf("the default size is %dx%d, want 80x24", other.request.Columns, other.request.Rows)
	}
	if got := rig.list(me); !slices.Equal(got, []string{opened.ID, second.ID}) {
		t.Fatalf("list = %v, want %s and %s", got, opened.ID, second.ID)
	}

	rig.request(me, http.MethodDelete, "/terminals/"+opened.ID, nil, http.StatusNoContent)
	rig.wantAudit(audited(openAction, core.Succeeded), audited(openAction, core.Succeeded), audited(closeAction, core.Succeeded))
	used := core.SecurityEvent{Kind: core.TerminalOpened, DeviceID: nodeID, OtherDeviceID: rig.device}
	rig.fixture.Security.WantNoted(t, used, used)
	shell.wantClosed(t)
	other.wantOpen(t)
	if got := rig.list(me); !slices.Equal(got, []string{second.ID}) {
		t.Fatalf("list = %v, want only %s", got, second.ID)
	}
	rig.request(me, http.MethodDelete, "/terminals/"+opened.ID, nil, http.StatusNotFound)
}

func TestOpeningCanFail(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		body    map[string]any
		want    int
		outcome core.Outcome
	}{
		"a missing directory": {map[string]any{"nodeId": nodeID, "directory": "/missing"}, http.StatusUnprocessableEntity, core.Failed},
		"no node":             {map[string]any{}, http.StatusUnprocessableEntity, ""},
		"no columns":          {map[string]any{"nodeId": nodeID, "columns": 0}, http.StatusUnprocessableEntity, ""},
		"too many rows":       {map[string]any{"nodeId": nodeID, "rows": 1001}, http.StatusUnprocessableEntity, ""},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			rig := newRig(t)
			rig.request(me, http.MethodPost, "/terminals", testCase.body, testCase.want)
			if testCase.outcome == "" {
				rig.wantAudit()
			} else {
				rig.wantAudit(audited(openAction, testCase.outcome))
			}
			if got := rig.list(me); len(got) != 0 {
				t.Fatalf("list = %v, want nothing", got)
			}
		})
	}
}

func TestANodeMustOfferTerminals(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	rig.request(me, http.MethodPost, "/terminals", map[string]any{"nodeId": "node-2"}, http.StatusServiceUnavailable)
	rig.wantAudit(coretest.AuditEntry{Action: openAction, Target: "node-2", Outcome: core.Refused})
	rig.fixture.Security.WantNoted(t)
}

func TestAnAbandonedOpenDoesNotLeaveAShell(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	ctx, cancel := context.WithCancel(t.Context())
	failed := make(chan error, 1)
	go func() {
		_, _, _, err := rig.call(ctx, me, http.MethodPost, "/terminals", map[string]any{"nodeId": nodeID, "directory": "/slow"})
		failed <- err
	}()
	shell := until.Received(t, rig.shells)
	shell.wantOpen(t)
	cancel()
	if err := until.Received(t, failed); err == nil {
		t.Fatal("the cancelled request succeeded")
	}
	shell.wantClosed(t)
	rig.wantAudit(audited(openAction, core.Failed))
	_, alive := rig.open()
	alive.wantOpen(t)
}

func TestBytesTravelBothWays(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, shell := rig.open()
	client := rig.join(opened.ID)

	client.send(websocket.MessageBinary, "ls\r\x00\xff")
	if got := shell.input(t); string(got.Data) != "ls\r\x00\xff" || got.Columns != 0 {
		t.Fatalf("the shell received %+v", got)
	}
	client.send(websocket.MessageText, `{"columns":120,"rows":40}`)
	if got := shell.input(t); got.Columns != 120 || got.Rows != 40 || len(got.Data) != 0 {
		t.Fatalf("the shell received %+v", got)
	}
	shell.mustPrint(t, "one \xff\x00")
	shell.mustPrint(t, "two")
	if got := client.waitForBytes(9); got != "one \xff\x00two" {
		t.Fatalf("the client received %q", got)
	}
}

func TestExitCodeComesLast(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, shell := rig.open()
	client := rig.join(opened.ID)
	shell.mustPrint(t, "bye")
	shell.exit <- 3
	client.wantExit(3)
	if client.shown.String() != "bye" {
		t.Fatalf("the client received %q before the end", client.shown.String())
	}
	until.True(t, "the ended terminal is gone", func() bool { return len(rig.list(me)) == 0 })
	rig.wantAudit(audited(openAction, core.Succeeded), audited(closeAction, core.Succeeded))
}

func TestReconnectReplaysTheLastPart(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, shell := rig.open()
	first := rig.join(opened.ID)
	var printed strings.Builder
	for index := range 100 {
		part := numbered(5000)(index)
		shell.mustPrint(t, part)
		printed.WriteString(part)
	}
	first.waitForBytes(printed.Len())
	first.drop()

	second := rig.join(opened.ID)
	second.waitForBytes(1)
	shell.mustPrint(t, "and on")
	want := printed.String()[printed.Len()-scrollback.Size:] + "and on"
	if got := second.waitForBytes(len(want)); got != want {
		t.Fatalf("replayed %d bytes that start with %q, want the last %d", len(got), got[:40], scrollback.Size)
	}
	second.send(websocket.MessageBinary, "x")
	if got := shell.input(t); string(got.Data) != "x" {
		t.Fatalf("the shell received %+v after the reconnect", got)
	}
}

func TestAProgramIsNotHeldBackWhileNobodyLooks(t *testing.T) {
	t.Parallel()
	const parts = 200
	rig := newRig(t)
	opened, shell := rig.open()
	rig.join(opened.ID).drop()
	rig.waitUntilAlone(opened.ID)

	var printed strings.Builder
	for index := range parts {
		part := numbered(nodelink.TerminalFrameSize)(index)
		shell.mustPrint(t, part)
		printed.WriteString(part)
	}
	rig.waitUntilReceived(opened.ID, printed.Len())
	client, told := rig.joinWithWindow(opened.ID, largestWindow)
	if want := (replay{Skipped: int64(printed.Len() - scrollback.Size)}); told != want {
		t.Fatalf("the socket was told %+v, want %+v", told, want)
	}
	if got := client.waitForBytes(scrollback.Size); got != printed.String()[printed.Len()-scrollback.Size:] {
		t.Fatalf("the client received %d bytes that are not the newest", len(got))
	}
	shell.mustPrint(t, "awake")
	client.waitFor("awake")
}

func TestExitWhileNobodyLooks(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, shell := rig.open()
	shell.mustPrint(t, "done")
	shell.exit <- 9
	rig.wantAudit(audited(openAction, core.Succeeded), audited(closeAction, core.Succeeded))
	client := rig.join(opened.ID)
	client.wantExit(9)
	if client.shown.String() != "done" {
		t.Fatalf("the client received %q", client.shown.String())
	}
}

func TestAnUnseenEndIsKept(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, shell := rig.open()
	client := rig.join(opened.ID)
	shell.mustPrint(t, "done")
	shell.exit <- 9
	rig.wantAudit(audited(openAction, core.Succeeded), audited(closeAction, core.Succeeded))
	time.Sleep(50 * time.Millisecond)
	client.drop()
	time.Sleep(50 * time.Millisecond)
	rig.join(opened.ID).wantExit(9)
}

func TestATerminalLeftAloneIsClosed(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	rig.run(2*time.Second, defaultLimits.ping, defaultLimits.silence)
	opened, shell := rig.open()
	client := rig.join(opened.ID)
	time.Sleep(3 * time.Second)
	shell.wantOpen(t)

	client.drop()
	time.Sleep(100 * time.Millisecond)
	client = rig.join(opened.ID)
	time.Sleep(3 * time.Second)
	shell.wantOpen(t)

	client.drop()
	shell.wantClosed(t)
	rig.wantAudit(audited(openAction, core.Succeeded), audited(closeAction, core.Succeeded))
	if got := rig.list(me); len(got) != 0 {
		t.Fatalf("list = %v, want nothing", got)
	}

	_, never := rig.open()
	never.wantClosed(t)
}

func TestATerminalBelongsToItsLogin(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, shell := rig.open()
	path := "/terminals/" + opened.ID

	if got := rig.list(stranger); len(got) != 0 {
		t.Fatalf("a stranger sees %v", got)
	}
	rig.request(stranger, http.MethodDelete, path, nil, http.StatusNotFound)
	if _, status, err := rig.dial(stranger, opened.ID); err == nil || status != http.StatusNotFound {
		t.Fatalf("a stranger joined with %d, %v", status, err)
	}

	rig.request(nobody, http.MethodGet, "/terminals", nil, http.StatusForbidden)
	rig.request(nobody, http.MethodPost, "/terminals", map[string]any{"nodeId": nodeID}, http.StatusForbidden)
	rig.request(nobody, http.MethodDelete, path, nil, http.StatusForbidden)
	if _, status, err := rig.dial(nobody, opened.ID); err == nil || status != http.StatusForbidden {
		t.Fatalf("a tagged device joined with %d, %v", status, err)
	}
	if _, status, err := rig.dial(me, uuid.NewString()); err == nil || status != http.StatusNotFound {
		t.Fatalf("an unknown terminal answered %d, %v", status, err)
	}
	shell.wantOpen(t)
	rig.wantAudit(audited(openAction, core.Succeeded))
}

func TestARequestWithoutAnUpgradeChangesNothing(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, shell := rig.open()
	client := rig.join(opened.ID)
	rig.request(me, http.MethodGet, "/terminals/"+opened.ID+"/stream", nil, http.StatusUpgradeRequired)
	shell.mustPrint(t, "still here")
	client.waitFor("still here")
}

func TestTheNewestSocketTakesOver(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	rig.run(2*time.Second, defaultLimits.ping, defaultLimits.silence)
	opened, shell := rig.open()
	first := rig.join(opened.ID)
	shell.mustPrint(t, "hello ")
	first.waitFor("hello ")

	second := rig.join(opened.ID)
	first.wantClosed(statusReplaced)
	time.Sleep(3 * time.Second)
	shell.mustPrint(t, "again")
	if got := second.waitForBytes(11); got != "hello again" {
		t.Fatalf("the second socket received %q", got)
	}
}

func TestBadTextFramesCloseOnlyTheSocket(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, shell := rig.open()
	for _, message := range []string{"", "ls", "[]", "{}", `{"columns":0,"rows":24}`, `{"columns":80}`, `{"columns":80,"rows":1001}`, `{"columns":-1,"rows":24}`} {
		client := rig.join(opened.ID)
		client.send(websocket.MessageText, message)
		client.wantClosed(websocket.StatusPolicyViolation)
	}
	client := rig.join(opened.ID)
	client.send(websocket.MessageBinary, "fine")
	if got := shell.input(t); string(got.Data) != "fine" {
		t.Fatalf("the shell received %+v", got)
	}
}

func TestClosingTellsTheSocket(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, shell := rig.open()
	client := rig.join(opened.ID)
	answered := make(chan int, 1)
	go func() {
		status, _, _, _ := rig.call(t.Context(), me, http.MethodDelete, "/terminals/"+opened.ID, nil)
		answered <- status
	}()
	client.wantClosed(statusGone)
	coretest.WantStatus(t, until.Received(t, answered), http.StatusNoContent)
	shell.wantClosed(t)
	rig.wantAudit(audited(openAction, core.Succeeded), audited(closeAction, core.Succeeded))
}

func TestALostNodeEndsTheTerminal(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	opened, shell := rig.open()
	client := rig.join(opened.ID)
	shell.mustPrint(t, "last words")
	client.waitFor("last words")
	_ = rig.node.CloseNow()
	client.wantClosed(statusGone)
	rig.wantAudit(audited(openAction, core.Succeeded), audited(closeAction, core.Failed))
	until.True(t, "the lost terminal is gone", func() bool { return len(rig.list(me)) == 0 })
}

func TestStoppingTheHubEndsEverything(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	stop := rig.run(time.Minute, defaultLimits.ping, defaultLimits.silence)
	opened, watched := rig.open()
	_, unwatched := rig.open()
	client := rig.join(opened.ID)
	go stop()
	client.wantClosed(statusGone)
	watched.wantClosed(t)
	unwatched.wantClosed(t)
	rig.wantAudit(audited(openAction, core.Succeeded), audited(openAction, core.Succeeded),
		audited(closeAction, core.Succeeded), audited(closeAction, core.Succeeded))
	rig.request(me, http.MethodPost, "/terminals", map[string]any{"nodeId": nodeID}, http.StatusServiceUnavailable)
}

func TestWhatIsTypedAndShownIsNotInTheLogOfTheHub(t *testing.T) {
	t.Parallel()
	log := &strings.Builder{}
	rig := &rig{t: t, shells: make(chan *shell, 1), fixture: coretest.New(databasetest.New(t))}
	rig.fixture.Dependencies.Logger = slog.New(slog.NewTextHandler(log, &slog.HandlerOptions{Level: slog.LevelDebug}))
	rig.startHub()
	rig.linkNode(map[string]nodelink.Handler{nodelink.MethodTerminalOpen: rig.serveShell})
	stop := rig.run(time.Hour, time.Hour, time.Hour)
	opened, shell := rig.open()
	client := rig.join(opened.ID)
	client.send(websocket.MessageBinary, "typed words")
	if input := until.Received(t, shell.inputs); string(input.Data) != "typed words" {
		t.Fatalf("the shell got %q", input.Data)
	}
	shell.mustPrint(t, "shown words")
	client.waitForBytes(len("shown words"))
	rig.request(me, http.MethodDelete, "/terminals/"+opened.ID, nil, http.StatusNoContent)
	stop()
	if strings.Contains(log.String(), "words") {
		t.Fatalf("the log says %s", log)
	}
}
