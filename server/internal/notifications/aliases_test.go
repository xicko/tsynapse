package notifications

import (
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
)

func TestMirrorCountsCopiesAsOneApp(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.alias(t, chatCopies)
	fromPhone, fromTablet := h.serve(t, phone), h.serve(t, tablet)
	from := func(appID string) map[string]any { return map[string]any{"appId": appID} }

	wantOutcome(t, mirror(t, fromPhone, phone, from("org.sample.torch")), outcomeStored)
	for _, appID := range []string{"com.example.chat", "net.invented.ruler", "org.sample.torch", "NET.Invented.Ruler", "Com.Example.Chat"} {
		wantOutcome(t, mirror(t, fromPhone, phone, from(appID)), outcomeDuplicate)
	}
	if len(h.Events.Published()) != 1 || len(h.Push.Sent()) != 1 {
		t.Fatal("a copy was published or pushed")
	}
	wantOutcome(t, mirror(t, fromTablet, tablet, from("net.invented.ruler")), outcomeStored)

	later := map[string]any{"appId": "Net.Invented.Ruler", "postedAt": "2030-05-01T12:00:28Z"}
	wantOutcome(t, mirror(t, fromPhone, phone, later), outcomeStored)
	if got := appIDs(list(t, fromPhone, nil).Items); !slices.Equal(got, []string{"Net.Invented.Ruler", "net.invented.ruler", "org.sample.torch"}) {
		t.Fatalf("listed the apps %q", got)
	}
}

func TestCopiesOfAnAppShareABundleOnEachDevice(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.alias(t, chatCopies)
	fromPhone, fromTablet := h.serve(t, phone), h.serve(t, tablet)
	mirror(t, fromPhone, phone, map[string]any{"appId": "com.example.chat", "title": "Ann"})
	mirror(t, fromPhone, phone, map[string]any{"appId": "Net.Invented.Ruler", "title": "Ben"})
	mirror(t, fromTablet, tablet, map[string]any{"appId": "org.sample.torch", "title": "Cem"})
	mirror(t, fromTablet, tablet, map[string]any{"appId": "com.example.mail", "title": "Dan"})
	bundles := []string{}
	for _, message := range h.Push.Sent() {
		bundles = append(bundles, message.Bundle)
	}
	want := []string{
		phone.DeviceID + "/android/com.example.chat", phone.DeviceID + "/android/com.example.chat",
		tablet.DeviceID + "/android/com.example.chat", tablet.DeviceID + "/android/com.example.mail",
	}
	if !slices.Equal(bundles, want) {
		t.Fatalf("a phone shows them in the bundles %q, want %q", bundles, want)
	}
}

func TestMirrorKeepsUnrelatedAppsApart(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.alias(t, chatCopies+",com.example.mail.other:com.example.mail")
	api := h.serve(t, phone)
	apps := []string{
		"com.example.chat", "com.example.mail", "com.example.chat.beta", "com.example.chat_9f86d081",
		"com.example.chat.a94a8fe5ccb19ba61c4c0873d391e987", "org.sample.torch2", "org.sample",
	}
	for _, appID := range apps {
		wantOutcome(t, mirror(t, api, phone, map[string]any{"appId": appID}), outcomeStored)
	}
	for _, appID := range []string{"com.example.chat", "org.sample.torch", "net.invented.ruler"} {
		wantOutcome(t, mirror(t, api, phone, map[string]any{"appId": appID, "platform": "windows"}), outcomeStored)
	}
}

