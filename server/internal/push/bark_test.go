package push

import (
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
	"github.com/xicko/tsynapse/server/internal/wording"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/webaddress"
)

func (h *harness) wantOnTheIPhone(t *testing.T, what string, titles ...string) {
	t.Helper()
	until.True(t, what, func() bool { return slices.Equal(h.bark.titles(), titles) })
}

func TestAnIPhoneGetsWhatIsForIt(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.dependencies.Config = config.Hub{Listen: "tailscale:7420"}
	running.dependencies.Tailnet = &coretest.Tailnet{Value: thisHub(true)}
	running.connectBark(t)
	running.start(t)
	running.push(t, core.Message{Title: wording.AsIs("May it?"), Body: wording.AsIs("git push"), Category: "agents", Key: "approval:1", Urgent: true, Data: map[string]string{"approvalId": "1"}, ExpiresAt: time.Now().Add(time.Hour)})
	running.push(t, core.Message{Title: wording.AsIs("Milk"), Category: "note", Key: "note:1"})
	running.push(t, core.Message{Title: wording.AsIs("200 files"), Category: "files", Key: "files:n1", Quiet: true})
	running.push(t, core.Message{Title: wording.AsIs("Its own"), ExcludeDeviceID: iPhone})
	running.push(t, core.Message{Title: wording.AsIs("chat"), Category: "notification", Key: "notification:1", GivesWay: true})
	running.push(t, core.Message{Title: wording.AsIs("482 913"), Category: "notification", Key: "notification:2", Urgent: true, Data: map[string]string{"code": "482913"}})
	running.finish(t)

	sent := map[string]barkMessage{}
	for _, one := range running.bark.sent() {
		sent[one.Title] = one
	}
	if len(sent) != 3 {
		t.Fatalf("the iPhone got %+v", sent)
	}
	asked := sent["May it?"]
	if asked.Level != "timeSensitive" || asked.Group != "Agents" || asked.Body != "git push" || asked.DeviceKey != fakeDeviceKey || asked.TTL < 3500 || asked.TTL > 3600 {
		t.Errorf("a request is %+v", asked)
	}
	if asked.URL != "http://hub.example.ts.net:7420/agents/approvals/1" {
		t.Errorf("a tap on a request opens %q", asked.URL)
	}
	if sent["Milk"].Level != "active" || sent["200 files"].Level != "passive" {
		t.Errorf("a note is %q and many files are %q", sent["Milk"].Level, sent["200 files"].Level)
	}
	if path := running.bark.paths[0]; path != "/push" {
		t.Errorf("the address is %s, and the key belongs into the body", path)
	}
}

func TestAChatIsAGroupOfItsOwnOnAnIPhone(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.connectBark(t)
	running.start(t)
	running.push(t, core.Message{Title: wording.AsIs("desk"), Body: wording.AsIs("To all"), Category: "note", Key: "note:1", Bundle: "chat"})
	running.push(t, core.Message{Title: wording.AsIs("laptop"), Body: wording.AsIs("To all, too"), Category: "note", Key: "note:2", Bundle: "chat"})
	running.push(t, core.Message{Title: wording.AsIs("desk"), Body: wording.AsIs("To you"), Category: "note", Key: "note:3", Bundle: "chat:d1", Data: map[string]string{"chatWith": "d1"}})
	running.finish(t)
	groups := map[string]string{}
	for _, one := range running.bark.sent() {
		groups[one.Body] = one.Group
	}
	if want := map[string]string{"To all": "Everyone", "To all, too": "Everyone", "To you": "desk"}; !maps.Equal(groups, want) {
		t.Fatalf("the groups are %v, want %v", groups, want)
	}
}

func TestTheGroupsOfAnIPhoneAreInItsLanguage(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.connectBark(t)
	running.UseDevices(speaksMongolian(iPhone))
	running.start(t)
	running.push(t, core.Message{Title: wording.AsIs("a"), Category: core.CategoryAgents, Key: "session:1"})
	running.push(t, core.Message{Title: wording.AsIs("b"), Category: core.CategoryNote, Key: "note:1", Bundle: "chat"})
	running.push(t, core.Message{Title: wording.AsIs("c"), Category: core.CategoryProblems, Key: "problem:1"})
	running.finish(t)
	groups := map[string]string{}
	for _, one := range running.bark.sent() {
		groups[one.Title] = one.Group
	}
	if want := map[string]string{"a": "Агент", "b": "Бүгд", "c": "tsynapse"}; !maps.Equal(groups, want) {
		t.Fatalf("the groups are %v, want %v", groups, want)
	}
}

