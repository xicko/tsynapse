package notifications

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"
)

var chatDetails = appDetails{Name: "Chat Messenger", IconURL: "https://icons.example.com/chat.png"}

func TestBaseAppID(t *testing.T) {
	t.Parallel()
	for appID, want := range map[string]string{
		"com.example.chat":                                  "com.example.chat",
		"com.example.chat_9f86d081":                         "com.example.chat",
		"com.example.chat.9f86d081":                         "com.example.chat",
		"com.example.chat-9F86D081":                         "com.example.chat",
		"com.example.chat.a94a8fe5ccb19ba61c4c0873d391e987": "com.example.chat",
		"com.example.chat_9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08": "com.example.chat",
		"com.example.chat9f86d081":                 "com.example.chat9f86d081",
		"com.example.chat_9f86d08":                 "com.example.chat_9f86d08",
		"com.example.chat_20301231":                "com.example.chat_20301231",
		"com.example.chat_20301231235959":          "com.example.chat_20301231235959",
		"com.example.chat_12345678":                "com.example.chat",
		"com.example.chat_20301399":                "com.example.chat",
		"com.example.chat.1234567890123456":        "com.example.chat",
		"com.example.chat_9f86d081_a3f5c9d2":       "com.example.chat",
		"com.example.defaced_facadefeed":           "com.example.defaced_facadefeed",
		"com.example.chat.beta":                    "com.example.chat.beta",
		"chat.9f86d081":                            "chat.9f86d081",
		"9f86d081":                                 "9f86d081",
		"org.chromium.webapk.a9f86d081884c7d65_v2": "org.chromium.webapk.a9f86d081884c7d65_v2",
		"org.chromium.webapk.a9f86d081884c7d65":    "org.chromium.webapk.a9f86d081884c7d65",
		"":                                         "",
	} {
		if got := baseAppID("android", appID); got != want {
			t.Errorf("baseAppID(%q) = %q, want %q", appID, got, want)
		}
	}
	if got := baseAppID("windows", "Example.Mail_9f86d081"); got != "Example.Mail_9f86d081" {
		t.Errorf("a windows app became %q", got)
	}
}

func TestIconsArriveInTheBackground(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.run(t)
	api := h.serve(t, phone)
	release := make(chan struct{})
	h.store.mutex.Lock()
	h.store.find = func(context.Context, string) (appDetails, error) {
		<-release
		return chatDetails, nil
	}
	h.store.mutex.Unlock()

	wantOutcome(t, mirror(t, api, phone, nil), outcomeStored)
	eventually(t, "the lookup starts", func() bool { return len(h.store.requests()) == 1 })
	wantOutcome(t, mirror(t, api, phone, map[string]any{"body": "Another"}), outcomeStored)
	wantOutcome(t, mirror(t, api, phone, map[string]any{"body": "Named", "appName": "My chat"}), outcomeStored)
	if page := list(t, api, nil); len(page.Items) != 3 || page.Items[1].IconURL != "" || page.Items[1].AppName != "" {
		t.Fatalf("listed %+v", page.Items)
	}

	close(release)
	eventually(t, "the icon is listed", func() bool { return list(t, api, nil).Items[2].IconURL == chatDetails.IconURL })
	items := list(t, api, nil).Items
	if items[2].AppName != "Chat Messenger" || items[0].AppName != "My chat" || items[0].IconURL != chatDetails.IconURL {
		t.Fatalf("listed %+v", items)
	}
	if found := bodies(list(t, api, url.Values{"search": {"chat messenger"}})); found != "Another,See you at six" {
		t.Fatalf("searching the found name listed %q", found)
	}
	if asked := h.store.requests(); len(asked) != 1 {
		t.Fatalf("asked the store for %v", asked)
	}
}

func TestSearchingAStoreNameFindsOnlyAndroidApps(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.store.answer(chatDetails, nil)
	api := h.serve(t, phone)
	mirror(t, api, phone, map[string]any{"body": "From android"})
	mirror(t, api, phone, map[string]any{"body": "From linux", "platform": "linux"})
	if err := h.service.apps.lookUp(t.Context(), "com.example.chat"); err != nil {
		t.Fatal(err)
	}
	if found := bodies(list(t, api, url.Values{"search": {"messenger"}})); found != "From android" {
		t.Fatalf("searching the store name listed %q", found)
	}
}

