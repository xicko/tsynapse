package notifications

import (
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func (h *asideHarness) showAt(t *testing.T, minutes int, appID, title, body string) {
	t.Helper()
	posted := h.clock.now().Add(-time.Duration(minutes) * time.Minute)
	made := mirror(t, h.serve(t, phone), phone, map[string]any{"appId": appID, "title": title, "body": body, "conversation": "", "postedAt": posted})
	if made.NotificationID == "" {
		t.Fatalf("mirrored %+v", made)
	}
}

func (h *asideHarness) read(t *testing.T, search core.NotificationSearch) (titles []string, read core.NotificationsRead) {
	t.Helper()
	if search.DeviceIDs == nil {
		search.DeviceIDs = []string{phone.DeviceID}
	}
	if search.Most == 0 {
		search.Most = 20
	}
	search.Since = h.clock.now().Add(-24 * time.Hour)
	read, err := h.service.ReadForAgent(t.Context(), search)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range read.Items {
		titles = append(titles, item.From)
	}
	return titles, read
}

func TestAnAgentReadsNothingThatIsSecret(t *testing.T) {
	h := newAsideHarness(t)
	h.know(t, "com.example.safe", "FINANCE")
	h.know(t, "com.example.diary", "LIFESTYLE")
	h.know(t, "com.example.unlisted", "")
	h.showAt(t, 1, "com.example.chat", "Code", "Your code is 482913")
	h.showAt(t, 2, "com.example.chat", "Ann", "See you at 18:30, call 55501234")
	h.showAt(t, 3, "com.example.chat", "Key", "tskey-auth-kSampleSample")
	h.showAt(t, 4, "com.example.safe", "Safe", "Hello")
	h.showAt(t, 5, "com.example.diary", "Diary", "Hello")
	h.showAt(t, 6, "com.example.unlisted", "Unlisted", "Hello")
	h.showAt(t, 7, "com.example.chat", "Ben", "Hello")
	coretest.WantStatus(t, h.serve(t, phone).Patch("/notification-summary-apps", map[string]any{"platform": "android", "appId": "com.example.diary", "sent": false}).Code, http.StatusNoContent)

	titles, read := h.read(t, core.NotificationSearch{})
	if !slices.Equal(titles, []string{"Ann", "Ben"}) || read.LeftOut != 5 || !read.GoesOnFrom.IsZero() {
		t.Fatalf("read %v, %+v", titles, read)
	}
	if text := read.Items[0].Text; text != "See you at 18:30, call [number]" || read.Items[0].App != "Known" || read.Items[0].DeviceID != phone.DeviceID {
		t.Fatalf("read %+v", read.Items[0])
	}
	for _, words := range []string{"482913", "code", "nothing of this"} {
		if titles, read := h.read(t, core.NotificationSearch{Words: words}); len(titles) != 0 || read.LeftOut != 5 {
			t.Errorf("%q finds %v and says that %d are left out, so an agent can guess a code", words, titles, read.LeftOut)
		}
	}
}

func TestAnAgentAsksForAnAppAPersonATimeAndADevice(t *testing.T) {
	h := newAsideHarness(t)
	h.know(t, "com.example.mail", "COMMUNICATION")
	h.execute(t, "UPDATE app_icons SET app_name = 'Letter 100%' WHERE app_id = 'com.example.mail'")
	for number := range 25 {
		h.showAt(t, number, "com.example.chat", fmt.Sprintf("Ann %d", number), "Hello")
	}
	h.showAt(t, 30, "com.example.mail", "Ben", "The trip")
	h.showAt(t, 25*60, "com.example.mail", "Old", "The trip")

	titles, read := h.read(t, core.NotificationSearch{Most: 2})
	if !slices.Equal(titles, []string{"Ann 0", "Ann 1"}) {
		t.Fatalf("the newest are %v", titles)
	}
	if titles, _ = h.read(t, core.NotificationSearch{Most: 2, Before: read.GoesOnFrom}); !slices.Equal(titles, []string{"Ann 2", "Ann 3"}) {
		t.Fatalf("the next are %v", titles)
	}
	for name, test := range map[string]struct {
		search core.NotificationSearch
		want   []string
	}{
		"a part of the name":     {core.NotificationSearch{App: "letter 100%"}, []string{"Ben"}},
		"the package":            {core.NotificationSearch{App: "example.mail"}, []string{"Ben"}},
		"no wildcard":            {core.NotificationSearch{App: "l%r"}, nil},
		"a word of the text":     {core.NotificationSearch{Words: "TRIP"}, []string{"Ben"}},
		"a person":               {core.NotificationSearch{Words: "ann 24"}, []string{"Ann 24"}},
		"another device":         {core.NotificationSearch{DeviceIDs: []string{tablet.DeviceID}}, nil},
		"no device":              {core.NotificationSearch{DeviceIDs: []string{}}, nil},
		"an app and other words": {core.NotificationSearch{App: "letter", Words: "ann"}, nil},
	} {
		if titles, _ := h.read(t, test.search); !slices.Equal(titles, test.want) {
			t.Errorf("%s gives %v, want %v", name, titles, test.want)
		}
	}
}

func TestAnAgentReadsAMessageOfTwoDevicesOnce(t *testing.T) {
	h := newAsideHarness(t)
	h.showAt(t, 2, "com.example.chat", "Ann", "Hello")
	h.showAt(t, 1, "com.example.chat", "Ann", "Hello there")
	h.execute(t, "UPDATE notifications SET copy_of = (SELECT id FROM notifications WHERE body = 'Hello') WHERE body = 'Hello there'")
	if titles, read := h.read(t, core.NotificationSearch{}); len(titles) != 1 || read.LeftOut != 0 {
		t.Fatalf("read %v, %+v", titles, read)
	}
	h.execute(t, "UPDATE notifications SET body = 'Your code is 482913' WHERE body = 'Hello'")
	if titles, read := h.read(t, core.NotificationSearch{}); len(titles) != 0 || read.LeftOut != 1 {
		t.Fatalf("one of the copies holds a code, and the agent read %v, %+v", titles, read)
	}
}
