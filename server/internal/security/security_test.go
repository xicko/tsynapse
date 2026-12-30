package security

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/until"
)

func TestWhatHappensAgainWithinADayIsOneRow(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	began := bench.now
	for range 3 {
		bench.note(movedName("n5", "n3"))
		bench.now = bench.now.Add(time.Hour)
	}
	bench.note(movedName("n3", "n5"))
	items := bench.wantListed("server is another device now", "server is another device now")
	if other := items[0]; other.Count != 1 || other.DeviceID != "n3" || other.OtherDeviceID != "n5" {
		t.Errorf("the way back = %+v", other)
	}
	if joined := items[1]; joined.Count != 3 || !joined.FirstAt.Equal(began) || !joined.LastAt.Equal(began.Add(2*time.Hour)) {
		t.Errorf("the joined row = %+v", joined)
	}
	bench.wantTold("server is another device now", "server is another device now")

	bench.now = began.Add(joinedWithin)
	bench.note(movedName("n5", "n3"))
	if items := bench.page("").Items; len(items) != 3 || items[0].Count != 1 {
		t.Errorf("a day later = %+v", items)
	}
	bench.wantTold("server is another device now")
}

func TestEachKindHasItsChoice(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	bench.choose(core.NewDevice, inList)
	bench.choose(core.MovedName, off)
	bench.note(newDevice("n4", "tablet"), movedName("n5", "n3"))
	bench.wantListed("New device: tablet", "Now off: a known name belongs to another device", "Now muted: a new device is in the tailnet")
	bench.wantTold()

	bench.choose(core.MovedName, withMessage)
	bench.note(movedName("n5", "n3"))
	bench.wantTold("server is another device now")

	response := bench.api.Get("/security-kinds")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	got := coretest.Decode[SecurityKindList](t, response.Body.Bytes())
	want := []SecurityKind{
		{Kind: "new-device", Label: "A new device is in the tailnet", Choice: inList},
		{Kind: "moved-name", Label: "A known name belongs to another device", Choice: withMessage},
		{Kind: "unknown-login", Label: "A login from a device that is not yours", Choice: withMessage},
		{Kind: "tunnel-login", Label: "A login through a tunnel", Choice: withMessage},
		{Kind: "failed-logins", Label: "Failed logins from one address nearby", Choice: withMessage},
		{Kind: "failed-logins-nearby", Label: "More than 50 failed logins a day nearby", Choice: withMessage},
		{Kind: "failed-logins-outside", Label: "Failed logins from the internet", Choice: inList},
		{Kind: "known-login", Label: "A login from a device of the tailnet", Choice: inList},
		{Kind: "screen-watched", Label: "Somebody watches or controls a screen", Choice: withMessage},
		{Kind: "terminal-opened", Label: "A terminal was opened or joined", Choice: inList},
		{Kind: "phone-controlled", Label: "A phone was controlled over ADB", Choice: inList},
		{Kind: "agent-used", Label: "An agent was started or got a message", Choice: inList},
	}
	if !slices.Equal(got.Items, want) {
		t.Errorf("kinds = %+v, want %+v", got.Items, want)
	}
	coretest.WantStatus(t, bench.api.Patch("/security-kinds/weather", map[string]any{"choice": off}).Code, http.StatusNotFound)
	coretest.WantStatus(t, bench.api.Patch("/security-kinds/new-device", map[string]any{"choice": "loud"}).Code, http.StatusUnprocessableEntity)

	recorded := bench.Audit.Entries()
	if len(recorded) != 3 || recorded[1] != (coretest.AuditEntry{Action: "security.choose", Target: "moved-name off", Outcome: core.Succeeded}) {
		t.Errorf("audit log = %+v", recorded)
	}
	if last := bench.Events.Published(); len(last) == 0 || last[len(last)-1] != events.SecurityUpdated {
		t.Errorf("events = %v", last)
	}
}

func TestTheMessageNamesTheDeviceAndWhatToDo(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	bench.note(newDevice("n4", "tablet"))
	only := bench.Push.Sent()[0]
	if only.Title.String() != "New device: tablet" || !strings.Contains(only.Body.String(), "remove it") || !only.Urgent || !only.OnlyPushed {
		t.Errorf("message = %+v", only)
	}
	if only.Category != core.CategoryDevices || only.Data["deviceId"] != "n4" || only.Data["shows"] != core.ShowsSecurity || only.ExcludeDeviceID != "n4" || only.Key != "security:new-device:n4" {
		t.Errorf("message = %+v", only)
	}
	if left := only.ExpiresAt.Sub(bench.now); left != usefulFor {
		t.Errorf("the message is useful for %v", left)
	}

	renamed := movedName("n6", "n3")
	renamed.OtherName = "server-1"
	bench.note(renamed, newDevice("n5", "desk"))
	bench.note(movedName("n7", "n3"))
	if key := bench.Push.Sent()[2].Key; key != "security:moved-name:n7:n3" {
		t.Errorf("the key is %q", key)
	}
	several := bench.Push.Sent()[1]
	if several.Title.String() != "2 security events" || several.Body.String() != "New device: desk\nserver is another device now" || several.ExcludeDeviceID != "" || several.Data["shows"] != core.ShowsSecurity {
		t.Errorf("message about several = %+v", several)
	}
	for _, item := range bench.page("").Items {
		if item.DeviceID == "n6" && !strings.Contains(item.Detail, "is called server-1 now") {
			t.Errorf("the detail does not name the device from before: %q", item.Detail)
		}
	}
}

