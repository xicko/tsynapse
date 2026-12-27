package notifications

import (
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const (
	originalApp = "com.example.chat"
	modifiedApp = "org.sample.torch"
)

type ownPhones struct {
	*harness
	sequences map[string]int
}

func threePhones(t *testing.T) *ownPhones {
	t.Helper()
	h := &ownPhones{harness: newHarness(t), sequences: map[string]int{}}
	h.Devices.Items = nil
	for number := range 3 {
		h.Devices.Items = append(h.Devices.Items, core.Device{ID: shownOn(number + 1).DeviceID})
	}
	return h
}

func (h *ownPhones) show(t *testing.T, phone identity.Caller, app, body string, changes map[string]any) MirrorBatchResult {
	t.Helper()
	h.sequences[phone.DeviceID]++
	made := h.chat(h.sequences[phone.DeviceID], "Ann", body, map[string]any{"appId": app, "shownAs": app + phone.DeviceID})
	maps.Copy(made, changes)
	return h.mirrorBatch(t, h.serve(t, phone), phone, h.batch(nil, made))
}

func (h *ownPhones) showEverywhere(t *testing.T, body string) {
	t.Helper()
	posted := map[string]any{"postedAt": h.ago(0)}
	h.show(t, shownOn(1), originalApp, body, posted)
	h.show(t, shownOn(1), modifiedApp, body, posted)
	h.show(t, shownOn(2), modifiedApp, body, posted)
	h.show(t, shownOn(2), originalApp, body, posted)
	h.show(t, shownOn(3), originalApp, body, posted)
}

func (h *ownPhones) restart(t *testing.T) {
	t.Helper()
	h.service.announcer.end()
	h.service = h.newService()
}

func (h *ownPhones) rings(since int) map[string]int {
	found := map[string]int{}
	for _, message := range h.Push.Sent()[since:] {
		for _, device := range h.Devices.Items {
			if !slices.Contains(append(message.AlreadyShownOn, message.ExcludeDeviceID), device.ID) && !message.Quiet && !slices.Contains(message.QuietOn, device.ID) {
				found[device.ID]++
			}
		}
	}
	return found
}

func TestOneMessageOnThreePhonesWithBothAppsRingsOnce(t *testing.T) {
	t.Parallel()
	h := threePhones(t)
	h.showEverywhere(t, "See you at six")
	for device, count := range h.rings(0) {
		if count > 1 {
			t.Errorf("the first message rings %d times on %s", count, device)
		}
	}
	sent := len(h.Push.Sent())
	h.clock.advance(time.Hour)
	h.showEverywhere(t, "Or at seven")
	h.restart(t)
	h.clock.advance(time.Hour)
	h.showEverywhere(t, "Right after a restart")
	h.restart(t)
	if rings := h.rings(sent); len(rings) != 0 {
		t.Fatalf("copies ring on phones that show the message themselves: %v", rings)
	}
}

func TestARestartInTheMiddleOfAMessageMakesNoSecondOne(t *testing.T) {
	t.Parallel()
	h := threePhones(t)
	posted := map[string]any{"postedAt": h.ago(0)}
	h.show(t, shownOn(1), originalApp, "See you at six", posted)
	h.restart(t)
	h.show(t, shownOn(2), modifiedApp, "See you at six", posted)
	h.show(t, shownOn(3), originalApp, "See you at six", posted)
	h.restart(t)
	if sent := h.Push.Sent(); len(sent) != 1 {
		t.Fatalf("pushed %d messages for one: %+v", len(sent), sent)
	}
}

func TestAPhoneThatShowsItWithoutASoundGetsNoCopy(t *testing.T) {
	t.Parallel()
	for name, changes := range map[string]map[string]any{"silent": {"silent": true}, "read at once": {"dismissed": true}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h := threePhones(t)
			posted := map[string]any{"postedAt": h.ago(0)}
			changes["postedAt"] = h.ago(0)
			h.show(t, shownOn(2), originalApp, "See you at six", changes)
			h.show(t, shownOn(1), originalApp, "See you at six", posted)
			h.restart(t)
			if rings := h.rings(0); rings["phone2"] != 0 || rings["phone3"] != 1 {
				t.Fatalf("rang on %v", rings)
			}
		})
	}
}