func TestAMessageOnAnIPhoneIsReplacedAndTakenBack(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.connectBark(t)
	running.start(t)
	running.push(t, core.Message{Title: wording.AsIs("3 files"), Key: "files:n1"})
	running.push(t, core.Message{Title: wording.AsIs("May it?"), Key: "approval:1", Urgent: true})
	running.wantOnTheIPhone(t, "both messages", "3 files", "May it?")
	running.push(t, core.Message{Title: wording.AsIs("4 files"), Key: "files:n1"})
	running.wantOnTheIPhone(t, "the newer message", "4 files", "May it?")
	running.Withdraw("approval:1", "never sent")
	running.wantOnTheIPhone(t, "the answer", "4 files")
	running.finish(t)
	for _, one := range running.bark.sent() {
		if len(one.ID) > 64 || strings.Contains(one.ID, "approval") {
			t.Errorf("the id of a message is %q", one.ID)
		}
		if one.Delete != "" && (one.Title != "" || one.Level != "") {
			t.Errorf("taking back shows %+v", one)
		}
	}
}

func TestAnIPhoneLosesWhatIsFromBeforeARestart(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.connectBark(t)
	running.start(t)
	running.Withdraw("approval:before", "notification:before")
	until.True(t, "taking it back", func() bool { return len(running.bark.sent()) == 1 })
	running.finish(t)
	if sent := running.bark.sent(); len(sent) != 1 || sent[0].ID != shortKey("approval:before") || sent[0].Delete != barkDelete {
		t.Fatalf("sent %+v, want nothing about a copy that it never gets", sent)
	}
}

func TestABarkServerThatWasAwayGetsTheMessage(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.connectBark(t)
	works, tries := running.bark.answer, make(chan struct{}, 10)
	running.bark.answer = func(sent barkMessage) reply {
		tries <- struct{}{}
		if len(tries) < 3 {
			return reply{status: http.StatusBadGateway, body: "<html>"}
		}
		return works(sent)
	}
	running.start(t)
	running.push(t, core.Message{Title: wording.AsIs("Late")})
	running.wantOnTheIPhone(t, "the message", "Late")
	running.finish(t)
}

func TestATextOfAnySignsFitsIntoAMessageOfApple(t *testing.T) {
	t.Parallel()
	sender := openBark(webaddress.IsRefused, time.Second, &pages{})
	for _, character := range []string{"a", "漢", "\U0001F600", `"`, "<", "&", "\x01", "\u2028"} {
		outgoing := message{Message: core.Message{Title: wording.AsIs(strings.Repeat(character, 4000)), Body: wording.AsIs(strings.Repeat(character, 4000)), Category: "note"}}
		made := sender.message(t.Context(), fakeDeviceKey, outgoing, time.Now())
		encoded, err := json.Marshal(made)
		if err != nil {
			t.Fatal(err)
		}
		if len(encoded) > 3500 || len(made.Body) == 0 {
			t.Errorf("%q makes %d bytes", character, len(encoded))
		}
	}
}

func TestAPhoneWithoutFirebaseIsNotAskedToTakeAMessageBack(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.registerDrawing(t, map[string]string{"n1": "phone"})
	running.dependencies.Config.FCMCredentialsFile = ""
	running.useNtfy()
	running.start(t)
	running.push(t, core.Message{Title: wording.AsIs("Milk"), Key: "note:1"})
	until.True(t, "the message", func() bool { return len(running.ntfy.sent()) == 1 })
	running.Withdraw("note:1")
	running.push(t, core.Message{Title: wording.AsIs("Bread"), Key: "note:2"})
	until.True(t, "the next message", func() bool { return len(running.ntfy.sent()) == 2 })
	running.finish(t)
}
