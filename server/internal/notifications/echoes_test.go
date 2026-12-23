package notifications

import (
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
)

func TestAPushThatComesBackIsNotMirroredAgain(t *testing.T) {
	t.Parallel()
	h := newComputerHarness(t)
	h.Dependencies.Config.NtfyURL = "https://Push.example.com:8443/base"
	h.service = h.newService()
	h.Devices.Items = append(h.Devices.Items, core.Device{ID: "desk1", Name: "desk.example.ts.net"})
	long := strings.Repeat("a long story ", 100)
	h.wantSent(t, nil)
	h.wantSent(t, map[string]any{"title": "Bob", "body": long})
	before := h.count(t)

	for name, echo := range map[string]map[string]any{
		"a page that shows pushes":  {"appId": "browser", "title": "laptop: Chat", "body": "Ann\nSee you at six"},
		"a phone that is linked":    {"appId": "phones", "title": "Pushes", "body": "LAPTOP: Chat - Ann See you at six"},
		"a text that was cut":       {"appId": "browser", "title": "laptop: Chat", "body": "Bob\n" + long[:300] + "…"},
		"the page of the push host": {"appId": "browser", "title": "Anything", "body": "at all", "conversation": "push.example.com:8443"},
	} {
		if err := h.send(t, "desk1", echo); err != nil {
			t.Fatal(err)
		}
		if stored := h.count(t); stored != before {
			t.Fatalf("%s was stored again", name)
		}
	}
	for name, other := range map[string]map[string]any{
		"the same message on another computer": nil,
		"a message that only names the app":    {"title": "laptop: Chat", "body": "Is it broken?"},
	} {
		if err := h.send(t, "desk1", other); err != nil {
			t.Fatal(err)
		}
		if stored := h.count(t); stored != before+1 {
			t.Fatalf("%s was not stored", name)
		}
		before++
	}
	h.clock.advance(echoWindow + time.Minute)
	h.wantSent(t, map[string]any{"title": "laptop: Chat", "body": "Ann\nSee you at six", "postedAt": h.clock.now()})
	if stored := h.count(t); stored != before+1 {
		t.Fatal("a message of a day ago still hides this one")
	}
}

func TestRemembersAFewPushesOnly(t *testing.T) {
	t.Parallel()
	guard := newEchoes("", time.Now)
	for range mostEchoes + 50 {
		guard.remember(core.Message{Title: "laptop: Chat", Body: "Hello"})
	}
	if len(guard.sent) != mostEchoes {
		t.Fatalf("remembers %d pushes, want %d", len(guard.sent), mostEchoes)
	}
}