func TestAPhoneWithABlockedAppGetsNoCopyOfWhatItShows(t *testing.T) {
	t.Parallel()
	h := threePhones(t)
	block(t, h.serve(t, shownOn(2)), "app", originalApp, "phone2")
	posted := map[string]any{"postedAt": h.ago(0)}
	h.show(t, shownOn(2), originalApp, "See you at six", posted)
	h.show(t, shownOn(1), originalApp, "See you at six", posted)
	h.restart(t)
	if rings := h.rings(0); rings["phone2"] != 0 || rings["phone3"] != 1 {
		t.Fatalf("rang on %v", rings)
	}
}

func TestABusyChatDoesNotRingWhereItIsShown(t *testing.T) {
	t.Parallel()
	h := threePhones(t)
	for number := range 12 {
		h.showEverywhere(t, "Message "+string(rune('a'+number)))
		h.clock.advance(time.Second)
	}
	h.service.announcer.end()
	for device, count := range h.rings(0) {
		if count > 1 {
			t.Errorf("a busy chat rings %d times on %s", count, device)
		}
	}
}

func TestAnOriginalThatComesLaterTakesTheCopyAway(t *testing.T) {
	t.Parallel()
	h := threePhones(t)
	first := h.show(t, shownOn(1), originalApp, "See you at six", nil)
	h.show(t, shownOn(2), modifiedApp, "See you at six", nil)
	if got, want := h.Push.WithdrawnFrom(), []string{"phone2 " + keyOf(first, 0)}; !slices.Equal(got, want) {
		t.Fatalf("took back %q, want %q", got, want)
	}
	h.show(t, shownOn(1), originalApp, "Or at seven", nil)
	h.show(t, shownOn(1), originalApp, "Or at eight", nil)
	h.service.announcer.held.End()
	h.show(t, shownOn(2), originalApp, "Or at seven", nil)
	if got := h.Push.WithdrawnFrom(); len(got) != 1 {
		t.Fatalf("took back a chat with a line that the phone does not show: %q", got)
	}
	h.show(t, shownOn(2), originalApp, "Or at eight", nil)
	if got := h.Push.WithdrawnFrom(); len(got) != 2 {
		t.Fatalf("the copy stays: %q", got)
	}
}

func TestAPhoneThatSharesTheAppButSleepsGetsAQuietCopy(t *testing.T) {
	t.Parallel()
	h := threePhones(t)
	h.showEverywhere(t, "See you at six")
	sent := len(h.Push.Sent())
	h.clock.advance(time.Minute)
	h.show(t, shownOn(1), originalApp, "Or at seven", nil)
	h.show(t, shownOn(2), modifiedApp, "Or at seven", nil)
	h.restart(t)
	messages := h.Push.Sent()[sent:]
	if len(messages) != 1 || !slices.Equal(messages[0].QuietOn, []string{"phone3"}) || !slices.Equal(messages[0].AlreadyShownOn, []string{"phone1", "phone2"}) {
		t.Fatalf("pushed %+v", messages)
	}
}

