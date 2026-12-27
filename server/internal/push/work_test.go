package push

import (
	"maps"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
	"github.com/xicko/tsynapse/server/internal/wording"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/push/store"
)

func (h *harness) registerShowingWork(t *testing.T, deviceID, token string) {
	t.Helper()
	saved := store.SavePushTokenParams{DeviceID: deviceID, Provider: providerFCM, Token: token, Accepts: acceptsData, ShowsWork: true}
	if err := h.saveToken(t.Context(), saved); err != nil {
		t.Fatal(err)
	}
}

func TestWorkReachesOnlyPhonesThatShowItAndWakesNone(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.useNtfy()
	running.registerShowingWork(t, "n1", "phone")
	running.registerDrawing(t, map[string]string{"n2": "has it off"})
	running.register(t, map[string]string{"n3": "older app"})
	running.start(t)
	running.ShowWork(map[string]string{"atWork": "2"}, running.dependencies.Now().Add(20*time.Minute))
	until.True(t, "the state", func() bool { return len(running.fcm.sent()) == 1 })
	running.push(t, core.Message{Title: wording.AsIs("Milk"), Key: "note:1"})
	until.True(t, "the note", func() bool { return len(running.ntfy.sent()) == 1 && len(running.fcm.sent()) == 4 })
	running.finish(t)

	one := running.fcm.sent()[0]
	holds, err := strconv.Atoi(one.Data[endsInKey])
	if err != nil || holds <= 0 || holds > int((20*time.Minute).Milliseconds()) {
		t.Fatalf("it holds for %q", one.Data[endsInKey])
	}
	delete(one.Data, endsInKey)
	if one.Token != "phone" || !maps.Equal(one.Data, map[string]string{"atWork": "2"}) {
		t.Fatalf("sent %+v", one)
	}
	if one.Android.Priority != "NORMAL" || one.Android.CollapseKey != "" || one.Notification != nil || one.Android.Notification != nil {
		t.Fatalf("it wakes a phone, shows text of the hub or takes the room of messages that are taken back: %+v", one.Android)
	}
}

func TestAnAppSaysThatItShowsWork(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	api := coretest.Serve(t, running.Service, coretest.Caller)
	showing := func() []store.ListPushTokensRow {
		rows, err := running.queries.ListPushTokens(t.Context(), store.ListPushTokensParams{Providers: []string{providerFCM}, OnlyShowingWork: true})
		if err != nil {
			t.Fatal(err)
		}
		return rows
	}
	path := "/devices/" + coretest.Caller.DeviceID + "/push-tokens/fcm"
	coretest.WantStatus(t, api.Put(path, map[string]any{"token": "t", "accepts": "data", "showsWork": true}).Code, http.StatusNoContent)
	if rows := showing(); len(rows) != 1 {
		t.Fatalf("phones that show it: %+v", rows)
	}
	coretest.WantStatus(t, api.Put(path, map[string]any{"token": "t", "accepts": "data"}).Code, http.StatusNoContent)
	if rows := showing(); len(rows) != 0 {
		t.Fatalf("a phone that has it off still gets it: %+v", rows)
	}
}