func TestIconLookupsAreRemembered(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		details appDetails
		err     error
		kept    time.Duration
	}{
		"found":   {chatDetails, nil, 7 * 24 * time.Hour},
		"missing": {appDetails{}, errAppNotFound, 7 * 24 * time.Hour},
		"failed":  {appDetails{}, errors.New("no network"), 15 * time.Minute},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h := newHarness(t)
			h.store.answer(test.details, test.err)
			lookUp := func() error { return h.service.apps.lookUp(t.Context(), "com.example.chat") }

			failed := name == "failed"
			if err := lookUp(); (err != nil) != failed {
				t.Fatalf("lookUp() = %v", err)
			}
			h.clock.advance(test.kept - time.Second)
			h.service = h.newService()
			if err := lookUp(); err != nil || len(h.store.requests()) != 1 {
				t.Fatalf("asked again too early: %v, %v", h.store.requests(), err)
			}
			h.clock.advance(2 * time.Second)
			if err := lookUp(); (err != nil) != failed || len(h.store.requests()) != 2 {
				t.Fatalf("did not ask again: %v, %v", h.store.requests(), err)
			}
		})
	}
}

func TestAFailedLookupKeepsTheKnownIcon(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	mirror(t, api, phone, nil)
	for _, answer := range []struct {
		details appDetails
		err     error
	}{{chatDetails, nil}, {appDetails{}, errors.New("no network")}, {appDetails{}, errAppNotFound}} {
		h.store.answer(answer.details, answer.err)
		if err := h.service.apps.lookUp(t.Context(), "com.example.chat"); (err != nil) != (answer.err != nil && !errors.Is(answer.err, errAppNotFound)) {
			t.Fatalf("lookUp() = %v", err)
		}
		if item := list(t, api, nil).Items[0]; item.IconURL != chatDetails.IconURL || item.AppName != chatDetails.Name {
			t.Fatalf("listed %+v after %v", item, answer.err)
		}
		h.clock.advance(8 * 24 * time.Hour)
	}
	if len(h.store.requests()) != 3 {
		t.Fatalf("asked the store %d times", len(h.store.requests()))
	}
}

func TestListingLooksUpWhatWasMissed(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	api := h.serve(t, phone)
	mirror(t, api, phone, nil)
	mirror(t, api, phone, map[string]any{"appId": "com.example.chat_9f86d081", "body": "From a clone"})
	mirror(t, api, phone, map[string]any{"appId": "not a package"})
	mirror(t, api, phone, map[string]any{"platform": "windows", "appId": "com.example.desktop"})
	h.service = h.newService()
	h.store.answer(chatDetails, nil)
	h.run(t)

	api = h.serve(t, phone)
	eventually(t, "the icon is found after a restart", func() bool {
		items := list(t, api, nil).Items
		return items[3].IconURL == chatDetails.IconURL && items[2].IconURL == chatDetails.IconURL
	})
	if asked := h.store.requests(); !slices.Equal(asked, []string{"com.example.chat"}) {
		t.Fatalf("asked the store for %v", asked)
	}
	h.clock.advance(appRecheckAfter + time.Second)
	list(t, api, nil)
	eventually(t, "an old icon is looked up again", func() bool { return len(h.store.requests()) == 2 })
}

func TestAFullQueueNeverBlocks(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	for number := range appQueueSize + 50 {
		h.service.apps.refresh("android", fmt.Sprintf("com.example.app%d", number))
	}
	if queued := len(h.service.apps.queue); queued != appQueueSize {
		t.Fatalf("queued %d lookups", queued)
	}
	if waiting := len(h.service.apps.waiting); waiting != appQueueSize {
		t.Fatalf("%d lookups are waiting", waiting)
	}
}

func TestStoppingCancelsALookup(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.store.mutex.Lock()
	h.store.find = func(ctx context.Context, _ string) (appDetails, error) {
		<-ctx.Done()
		return appDetails{}, ctx.Err()
	}
	h.store.mutex.Unlock()
	stop := h.run(t)
	mirror(t, h.serve(t, phone), phone, nil)
	eventually(t, "the lookup starts", func() bool { return len(h.store.requests()) == 1 })
	stop()
	if logs := h.logs.String(); strings.Contains(logs, "look up an app") {
		t.Fatalf("a normal stop was logged as a failure: %s", logs)
	}
	var remembered int
	if err := h.database.QueryRow(t.Context(), "SELECT count(*) FROM app_icons").Scan(&remembered); err != nil || remembered != 0 {
		t.Fatalf("a cancelled lookup was remembered: %d, %v", remembered, err)
	}
}
