package push

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
	"github.com/xicko/tsynapse/server/internal/wording"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
)

type heardEvents struct{ coretest.Events }

func (h *harness) listen() *heardEvents {
	heard := &heardEvents{}
	h.dependencies.Events = heard
	return heard
}

func withdrawnOn(t *testing.T, api humatest.TestAPI, query string) core.Page[WithdrawnMessage] {
	t.Helper()
	response := api.Get("/withdrawn-messages" + query)
	coretest.WantStatus(t, response.Code, http.StatusOK)
	var page core.Page[WithdrawnMessage]
	if err := json.Unmarshal(response.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	return page
}

func keysOf(page core.Page[WithdrawnMessage]) []string {
	keys := []string{}
	for _, one := range page.Items {
		keys = append(keys, one.Key)
	}
	return keys
}

func reads(t *testing.T, api humatest.TestAPI, deviceID string, names ...string) {
	t.Helper()
	items := []map[string]string{}
	for _, name := range names {
		items = append(items, map[string]string{"key": name, "id": ""})
	}
	coretest.WantStatus(t, api.Post("/devices/"+deviceID+"/read-messages", map[string]any{"items": items}).Code, http.StatusNoContent)
}

func TestAComputerCanAskLaterWhatWasWithdrawn(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.dependencies.Config = config.Hub{}
	heard := running.listen()
	api := coretest.Serve(t, running.Service, coretest.Caller)
	running.Withdraw("note:1")
	running.Withdraw("note:2", "", "two words", "note:2", "a\x00b")
	running.Withdraw("note:1")
	running.Withdraw()

	first := withdrawnOn(t, api, "?limit=1")
	rest := withdrawnOn(t, api, "?limit=1&cursor="+first.NextCursor)
	if got := slices.Concat(keysOf(first), keysOf(rest)); !slices.Equal(got, []string{"note:1", "note:2"}) || rest.NextCursor != "" {
		t.Fatalf("listed %v and more behind %q", got, rest.NextCursor)
	}
	if published := heard.Published(); len(published) != 3 || published[0] != events.MessageWithdrawn {
		t.Fatalf("published %v", published)
	}
	if first.Items[0].ID <= rest.Items[0].ID || time.Since(first.Items[0].WithdrawnAt).Abs() > time.Minute {
		t.Fatalf("listed %+v and %+v", first.Items, rest.Items)
	}

	running.dependencies.Now = func() time.Time { return time.Now().Add(rememberSentFor + time.Minute) }
	running.Withdraw("note:3")
	if got := keysOf(withdrawnOn(t, api, "")); !slices.Equal(got, []string{"note:3"}) {
		t.Fatalf("after a week %v are listed", got)
	}
}

func TestAMessageLeavesWithTheLastItemThatItShows(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.registerDrawing(t, map[string]string{"n1": "phone"})
	running.start(t)
	api := coretest.Serve(t, running.Service, identity.Caller{DeviceID: "desk"})
	running.push(t, core.Message{Title: wording.AsIs("Chat"), Key: "chat:1", Shows: []string{"chat:1", "chat:2"}})
	running.push(t, core.Message{Title: wording.AsIs("Milk"), Key: "note:1"})
	until.True(t, "both messages", func() bool { return len(running.shown()) == 2 })

	reads(t, api, "desk", "chat:2")
	reads(t, api, "desk", "note:1")
	until.True(t, "taking back the note", func() bool { return running.takenBack()["phone"] == "note:1" })
	running.push(t, core.Message{Title: wording.AsIs("Chat goes on"), Key: "chat:1", Shows: []string{"chat:1", "chat:2", "chat:3"}})
	until.True(t, "the third message", func() bool { return len(running.shown()) == 3 })
	reads(t, api, "desk", "chat:1", "chat:3")
	until.True(t, "taking back the chat", func() bool { return running.takenBack()["phone"] == "note:1 chat:1" })
	running.push(t, core.Message{Title: wording.AsIs("Chat again"), Key: "chat:1", Shows: []string{"chat:1", "chat:2", "chat:3", "chat:4"}})
	until.True(t, "the fourth message", func() bool { return len(running.shown()) == 4 })
	reads(t, api, "desk", "chat:4")
	until.True(t, "taking back the chat once more", func() bool { return running.takenBack()["phone"] == "note:1 chat:1" })
	running.finish(t)
	if got := keysOf(withdrawnOn(t, api, "")); len(got) != 5 || !slices.Contains(got, "chat:4") {
		t.Fatalf("the computers hear of %v", got)
	}
}

func TestWhatAPhoneReadsLeavesTheComputersItemByItem(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.registerDrawing(t, map[string]string{"n1": "phone"})
	running.start(t)
	api := coretest.Serve(t, running.Service, identity.Caller{DeviceID: "n1"})
	running.push(t, core.Message{Title: wording.AsIs("2 new files"), Key: "files:n2", Shows: []string{"file:1", "file:2"}})
	until.True(t, "the message", func() bool { return len(running.shown()) == 1 })
	items := []map[string]string{{"key": "files:n2", "id": running.shown()[0].Data[idKey]}}
	coretest.WantStatus(t, api.Post("/devices/n1/read-messages", map[string]any{"items": items}).Code, http.StatusNoContent)
	running.finish(t)
	got := keysOf(withdrawnOn(t, api, ""))
	slices.Sort(got)
	if want := []string{"file:1", "file:2", "files:n2"}; !slices.Equal(got, want) {
		t.Fatalf("the computers hear of %v, want %v", got, want)
	}
}

func TestOpeningTheLastLineOfAChatReadsTheOnesBefore(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.registerDrawing(t, map[string]string{"n1": "phone"})
	running.start(t)
	api := coretest.Serve(t, running.Service, identity.Caller{DeviceID: "desk"})
	opens := func(key string) {
		items := []map[string]any{{"key": key, "id": "", "withEarlier": true}}
		coretest.WantStatus(t, api.Post("/devices/desk/read-messages", map[string]any{"items": items}).Code, http.StatusNoContent)
	}
	running.push(t, core.Message{Title: wording.AsIs("Chat"), Key: "chat:1", Shows: []string{"chat:1", "chat:2", "chat:3"}})
	until.True(t, "the message", func() bool { return len(running.shown()) == 1 })
	opens("chat:2")
	if got := keysOf(withdrawnOn(t, api, "")); len(got) != 2 || slices.Contains(got, "chat:3") {
		t.Fatalf("after the second line the computers hear of %v", got)
	}
	opens("chat:3")
	until.True(t, "taking back the chat", func() bool { return running.takenBack()["phone"] == "chat:1" })
	opens("chat:9")
	running.finish(t)
	got := keysOf(withdrawnOn(t, api, ""))
	slices.Sort(got)
	if want := []string{"chat:1", "chat:2", "chat:3", "chat:9"}; !slices.Equal(slices.Compact(got), want) {
		t.Fatalf("the computers hear of %v, want %v", got, want)
	}
}

func TestADeletedItemTakesItsMessageAlongAndNothingElse(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.registerDrawing(t, map[string]string{"n1": "phone"})
	running.start(t)
	running.push(t, core.Message{Title: wording.AsIs("2 new files"), Key: "files:n2", Shows: []string{"file:1", "file:2"}})
	running.push(t, core.Message{Title: wording.AsIs("New file"), Key: "files:n3", Shows: []string{"file:3"}})
	until.True(t, "both messages", func() bool { return len(running.shown()) == 2 })
	running.WithdrawItems("file:1", "file:3", "file:4")
	until.True(t, "the withdrawal", func() bool { return running.takenBack()["phone"] != "" })
	running.finish(t)
	if got := running.takenBack()["phone"]; got != "files:n3" {
		t.Fatalf("taken back: %q", got)
	}
}

func TestReadingNeverTakesBackARequest(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.registerDrawing(t, map[string]string{"n1": "phone", "n2": "tablet"})
	running.start(t)
	api := coretest.Serve(t, running.Service, identity.Caller{DeviceID: "n1"})
	running.push(t, core.Message{Title: wording.AsIs("An agent asks"), Key: "approval:1", Urgent: true, Data: map[string]string{approvalData: "1"}})
	until.True(t, "the request", func() bool { return len(running.shown()) == 2 })
	reads(t, api, "n1", "approval:1")
	items := []map[string]string{{"key": "approval:1", "id": running.shown()[0].Data[idKey]}}
	coretest.WantStatus(t, api.Post("/devices/n1/read-messages", map[string]any{"items": items}).Code, http.StatusNoContent)
	if got := keysOf(withdrawnOn(t, api, "")); len(got) != 0 {
		t.Fatalf("the computers lose %v", got)
	}
	running.Withdraw("approval:1")
	until.True(t, "the answer", func() bool { return len(running.takenBack()) == 2 })
	running.finish(t)
}
