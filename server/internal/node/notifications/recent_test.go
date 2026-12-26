package notifications

import (
	"slices"
	"strconv"
	"testing"
	"time"
)

func (p posted) replacing(id string) posted {
	p.id, p.replaces = id, true
	return p
}

func (p posted) named(id string) posted {
	p.id = id
	return p
}

func titled(title, body string) posted {
	return posted{appID: "org.example.App", title: title, body: body, at: noon}
}

func TestWhatIsSentWhenANotificationChanges(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		posts []posted
		want  []string
	}{
		"a message with a percentage": {
			[]posted{chat("hi").replacing("7"), chat("the sale is 50% off, buy it?").replacing("7"), chat("Battery is at 5%, call you later").replacing("7")},
			[]string{"hi", "the sale is 50% off, buy it?", "Battery is at 5%, call you later"},
		},
		"a state that comes back": {
			[]posted{titled("VPN", "Connected"), titled("VPN", "Disconnected").replacing("7"), titled("VPN", "Connected").replacing("7")},
			[]string{"Connected", "Disconnected", "Connected"},
		},
		"a chat of GNOME": {
			[]posted{chat("yes").named("ann"), chat("no").named("ann"), chat("yes").named("ann")},
			[]string{"yes", "no", "yes"},
		},
		"a message of GNOME that is shown again": {
			[]posted{chat("yes").named("ann"), chat("yes").named("ann"), chat("no").named("ann"), chat("no").named("ann")},
			[]string{"yes", "no"},
		},
		"two chats of GNOME": {
			[]posted{chat("yes").named("ann"), chat("yes").named("bob"), chat("yes").named("bob")},
			[]string{"yes", "yes"},
		},
		"two notifications of one app": {
			[]posted{titled("VPN", "Connected"), titled("VPN", "Connecting"), titled("VPN", "Connected").replacing("8")},
			[]string{"Connected", "Connecting", "Connected"},
		},
		"one that was replaced before and another": {
			[]posted{titled("VPN", "Connected").replacing("7"), titled("VPN", "Connected").replacing("8"), titled("VPN", "Connected").replacing("8")},
			[]string{"Connected", "Connected"},
		},
		"the same words in another app": {
			[]posted{chat("yes"), {appID: "org.example.App", title: "Ann", body: "yes", replaces: true, at: noon}},
			[]string{"yes", "yes"},
		},
		"the same words as a new message": {
			[]posted{chat("ok"), chat("ok")},
			[]string{"ok", "ok"},
		},
		"a download": {
			[]posted{
				titled("film.mkv", "0 % of 2 GB"), titled("film.mkv", "35 % of 2 GB").replacing("7"), titled("film.mkv", "40.5 % of 2 GB").replacing("7"),
				titled("film.mkv", "Complete").replacing("7"),
			},
			[]string{"0 % of 2 GB", "Complete"},
		},
		"a download that names other units on the way": {
			[]posted{
				titled("film.mkv", "1%, 9 minutes left").replacing("7"), titled("film.mkv", "2%, 8 minutes left").replacing("7"),
				titled("film.mkv", "95%, 50 seconds left").replacing("7"), titled("film.mkv", "Paused").replacing("7"),
			},
			[]string{"1%, 9 minutes left", "Paused"},
		},
		"a code that changes": {
			[]posted{titled("Bank", "code 123456").replacing("7"), titled("Bank", "code 654321").replacing("7")},
			[]string{"code 123456", "code 654321"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			executor := newExecutor(nil, nil, nil)
			for _, post := range test.posts {
				executor.accept(post)
			}
			var got []string
			for _, entry := range executor.outbox.entries {
				got = append(got, entry.content.Body)
			}
			if !slices.Equal(got, test.want) {
				t.Fatalf("sent %q, want %q", got, test.want)
			}
		})
	}
}

func TestTheSameNotificationIsNewsAgainLater(t *testing.T) {
	t.Parallel()
	clock := &ownClock{value: noon}
	seen := newRecent(clock.now)
	reminder := titled("Reminder", "Stand up").replacing("7")
	progress := titled("film.mkv", "35 %").replacing("8")
	if seen.saysNothingNew(reminder) || seen.saysNothingNew(progress) {
		t.Fatal("the first one says nothing new")
	}
	for range 3 {
		clock.value = clock.value.Add(repeatWindow - time.Second)
		if !seen.saysNothingNew(reminder) || !seen.saysNothingNew(progress) {
			t.Fatal("the same notification was shown again and is news")
		}
	}
	clock.value = clock.value.Add(repeatWindow)
	if seen.saysNothingNew(reminder) || seen.saysNothingNew(progress) {
		t.Fatal("a notification of long ago hides this one")
	}
}

func TestRemembersAFewNotificationsOnly(t *testing.T) {
	t.Parallel()
	seen := newRecent((&ownClock{value: noon}).now)
	for number := range mostRemembered + 20 {
		seen.saysNothingNew(chat(strconv.Itoa(number)))
	}
	if len(seen.shown) != mostRemembered {
		t.Fatalf("remembers %d notifications, want %d", len(seen.shown), mostRemembered)
	}
}
