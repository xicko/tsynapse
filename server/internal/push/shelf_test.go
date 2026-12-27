package push

import (
	"strconv"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
	"github.com/xicko/tsynapse/server/internal/wording"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/push/store"
)

func TestMirroredNotificationsLeaveRoomAtGoogle(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	if err := running.saveToken(t.Context(), store.SavePushTokenParams{DeviceID: "n1", Provider: providerFCM, Token: "phone", Accepts: acceptsData}); err != nil {
		t.Fatal(err)
	}
	for number := range 60 {
		running.push(t, core.Message{Title: wording.AsIs("chat"), Category: "notification", Key: "notification:" + strconv.Itoa(number), Urgent: true, GivesWay: true})
	}
	running.push(t, core.Message{Title: wording.AsIs("phone: 9 earlier notifications"), Category: "notification", Key: "catch-up:n2", Quiet: true, GivesWay: true})
	running.start(t)
	until.True(t, "sending the mirrored notifications", func() bool { return len(running.fcm.sent()) == 61 })
	running.push(t, core.Message{Title: wording.AsIs("desk"), Category: "agents", Key: "approval:a1", Urgent: true})
	running.finish(t)

	kept := map[string]int{}
	for _, sent := range running.fcm.sent() {
		if sent.Android.TimeToLive != nowOrNever {
			kept[sent.Data[titleKey]]++
		}
	}
	if kept["chat"] != shelfForYielding || kept["desk"] != 1 || kept["phone: 9 earlier notifications"] != 1 {
		t.Fatalf("Google keeps %v for a phone that is offline", kept)
	}
}

func TestRoomAtGoogleComesBack(t *testing.T) {
	t.Parallel()
	kept, now := newShelf(shelfForYielding, shelfForQuiet), time.Now()
	copied := message{Message: core.Message{GivesWay: true, ExpiresAt: now.Add(time.Hour)}}
	for range shelfForYielding {
		if !kept.hasRoom("n1", copied, now) {
			t.Fatal("there is no room at the start")
		}
		kept.put("n1", copied)
	}
	if kept.hasRoom("n1", copied, now) || !kept.hasRoom("n2", copied, now) || !kept.hasRoom("n1", message{}, now) {
		t.Error("the room is not counted for each device and only for what gives way")
	}
	if !kept.hasRoom("n1", copied, now.Add(time.Hour)) {
		t.Error("messages that are over still take room")
	}
}
