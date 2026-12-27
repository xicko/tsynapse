package notifications

import (
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/wording"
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

func TestNoDeviceCanHideTheMessagesOfAnother(t *testing.T) {
	t.Parallel()
	h := newComputerHarness(t)
	h.Devices.Items = append(h.Devices.Items, core.Device{ID: "re1", Name: "re.example.ts.net"})
	api := h.serve(t, phone)
	for name, trap := range map[string]map[string]any{
		"no text":          {"appId": "a", "appName": "", "title": "", "body": ""},
		"only signs":       {"appId": "a", "appName": "", "title": "!", "body": "..."},
		"one letter":       {"appId": "a", "appName": "", "title": "", "body": "c"},
		"a common word":    {"appId": "account", "appName": "", "title": "", "body": "was"},
		"two of its words": {"appId": "account", "appName": "", "title": "access", "body": "was"},
	} {
		if err := h.send(t, "re1", trap); err != nil {
			t.Fatal(err)
		}
		wantOutcome(t, mirror(t, api, phone, map[string]any{"body": "Re: account access was changed, " + name}), outcomeStored)
	}
}

func TestWhatRepeatsAPush(t *testing.T) {
	t.Parallel()
	const story = "Bob\nOnce upon a time there was a hub that sent the same words again and again"
	for name, test := range map[string]struct {
		title, body string
		echo        bool
	}{
		"the push itself":                 {"laptop: Chat", story, true},
		"between other words":             {"Pushes", "laptop: Chat - " + story + " now", true},
		"with the site in between":        {"laptop: Chat", "hub:8080\n\n" + story, true},
		"cut after a while":               {"laptop: Chat", story[:60] + "…", true},
		"cut in another app":              {"Pushes", "laptop: Chat: " + story[:61], true},
		"cut after a few words":           {"laptop: Chat", "Bob Once upon", false},
		"only its title":                  {"laptop: Chat", "", false},
		"only its text":                   {"Bob", story[4:], false},
		"its title with another text":     {"laptop: Chat", "Bob\nOnce upon a time there was a node that kept to itself", false},
		"a long text that also quotes it": {"Ann", "Look at this: laptop: Chat " + story + strings.Repeat(" and more", 20), false},
		"a word that only begins alike":   {"laptop: Chatter", story, false},
	} {
		guard := newEchoes("", time.Now)
		guard.remember(core.Message{Title: wording.AsIs("laptop: Chat"), Body: wording.AsIs(story)})
		if echo := guard.contains(NotificationContent{Title: test.title, Body: test.body}); echo != test.echo {
			t.Errorf("%s: echo = %v, want %v", name, echo, test.echo)
		}
	}
}

func TestRemembersAFewPushesOnly(t *testing.T) {
	t.Parallel()
	guard := newEchoes("", time.Now)
	for _, wordless := range []core.Message{{Title: wording.AsIs("laptop: Chat"), Body: wording.AsIs("…")}, {Title: wording.AsIs(": !"), Body: wording.AsIs("Hello")}} {
		guard.remember(wordless)
		if len(guard.sent) != 0 || guard.contains(NotificationContent{Title: "Hello"}) {
			t.Fatalf("remembers %+v, which has nothing to compare", wordless)
		}
	}
	for range mostEchoes + 50 {
		guard.remember(core.Message{Title: wording.AsIs("laptop: Chat"), Body: wording.AsIs("Hello")})
	}
	if len(guard.sent) != mostEchoes {
		t.Fatalf("remembers %d pushes, want %d", len(guard.sent), mostEchoes)
	}
}

func TestRecognisesAPushInTheLanguageOfThePhone(t *testing.T) {
	t.Parallel()
	guard := newEchoes("", time.Now)
	guard.remember(core.Message{Title: wording.AsIs("laptop"), Body: wording.Say("Messages of the hub reach this device.")})
	for _, body := range []string{"Messages of the hub reach this device.", "Хабын мэдэгдэл энэ төхөөрөмжид хүрч байна."} {
		if !guard.contains(NotificationContent{Title: "laptop", Body: body}) {
			t.Errorf("%q came back as something new", body)
		}
	}
}