func TestListFindsEveryCopy(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.alias(t, chatCopies)
	api := h.serve(t, phone)
	for body, app := range map[string][2]string{
		"app":           {"android", "com.example.chat"},
		"torch":         {"android", "org.sample.torch"},
		"ruler":         {"android", "Net.Invented.Ruler"},
		"suffix":        {"android", "com.example.chat_9f86d081"},
		"windows app":   {"windows", "com.example.chat"},
		"windows torch": {"windows", "org.sample.torch"},
	} {
		mirror(t, api, phone, map[string]any{"body": body, "platform": app[0], "appId": app[1]})
	}

	for query, want := range map[string]string{
		"appId=com.example.chat":                    "app,ruler,torch,windows app",
		"appId=org.sample.torch":                    "app,ruler,torch,windows torch",
		"appId=%20net.invented.RULER":               "app,ruler,torch",
		"appId=org.sample.torch&platform=android":   "app,ruler,torch",
		"appId=org.sample.torch&platform=windows":   "windows torch",
		"appId=net.invented.ruler&platform=windows": "",
		"appId=com.example.chat_9f86d081":           "suffix",
		"appId=org.sample":                          "",
	} {
		values, err := url.ParseQuery(query)
		if err != nil {
			t.Fatal(err)
		}
		found := strings.Split(bodies(list(t, api, values)), ",")
		slices.Sort(found)
		if got := strings.Join(found, ","); got != want {
			t.Errorf("%q listed %q, want %q", query, got, want)
		}
	}
}

func TestCopiesShowTheNameAndIconOfTheApp(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.store.answer(appDetails{Name: "Pocket light", IconURL: "https://icons.example.com/torch.png"}, nil)
	if err := h.service.apps.lookUp(t.Context(), "org.sample.torch"); err != nil {
		t.Fatal(err)
	}
	h.alias(t, chatCopies)
	h.store.answer(chatDetails, nil)
	h.run(t)
	api := h.serve(t, phone)
	mirror(t, api, phone, map[string]any{"appId": "org.sample.torch", "body": "First"})
	mirror(t, api, phone, map[string]any{"appId": "Net.Invented.Ruler", "body": "Second"})
	mirror(t, api, phone, map[string]any{"appId": "org.sample.torch", "body": "On windows", "platform": "windows"})

	until.True(t, "the copies have an icon", func() bool { return list(t, api, nil).Items[2].IconURL == chatDetails.IconURL })
	items := list(t, api, nil).Items
	for _, copied := range items[1:] {
		if copied.AppName != chatDetails.Name || copied.IconURL != chatDetails.IconURL {
			t.Errorf("listed a copy as %+v", copied)
		}
	}
	if items[0].AppName != "" || items[0].IconURL != "" {
		t.Errorf("listed a windows app as %+v", items[0])
	}
	if got := appIDs(items); !slices.Equal(got, []string{"org.sample.torch", "Net.Invented.Ruler", "org.sample.torch"}) {
		t.Errorf("listed the apps %q", got)
	}
	if asked := h.store.requests(); !slices.Equal(asked, []string{"org.sample.torch", "com.example.chat"}) {
		t.Errorf("asked the store for %q", asked)
	}
	for search, want := range map[string]string{"messenger": "Second,First", "pocket": ""} {
		if found := bodies(list(t, api, url.Values{"search": {search}})); found != want {
			t.Errorf("searching %q listed %q, want %q", search, found, want)
		}
	}
	if title := h.Push.Sent()[0].Title; title.String() != "phone: com.example.chat" {
		t.Errorf("pushed the title %q", title)
	}
}

func TestAnAliasAppliesToWhatIsAlreadyStored(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	mirror(t, api, phone, map[string]any{"appId": "org.sample.torch", "body": "Before"})
	block(t, api, "app", "org.sample.torch", "")
	wantOutcome(t, mirror(t, api, phone, nil), outcomeStored)

	h.alias(t, chatCopies)
	h.clock.advance(time.Minute)
	api = h.serve(t, phone)
	if found := bodies(list(t, api, url.Values{"appId": {"com.example.chat"}})); found != "See you at six,Before" {
		t.Fatalf("filtering by the app listed %q", found)
	}
	wantOutcome(t, mirror(t, api, phone, nil), outcomeBlocked)
}

func appIDs(items []Notification) []string {
	found := make([]string, 0, len(items))
	for _, item := range items {
		found = append(found, item.AppID)
	}
	return found
}