func TestTheListKnowsWhichOnesAreTheSameMessage(t *testing.T) {
	t.Parallel()
	h := threePhones(t)
	h.showEverywhere(t, "See you at six")
	h.show(t, shownOn(1), originalApp, "Alone", nil)
	api := h.serve(t, shownOn(1))
	items := list(t, api, nil).Items
	original := items[slices.IndexFunc(items, func(one Notification) bool { return one.Body == "See you at six" && one.CopyOf == "" })]
	copies := 0
	for _, one := range items {
		switch {
		case one.Body == "Alone":
			if one.CopyOf != "" || len(one.AlsoOn) != 0 {
				t.Errorf("one that stands alone is listed as %+v", one)
			}
		case one.ID != original.ID:
			copies++
			if one.CopyOf != original.ID {
				t.Errorf("a copy names %q as the first, want %q", one.CopyOf, original.ID)
			}
			fallthrough
		default:
			if len(one.AlsoOn) != 4 {
				t.Errorf("%d others are named", len(one.AlsoOn))
			}
		}
	}
	if copies != 4 {
		t.Errorf("%d copies are listed", copies)
	}
	h.execute(t, "DELETE FROM notifications WHERE id = $1", original.ID)
	left := list(t, api, nil).Items
	if len(left) != 5 {
		t.Fatalf("without the first one %d are left", len(left))
	}
	for _, one := range left {
		if one.Body != "Alone" && (one.CopyOf != original.ID || len(one.AlsoOn) != 3) {
			t.Errorf("without the first one the others are no longer one message: %+v", one)
		}
	}
}

func TestCopiesFromBeforeTheUpdateAreJoined(t *testing.T) {
	t.Parallel()
	h := threePhones(t)
	h.showEverywhere(t, "See you at six")
	h.execute(t, "UPDATE notifications SET copy_of = NULL")
	h.execute(t, "DELETE FROM notification_sharers")
	h.restart(t)
	sent := len(h.Push.Sent())
	h.clock.advance(time.Minute)
	h.showEverywhere(t, "Or at seven")
	h.restart(t)
	if rings := h.rings(sent); len(rings) != 0 {
		t.Errorf("rang on %v", rings)
	}
	alone := 0
	for _, one := range list(t, h.serve(t, shownOn(1)), nil).Items {
		if one.CopyOf == "" {
			alone++
		}
	}
	if alone != 2 {
		t.Errorf("two messages are listed as %d", alone)
	}
}

func TestACountInTheTitleIsNotAnotherMessage(t *testing.T) {
	t.Parallel()
	same := wordsOf("Family: Ann", "See you")
	for _, title := range []string{"Family (3 messages): Ann", "Family (12 new): Ann", "\u200eFamily:  Ann "} {
		if wordsOf(title, "See\u00a0you") != same {
			t.Errorf("%q counts as another title", title)
		}
	}
	if wordsOf("Family: Ben", "See you") == same || wordsOf("Family: Ann", "See you (2)") == same {
		t.Error("another message counts as the same")
	}
	if wordsOf("(3 messages)", "") == "" || wordsOf(" ", "\u200b") != "" {
		t.Error("a text is lost or found where none is")
	}
}

func TestALongTextThatOnePhoneCutsIsTheSameMessage(t *testing.T) {
	t.Parallel()
	h := threePhones(t)
	letter := strings.Repeat("See you at six. ", 70)
	posted := map[string]any{"postedAt": h.ago(0)}
	h.show(t, shownOn(1), originalApp, letter, posted)
	h.show(t, shownOn(2), originalApp, letter[:1024], posted)
	alone := 0
	for _, one := range list(t, h.serve(t, shownOn(1)), nil).Items {
		if one.CopyOf == "" {
			alone++
		}
	}
	if alone != 1 {
		t.Errorf("one message is listed as %d", alone)
	}
	if wordsOf("Ann", letter[:800]) == wordsOf("Ann", letter[:816]) {
		t.Error("two texts that nobody cut count as the same")
	}
}

func TestTwoAppsWithTheSameWordsLaterAreTwoMessages(t *testing.T) {
	t.Parallel()
	h := threePhones(t)
	h.show(t, shownOn(1), originalApp, "ok", nil)
	h.clock.advance(otherAppWithin + time.Second)
	h.show(t, shownOn(1), "com.example.mail", "ok", nil)
	if sent := h.Push.Sent(); len(sent) != 2 {
		t.Fatalf("pushed %d messages", len(sent))
	}
}