func TestTheListGoesOnFromPageToPage(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	bench.note(newDevice("n1", "one"), newDevice("n2", "two"), newDevice("n3", "three"))
	bench.now = bench.now.Add(time.Minute)
	bench.note(newDevice("n1", "one"))

	var got []string
	query := "?limit=1"
	for range 5 {
		page := bench.page(query)
		got = append(got, titlesOf(page.Items)...)
		if page.NextCursor == "" {
			break
		}
		query = "?limit=1&cursor=" + page.NextCursor
	}
	if want := []string{"New device: one", "New device: three", "New device: two"}; !slices.Equal(got, want) {
		t.Errorf("listed %q, want %q", got, want)
	}
	for _, cursor := range []string{"nonsense", "__________________________________8"} {
		coretest.WantStatus(t, bench.api.Get("/security-events?cursor="+cursor).Code, http.StatusBadRequest)
	}
}

func TestAUseNamesBothDevices(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	bench.Devices.Items = []core.Device{{ID: "n1", Name: "laptop.example.ts.net"}, {ID: "n2", Name: "server.example.ts.net", OwnName: "Cellar"}}
	ctx := identity.WithCaller(t.Context(), coretest.Caller)
	bench.note(core.UseOf(ctx, core.TerminalOpened, "n2"), core.UseOf(ctx, core.TerminalOpened, "n2"), core.UseOf(ctx, core.AgentUsed, "n1"), core.UseOf(ctx, core.PhoneControlled, "n9"))
	bench.wantTold()

	got := map[string]string{}
	for _, item := range bench.page("").Items {
		got[item.Title] = fmt.Sprintf("%s %d", item.Detail, item.Count)
	}
	want := map[string]string{
		"Terminal on Cellar (server)": "Opened or joined from laptop. 2",
		"Agent on laptop":             "Started or got a message from the device itself. 1",
		"Control of n9":               "By a command, keys or its screen, from laptop. 1",
	}
	if !maps.Equal(got, want) {
		t.Errorf("listed %q, want %q", got, want)
	}

	bench.choose(core.TerminalOpened, withMessage)
	bench.now = bench.now.Add(joinedWithin)
	bench.note(core.UseOf(ctx, core.TerminalOpened, "n2"))
	if sent := bench.Push.Sent()[0]; sent.Title.String() != "Terminal on Cellar (server)" || sent.ExcludeDeviceID != "n1" || sent.Data["deviceId"] != "n2" {
		t.Errorf("message = %+v", sent)
	}
}

func (b *bench) holdTheList() (release func()) {
	b.t.Helper()
	if err := b.service.changing.Acquire(b.t.Context(), 1); err != nil {
		b.t.Fatal(err)
	}
	return func() { b.service.changing.Release(1) }
}

func TestAUseDoesNotWaitForTheListAndIsNotLost(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	bench.Devices.Items = []core.Device{{ID: "n2", Name: "server.example.ts.net"}}
	release := bench.holdTheList()
	caller, hangUp := context.WithCancel(identity.WithCaller(t.Context(), coretest.Caller))
	bench.service.NoteUse(caller, core.TerminalOpened, "n2")
	hangUp()
	usedAt := bench.now
	bench.now = bench.now.Add(time.Minute)

	ended := make(chan struct{})
	go func() {
		defer close(ended)
		bench.service.finishNoting()
	}()
	select {
	case <-ended:
		t.Fatal("the hub ended before the use was noted")
	case <-time.After(20 * time.Millisecond):
	}
	release()
	until.Received(t, ended)
	if only := bench.wantListed("Terminal on server")[0]; !only.LastAt.Equal(usedAt) || only.OtherDeviceID != coretest.Caller.DeviceID {
		t.Errorf("the row = %+v", only)
	}

	bench.service.NoteUse(caller, core.TerminalOpened, "n2")
	if only := bench.wantListed("Terminal on server")[0]; only.Count != 2 {
		t.Errorf("a use while the hub ends is counted %d times, want 2", only.Count)
	}
}

func TestWaitingForTheListEnds(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	release := bench.holdTheList()
	if bench.service.noteWithin(t.Context(), 10*time.Millisecond, newDevice("n4", "tablet")) {
		t.Error("an event was stored while somebody else had the list")
	}
	release()
	bench.note(newDevice("n4", "tablet"))
	bench.wantListed("New device: tablet")
}

