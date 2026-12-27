package notifications

import (
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/until"
)

func shownOn(number int) identity.Caller {
	name := "phone" + strconv.Itoa(number)
	return identity.Caller{DeviceID: name, DeviceName: name}
}

func mail(title string, age time.Duration) arrival {
	made := arrived("Mail", age)
	made.content.Title = title
	return made
}

func (a announced) showOnAll(t *testing.T, title string) {
	t.Helper()
	posted := time.Now()
	for number := range 4 {
		copied := mail(title, 0)
		copied.id = uuid.New()
		copied.content.PostedAt = posted.Add(time.Duration(number) * time.Second)
		a.announce(t.Context(), arrivals{sender: shownOn(number + 1), items: []arrival{copied}})
		until.StillAfter(200 * time.Millisecond)
	}
}

func TestOneEventOnFourPhonesRingsOnce(t *testing.T) {
	inBubble(t, func(t *testing.T, a announced) {
		a.showOnAll(t, "Invoice")
		first := a.after(t, waitForOriginals, 1)[0]
		if first.ExcludeDeviceID != "phone1" || !slices.Equal(first.AlreadyShownOn, []string{"phone1"}) {
			t.Fatalf("the first one was held back: %+v", first)
		}
		a.showOnAll(t, "Another invoice")
		a.after(t, 0, 1)
		second := a.after(t, waitForOriginals, 2)[1]
		if !slices.Equal(second.AlreadyShownOn, []string{"phone1", "phone2", "phone3", "phone4"}) || !second.Urgent {
			t.Fatalf("phones that show the mail get it again: %+v", second)
		}
		a.arrive(t, 0, arrived("Chat", 0))
		a.after(t, 0, 3)
	})
}

func TestTheSameWordsAgainAreAnotherEvent(t *testing.T) {
	inBubble(t, func(t *testing.T, a announced) {
		tell := func(number int, title string) {
			a.announce(t.Context(), arrivals{sender: shownOn(number), items: []arrival{mail(title, 0)}})
		}
		tell(1, "ok")
		tell(1, "ok")
		a.after(t, 0, 2)
		tell(2, "ok")
		tell(2, "ok")
		a.after(t, time.Minute, 2)
		tell(2, "ok")
		a.after(t, waitForOriginals, 3)
		until.StillAfter(sameEventWithin + time.Second)
		tell(1, "ok")
		a.after(t, waitForOriginals, 4)
	})
}

func TestWhatHasNoWordsIsNeverACopy(t *testing.T) {
	inBubble(t, func(t *testing.T, a announced) {
		for number := range 2 {
			silent := arrived("Mail", 0)
			silent.content.Title, silent.content.Body = "", ""
			a.announce(t.Context(), arrivals{sender: shownOn(number), items: []arrival{silent}})
		}
		a.after(t, 0, 2)
	})
}

func TestACatchUpDoesNotCountWhatWasPushedFromAnotherPhone(t *testing.T) {
	inBubble(t, func(t *testing.T, a announced) {
		missed := func() []arrival {
			var found []arrival
			for number := range 10 {
				found = append(found, mail("Mail "+strconv.Itoa(number), time.Hour))
			}
			return found
		}
		a.announce(t.Context(), arrivals{sender: shownOn(1), items: missed()})
		a.announce(t.Context(), arrivals{sender: shownOn(2), items: append(missed(), arrivedOften("Chat", 4, time.Hour)...)})
		sent := a.after(t, settleAfterLast, 2)
		titles := []string{sent[0].Title.String(), sent[1].Title.String()}
		slices.Sort(titles)
		if !slices.Equal(titles, []string{"phone1: 10 earlier notifications", "phone2: 4 earlier notifications"}) {
			t.Fatalf("pushed %q", titles)
		}
	})
}

func TestAHeldMessageIsSentWhenTheHubStops(t *testing.T) {
	inBubble(t, func(t *testing.T, a announced) {
		a.showOnAll(t, "Invoice")
		a.after(t, 0, 1)
		a.arrive(t, 0, mail("Another invoice", 0))
		a.after(t, 0, 1)
		a.end()
		a.after(t, 0, 2)
	})
}

func TestOnlyRecentEventsAreRemembered(t *testing.T) {
	inBubble(t, func(t *testing.T, a announced) {
		for number := range mostEvents + 10 {
			a.events.note(a.sighting("phone1", mail(strconv.Itoa(number), 0).content, uuid.New(), true))
		}
		if remembered := len(a.events.recent); remembered != mostEvents {
			t.Errorf("%d events are remembered", remembered)
		}
		until.StillAfter(rememberEventFor + time.Second)
		a.events.note(a.sighting("phone1", mail("new", 0).content, uuid.New(), true))
		if remembered := len(a.events.recent); remembered != 1 {
			t.Errorf("%d events are remembered after a day", remembered)
		}
	})
}
