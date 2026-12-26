package security

import (
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) failedFrom(address string, count int64, ago time.Duration) nodelink.FailedLogins {
	failed := nodelink.FailedLogins{Service: nodelink.LoginSSH, Count: count, FirstAt: b.now.Add(-ago - time.Minute), LastAt: b.now.Add(-ago)}
	if address != "" {
		failed.Address = netip.MustParseAddr(address)
	}
	return failed
}

func (b *bench) aFewFrom(address string, count int64, ago time.Duration) nodelink.FailedLogins {
	few := b.failedFrom(address, count, ago)
	few.Few = true
	return few
}

func TestSlowGuessingNamesItsAddressWhenItIsTheOnlyOne(t *testing.T) {
	t.Parallel()
	const guesser, neighbour = "192.168.1.9", "192.168.1.10"
	const several = "Over SSH from the tailnet or the local network, only a few from each address at a time. More than 50"
	tests := map[string]struct {
		from            []string
		detail          string
		source, address string
	}{
		"an unknown address":     {from: []string{guesser, guesser, guesser}, address: guesser, detail: "Over SSH from 192.168.1.9, which is none of your devices, only a few at a time. More than 50"},
		"a device":               {from: []string{laptopAddress, laptopAddress, laptopAddress}, source: "n1", detail: "Over SSH from laptop, only a few at a time. More than 50"},
		"two addresses":          {from: []string{guesser, neighbour, guesser}, detail: several},
		"a device and a guesser": {from: []string{laptopAddress, guesser, laptopAddress}, detail: several},
		"several in one report":  {from: []string{guesser, "", guesser}, detail: several},
	}
	for name, test := range tests {
		bench := newLoginBench(t)
		for _, address := range test.from {
			bench.now = bench.now.Add(time.Hour)
			if err := bench.reportAll(nodelink.Logins{Failed: []nodelink.FailedLogins{bench.aFewFrom(address, 20, 0)}}); err != nil {
				t.Fatal(err)
			}
		}
		const title = "Many failed logins from nearby on server"
		only := bench.wantListed(title)[0]
		if only.Count != 60 || only.OtherDeviceID != test.source || only.Address != test.address || !strings.HasPrefix(only.Detail, test.detail) {
			t.Errorf("%s: the row = %+v", name, only)
		}
		bench.wantTold(title)
		if body := bench.Push.Sent()[0].Body; !strings.HasPrefix(body, test.detail) {
			t.Errorf("%s: the message says %q", name, body)
		}
	}
}

func TestOnlyManyFailedLoginsNearbyAreTold(t *testing.T) {
	t.Parallel()
	const neighbourAddress = "192.168.1.9"
	bench := newLoginBench(t)
	aFew := bench.aFewFrom("", 3, time.Minute)
	first := nodelink.Logins{Failed: []nodelink.FailedLogins{
		bench.failedFrom("", 300, time.Minute), aFew, bench.failedFrom(laptopAddress, 5, 2*time.Minute), bench.failedFrom(neighbourAddress, 6, 3*time.Minute),
	}}
	more := nodelink.Logins{Failed: []nodelink.FailedLogins{bench.failedFrom("", 20, 0), bench.failedFrom(laptopAddress, 2, 0), bench.failedFrom(laptopAddress, 1, time.Hour)}}
	for _, told := range []nodelink.Logins{first, first, more, first, more} {
		if err := bench.reportAll(told); err != nil {
			t.Fatal(err)
		}
	}
	want := map[string]struct {
		count          int64
		source, detail string
	}{
		"Failed logins from the internet on server":        {count: 320, detail: "Over SSH, also from addresses that are not certain. That is usual"},
		"A few failed logins from nearby on server":        {count: 3, detail: "Over SSH from the tailnet or the local network, only a few from each address at a time. A mistyped"},
		"Failed logins on server":                          {count: 8, source: "n1", detail: "Over SSH from laptop, several times"},
		"Failed logins on server from " + neighbourAddress: {count: 6, detail: "Over SSH from 192.168.1.9, which is none of your devices, several times"},
	}
	items := bench.page("").Items
	for _, item := range items {
		title := item.Title
		if item.Address != "" {
			title += " from " + item.Address
		}
		if wanted := want[title]; item.Count != wanted.count || item.OtherDeviceID != wanted.source || !strings.HasPrefix(item.Detail, wanted.detail) || !item.FirstAt.Before(item.LastAt) {
			t.Errorf("listed %+v, want %+v", item, wanted)
		}
	}
	if len(items) != len(want) {
		t.Errorf("listed %d rows", len(items))
	}
	bench.wantTold("11 failed logins on server")
	if body := bench.Push.Sent()[0].Body; !strings.HasPrefix(body, "From 192.168.1.9 and laptop. If that was not you,") {
		t.Errorf("the message says %q", body)
	}
}