func TestManyEventsMakeAShortMessage(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	var found []core.SecurityEvent
	for number := range mostLines + 5 {
		found = append(found, newDevice(fmt.Sprintf("n%d", number), fmt.Sprintf("device-%02d", number)))
	}
	bench.note(found...)
	only := bench.Push.Sent()[0]
	if lines := strings.Split(only.Body.String(), "\n"); only.Title.String() != "15 security events" || len(lines) != mostLines+1 || lines[mostLines] != "and 5 more" {
		t.Errorf("message = %+v", only)
	}
}

func TestARequestThatEndsDoesNotHideWhatItDid(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	ended, end := context.WithCancel(t.Context())
	end()
	bench.service.Note(ended, newDevice("n4", "tablet"))
	bench.wantListed("New device: tablet")
	bench.wantTold("New device: tablet")
}

type brokenPush struct {
	core.Push
	isBroken bool
}

func (p *brokenPush) Send(ctx context.Context, message core.Message) error {
	if p.isBroken {
		return errors.New("the queue is full")
	}
	return p.Push.Send(ctx, message)
}

func TestAMessageThatCouldNotBeHandedOverIsTriedAgain(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	push := &brokenPush{Push: bench.Push, isBroken: true}
	bench.service.dependencies.Push = push
	bench.note(newDevice("n4", "tablet"))
	bench.note(movedName("n5", "n3"))
	bench.wantTold()

	bench.choose(core.MovedName, inList)
	push.isBroken = false
	for range 2 {
		bench.service.tellOwed(t.Context())
	}
	bench.wantTold("New device: tablet")
	for _, item := range bench.wantListed("Now muted: a known name belongs to another device", "server is another device now", "New device: tablet") {
		if item.Count != 1 {
			t.Errorf("counted %q %d times", item.Title, item.Count)
		}
	}
}

func TestEventsOfOneMomentAreStoredTogetherOrNotAtAll(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	if bench.service.Note(t.Context(), newDevice("n4", "tablet"), newDevice("n5", "not a name\x00")) {
		t.Fatal("a failure was not reported")
	}
	bench.wantListed()
	bench.wantTold()
	if !bench.service.Note(t.Context(), newDevice("n4", "tablet")) {
		t.Fatal("the second try failed")
	}
	bench.wantTold("New device: tablet")
}

func TestOldEventsGo(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	bench.note(newDevice("n1", "one"), newDevice("n2", "two"))
	bench.now = bench.now.Add(time.Hour)
	bench.note(newDevice("n2", "two"))
	bench.now = bench.now.Add(retention)
	if err := bench.service.expire(t.Context()); err != nil {
		t.Fatal(err)
	}
	bench.wantListed("New device: two")
}

func TestAChoiceForLessLeavesARow(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	bench.Devices.Items = []core.Device{{ID: coretest.Caller.DeviceID, Name: "phone.example.ts.net"}}
	bench.choose(core.TerminalOpened, off)
	bench.choose(core.TerminalOpened, inList)
	only := bench.wantListed("Now off: a terminal was opened or joined")[0]
	if only.DeviceID != coretest.Caller.DeviceID || !strings.Contains(only.Detail, "phone") {
		t.Errorf("the row = %+v", only)
	}
	bench.wantTold()

	for _, choice := range []string{off, inList} {
		coretest.WantStatus(t, bench.api.Patch("/security-kinds/"+only.Kind, map[string]any{"choice": choice}).Code, http.StatusNotFound)
	}
	bench.choose(core.TerminalOpened, off)
	bench.choose(core.TerminalOpened, off)
	bench.choose(core.PhoneControlled, off)
	items := bench.wantListed("Now off: a phone was controlled over ADB", "Now off: a terminal was opened or joined")
	if items[1].Count != 2 {
		t.Errorf("the kind was turned off %d times, want 2", items[1].Count)
	}

	bench.choose(core.UnknownLogin, inList)
	bench.choose(core.UnknownLogin, inList)
	bench.choose(core.UnknownLogin, withMessage)
	muted := bench.page("").Items[0]
	if muted.Kind != string(core.KindMuted) || muted.Title != "Now muted: a login from a device that is not yours" || muted.Count != 1 {
		t.Errorf("the row of a kind without a message = %+v", muted)
	}
	coretest.WantStatus(t, bench.api.Patch("/security-kinds/"+muted.Kind, map[string]any{"choice": off}).Code, http.StatusNotFound)
	bench.wantTold()
}

func TestOnlyAPersonSilencesASecurityEvent(t *testing.T) {
	t.Parallel()
	machine := coretest.Serve(t, newBench(t).service, coretest.Machine)
	coretest.WantStatus(t, machine.Patch("/security-kinds/new-device", map[string]any{"choice": off}).Code, http.StatusForbidden)
	coretest.WantStatus(t, machine.Get("/security-events").Code, http.StatusOK)
}