func TestAnOldFirstTimeDoesNotRingAgain(t *testing.T) {
	t.Parallel()
	bench := newLoginBench(t)
	began := bench.now
	for range 20 {
		bench.now = bench.now.Add(time.Minute)
		failed := bench.failedFrom("192.168.1.9", 5, 0)
		failed.FirstAt = bench.now.Add(-25 * time.Hour)
		if err := bench.reportAll(nodelink.Logins{Failed: []nodelink.FailedLogins{failed}}); err != nil {
			t.Fatal(err)
		}
	}
	if only := bench.wantListed("Failed logins on server")[0]; only.Count != 100 || !only.FirstAt.Equal(began.Add(time.Minute-nodelink.LongestFailures)) {
		t.Errorf("the row = %+v", only)
	}
	bench.wantTold("Failed logins on server")
}

func TestInventedAddressesOfFailedLoginsRingThreeTimesADay(t *testing.T) {
	t.Parallel()
	bench := newLoginBench(t)
	address := netip.MustParseAddr("fe80::1")
	const reports = 60
	for range reports {
		bench.now = bench.now.Add(time.Minute)
		address = address.Next()
		if err := bench.reportAll(nodelink.Logins{Failed: []nodelink.FailedLogins{bench.failedFrom(address.String(), 5, 0)}}); err != nil {
			t.Fatal(err)
		}
	}
	items := bench.page("?limit=100").Items
	var counted int64
	for _, item := range items {
		counted += item.Count
	}
	if len(items) != mostAddresses+1 || counted != 5*reports {
		t.Errorf("%d failures in %d rows", counted, len(items))
	}
	bench.wantTold("Failed logins on server", "Failed logins on server", "Failed logins on server")
	if last := bench.Push.Sent()[mostMessages-1]; !strings.HasSuffix(last.Body, lastToday) {
		t.Errorf("the last message = %+v", last)
	}
}

func TestSlowGuessingNearbyRingsOnceADay(t *testing.T) {
	t.Parallel()
	const days, title = 3, "Many failed logins from nearby on server"
	for name, everyHour := range map[string]int64{"one address": 24, "200 addresses": 4800} {
		bench := newLoginBench(t)
		address := netip.MustParseAddr("fe80::1")
		for range mostMessages {
			address = address.Next()
			if err := bench.reportAll(nodelink.Logins{Failed: []nodelink.FailedLogins{bench.failedFrom(address.String(), 5, 0)}}); err != nil {
				t.Fatal(err)
			}
			bench.now = bench.now.Add(time.Minute)
		}
		for range days * 24 {
			if err := bench.reportAll(nodelink.Logins{Failed: []nodelink.FailedLogins{bench.aFewFrom("", everyHour, 0)}}); err != nil {
				t.Fatal(err)
			}
			bench.now = bench.now.Add(time.Hour)
		}
		var rung int
		for _, message := range bench.Push.Sent() {
			if message.Title != title {
				continue
			}
			rung++
			if !strings.Contains(message.Body, "More than 50 within a day look like somebody who guesses slowly.") {
				t.Errorf("%s: the message says %q", name, message.Body)
			}
		}
		if rung != days {
			t.Errorf("%s: it rang %d times in %d days", name, rung, days)
		}
	}
}

func TestAFewMistypedPasswordsNearbyDoNotRing(t *testing.T) {
	t.Parallel()
	bench := newLoginBench(t)
	mistype := func(count int64) {
		t.Helper()
		bench.now = bench.now.Add(time.Hour)
		if err := bench.reportAll(nodelink.Logins{Failed: []nodelink.FailedLogins{bench.aFewFrom("", count, 0)}}); err != nil {
			t.Fatal(err)
		}
	}
	mistype(harmlessFailures - 1)
	mistype(1)
	if only := bench.wantListed("A few failed logins from nearby on server")[0]; only.Count != harmlessFailures || only.Address != "" {
		t.Errorf("the row = %+v", only)
	}
	bench.wantTold()
	mistype(1)
	bench.wantTold("Many failed logins from nearby on server")
}

func TestAServerOnTheInternetGetsOneRowADayAndNeverRings(t *testing.T) {
	t.Parallel()
	bench := newLoginBench(t)
	const days, everyHour = 2, 400
	for range days * 24 {
		if err := bench.reportAll(nodelink.Logins{Failed: []nodelink.FailedLogins{bench.failedFrom("", everyHour, 0)}}); err != nil {
			t.Fatal(err)
		}
		bench.now = bench.now.Add(time.Hour)
	}
	const title = "Failed logins from the internet on server"
	for _, item := range bench.wantListed(title, title) {
		if item.Count != 24*everyHour || item.Address != "" {
			t.Errorf("a day = %+v", item)
		}
	}
	bench.wantTold()
}
