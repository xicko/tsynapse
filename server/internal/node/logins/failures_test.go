package logins

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	theUnknown = "?"
	nothing    = ""
)

func TestTheSourceOfAFailureIsNotWhatItsNameSays(t *testing.T) {
	t.Parallel()
	tests := map[string]string{
		"Connection closed by authenticating user guest 100.64.0.1 port 40100 [preauth]":                                  "100.64.0.1:40100",
		"Connection closed by invalid user admin 203.0.113.9 port 40100 [preauth]":                                        "203.0.113.9:40100",
		"Connection reset by authenticating user root 203.0.113.9 port 40100 [preauth]":                                   "203.0.113.9:40100",
		"Disconnected from invalid user admin fd7a:115c:a1e0::1 port 40100 [preauth]":                                     "[fd7a:115c:a1e0::1]:40100",
		"Disconnecting authenticating user guest ::ffff:10.0.0.9 port 40100: Too many authentication failures [preauth]":  "10.0.0.9:40100",
		"Connection closed by invalid user  203.0.113.9 port 40100 [preauth]":                                             "203.0.113.9:40100",
		"Connection closed by invalid user a 10.0.0.9 port 22 203.0.113.9 port 40100 [preauth]":                           "203.0.113.9:40100",
		"Connection closed by invalid user a 10.0.0.9 port 22: b [preauth] 203.0.113.9 port 40100 [preauth]":              "203.0.113.9:40100",
		"Connection closed by invalid user a 10.0.0.9 port 203.0.113.9 port 40100 [preauth]":                              "203.0.113.9:40100",
		"Disconnecting invalid user 10.0.0.9 port 22 fe80::1%eth0 port 40100: Too many authentication failures [preauth]": theUnknown,
		"Connection closed by 203.0.113.9 port 40100 [preauth]":                                                           nothing,
		"Disconnected from user guest 100.64.0.1 port 40100":                                                              nothing,
		"Failed publickey for guest from 100.64.0.1 port 40100 ssh2":                                                      nothing,
		"Accepted publickey for guest from 100.64.0.1 port 40100 ssh2: ED25519 SHA256:abc":                                nothing,
		"Accepted password for guest from 100.64.0.1 port 40100 ssh2":                                                     nothing,
		"Invalid user Connection closed by invalid user a 10.0.0.9 port 22 from 203.0.113.9 port 40100":                   nothing,
		"Connection closed by invalid user admin UNKNOWN port 65535 [preauth]":                                            nothing,
		"Connection closed by invalid user admin 203.0.113.9 port 99999 [preauth]":                                        nothing,

		"Failed password for root from 127.0.0.1 port 57682 ssh2":                                                                                                           "127.0.0.1:57682",
		"Failed password for invalid user a from 127.0.0.1 port 55638 ssh2":                                                                                                 "127.0.0.1:55638",
		"Failed password for invalid user a from 10.0.0.9 port 22 ssh2 from 203.0.113.9 port 40100 ssh2":                                                                    "203.0.113.9:40100",
		"Failed password for invalid user a from 10.0.0.9 port 22 ssh2 from 203.0.113.9 port 40100 ssh2: b":                                                                 nothing,
		"Invalid user a from 127.0.0.1 port 55638":                                                                                                                          nothing,
		"maximum authentication attempts exceeded for root from 127.0.0.1 port 42930 ssh2 [preauth]":                                                                        nothing,
		"Disconnecting authenticating user root 127.0.0.1 port 42930: Too many authentication failures [preauth]":                                                           "127.0.0.1:42930",
		"Disconnecting invalid user a 127.0.0.1 port 55638: Change of username or service not allowed: (a,ssh-connection) -> (xxxxxxxxxxxxxxx 100.64.0.1 port 22 [preauth]": theUnknown,
		"Disconnecting invalid user a 127.0.0.1 port 55646: Change of username or service not allowed: (a,ssh-connection) -> (b,x fd7a:115c:a1e0::1 port 22: y) [preauth]":  theUnknown,
		"Disconnecting invalid user a 127.0.0.1 port 57672: Change of username or service not allowed: (a,ssh-connection) -> (b,x 192.168.1.1 port 22: y) [preauth]":        theUnknown,
		"Disconnecting invalid user a 127.0.0.1 port 34422: bad service request x 100.64.0.1 port 22: Too many authentication failures [preauth]":                           theUnknown,
		"Disconnecting invalid user a 127.0.0.1 port 34416: bad service request x 100.64.0.1 port 22 [preauth]":                                                             theUnknown,
	}
	const oddSign, closedBy, resetBy = `\\377`, "Connection closed by invalid user ", "Connection reset by invalid user "
	for _, cut := range []struct {
		length int
		line   string
	}{
		{500, closedBy + strings.Repeat(oddSign, 88) + "xxxx 100.64.0.1 port 30001"},
		{500, "Disconnecting invalid user " + strings.Repeat(oddSign, 90) + "x 100.64.0.1 port 30005"},
		{499, closedBy + strings.Repeat(oddSign, 88) + "xxx 100.64.0.7 port 33001"},
		{399, resetBy + strings.Repeat(oddSign, 70) + " 10.0.0.1 port 1"},
	} {
		if len(cut.line) != cut.length {
			t.Fatalf("a line has %d characters, want %d: %q", len(cut.line), cut.length, cut.line)
		}
		tests[cut.line] = theUnknown
	}
	const longAddress = "2001:1db8:1111:2222:3333:4444:5555:6666"
	tests["Failed password for invalid user "+strings.Repeat("x", 100)+" from "+longAddress+" port 43704 ssh2"] = "[" + longAddress + "]:43704"
	tests["Failed password for invalid user "+strings.Repeat(`\303\277`, 50)+" from "+longAddress+" port 43704 ssh2"] = theUnknown

	for message, want := range tests {
		got := nothing
		if seen, isFailure := failureIn(message, false); isFailure {
			var told source
			newFailures(func(from source, _ time.Time) { told = from }).add(seen, time.Unix(0, 0))
			if got = theUnknown; len(seen.sources) == 1 {
				got = seen.sources[0].String()
			} else if told != outside {
				t.Errorf("%q is counted for %v", message, told)
			}
		}
		if got != want {
			t.Errorf("%q came from %q, want %q", message, got, want)
		}
	}
}

func closed(address netip.Addr, port int) failure {
	return failure{sources: []netip.AddrPort{netip.AddrPortFrom(address, uint16(port))}}
}

func TestOnlyManyFailuresOfOneAddressNearbyNameIt(t *testing.T) {
	t.Parallel()
	began := time.Date(2026, 5, 4, 12, 0, 0, 0, time.UTC)
	near, far := netip.MustParseAddr("100.64.0.1"), netip.MustParseAddr("203.0.113.9")
	tests := map[string]struct {
		from       netip.Addr
		every      time.Duration
		times      int
		onePort    bool
		isPassword bool
		named, few int
		far        int
	}{
		"four in a row":                    {from: near, every: time.Second, times: 4, few: 4},
		"five in a row":                    {from: near, every: time.Second, times: 5, named: 5},
		"every one after the fifth":        {from: near, every: time.Second, times: 8, named: 8},
		"one every three minutes":          {from: near, every: 3 * time.Minute, times: 30, few: 30},
		"one every two minutes":            {from: near, every: 2 * time.Minute, times: 30, named: 30},
		"several lines of one connection":  {from: near, every: time.Second, times: 8, onePort: true, few: 1},
		"four passwords, then silence":     {from: near, every: time.Second, times: 4, onePort: true, isPassword: true, few: 4},
		"six passwords of one connection":  {from: near, every: time.Second, times: 6, onePort: true, isPassword: true, named: 6},
		"each one from the internet":       {from: far, every: time.Hour, times: 3, far: 3},
		"lines of one from the internet":   {from: far, every: time.Second, times: 3, onePort: true, far: 1},
		"four passwords from the internet": {from: far, every: time.Second, times: 4, onePort: true, isPassword: true, far: 4},
	}
	for name, test := range tests {
		told := map[source]int{}
		found := newFailures(func(from source, _ time.Time) { told[from.counted()]++ })
		for number := range test.times {
			port := 40000
			if !test.onePort {
				port += number
			}
			at := began.Add(time.Duration(number) * test.every)
			seen := closed(test.from, port)
			seen.isPassword = test.isPassword
			found.add(seen, at)
			if test.isPassword {
				found.add(closed(test.from, port), at)
			}
			found.forget(at.Add(-failuresWithin))
		}
		found.forget(began.Add(1000 * time.Hour))
		if told[source{address: near}] != test.named || told[aFewNearby] != test.few || told[outside] != test.far {
			t.Errorf("%s: told %v", name, told)
		}
		if len(found.near)+len(found.counted) != 0 {
			t.Errorf("%s: %d addresses and %d connections are never forgotten", name, len(found.near), len(found.counted))
		}
	}
}

func TestAThousandAddressesNearbyHideNothing(t *testing.T) {
	t.Parallel()
	told := map[source]int{}
	found := newFailures(func(from source, _ time.Time) { told[from.counted()]++ })
	at, address := time.Unix(0, 0), netip.MustParseAddr("fe80::1")
	const crowd = mostNear + 200
	for range crowd {
		address = address.Next()
		at = at.Add(time.Millisecond)
		for number := range enoughFailures - 1 {
			found.add(closed(address, 1000+number), at)
		}
	}
	attacker := netip.MustParseAddr("192.168.1.9")
	for number := range 50 {
		found.add(closed(attacker, 1000+number), at)
	}
	if len(found.near) != mostNear {
		t.Errorf("%d addresses are followed", len(found.near))
	}
	found.forget(at.Add(time.Hour))
	if named, few := told[source{address: attacker}], told[aFewNearby]; named != 50 || few != crowd*(enoughFailures-1) {
		t.Errorf("%d failures are named and %d counted, want 50 and %d", named, few, crowd*(enoughFailures-1))
	}
}

type fakeJournal struct {
	mutex    sync.Mutex
	isGone   bool
	isSilent bool
	entries  []string
	read     int
	places   []string
	problems []error
}

func (j *fakeJournal) fail(address string, times int) {
	j.mutex.Lock()
	defer j.mutex.Unlock()
	for range times {
		number := len(j.entries) + 1
		j.entries = append(j.entries, fmt.Sprintf(
			`{"__CURSOR":"c%d","__REALTIME_TIMESTAMP":"%d","MESSAGE":"Connection closed by invalid user admin %s port %d [preauth]"}`,
			number, time.Now().UnixMicro()+int64(number), address, 40000+number,
		))
	}
}

func (j *fakeJournal) turnSilent(isSilent bool) {
	j.mutex.Lock()
	defer j.mutex.Unlock()
	j.isSilent = isSilent
}

func (j *fakeJournal) look(ctx context.Context, arguments []string, each func(line []byte)) error {
	j.mutex.Lock()
	defer j.mutex.Unlock()
	if j.isSilent {
		j.mutex.Unlock()
		<-ctx.Done()
		j.mutex.Lock()
		return ctx.Err()
	}
	index := slices.IndexFunc(arguments, func(argument string) bool {
		return strings.HasPrefix(argument, "--since=") || strings.HasPrefix(argument, "--after-cursor=")
	})
	if index < 0 {
		if !j.isGone {
			each([]byte(`{"__CURSOR":"c0"}`))
		}
		return nil
	}
	j.places = append(j.places, arguments[index])
	if len(j.problems) > 0 {
		problem := j.problems[0]
		j.problems = j.problems[1:]
		if problem != nil {
			return problem
		}
	}
	for ; j.read < len(j.entries); j.read++ {
		each([]byte(j.entries[j.read]))
	}
	return nil
}

func TestFailedLoginsAreCountedUntilTheHubHasThem(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := &fakeJournal{problems: []error{errors.New("not allowed")}}
		keeper := keeping(nil, source.look, slog.New(slog.DiscardHandler))
		ctx, end := context.WithCancel(t.Context())
		defer end()
		go keeper.Run(ctx)
		synctest.Wait()
		if waiting := keeper.Waiting(); waiting.Sees.FailedLogins {
			t.Fatal("it claims to see what it may not read")
		}

		source.fail("203.0.113.9", 3)
		source.fail("192.168.1.9", 5)
		until.StillAfter(2*lookEvery + time.Second)
		<-keeper.News()
		first := keeper.Waiting()
		if !first.Sees.FailedLogins {
			t.Error("it does not say that it sees failed logins")
		}
		wantCounts(t, first, map[string]int64{"outside": 3, "192.168.1.9": 5})

		source.fail("192.168.1.9", 2)
		until.StillAfter(lookEvery)
		wantCounts(t, keeper.Waiting(), map[string]int64{"outside": 3, "192.168.1.9": 5})
		keeper.Told(first)
		wantCounts(t, keeper.Waiting(), map[string]int64{"192.168.1.9": 2})
		keeper.Told(keeper.Waiting())
		wantCounts(t, keeper.Waiting(), map[string]int64{})
		end()
		synctest.Wait()
		if last := source.places[len(source.places)-1]; last != "--after-cursor=c8" || !strings.HasPrefix(source.places[1], "--since=@") {
			t.Errorf("it read from %q", source.places)
		}
	})
}

func TestThousandsOfAddressesFromTheInternetAreOneNumber(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := &fakeJournal{}
		keeper := keeping(nil, source.look, slog.New(slog.DiscardHandler))
		ctx, end := context.WithCancel(t.Context())
		defer end()
		go keeper.Run(ctx)
		for number := range 3000 {
			source.fail(fmt.Sprintf("2001:db8::%x", number+1), 1)
		}
		until.StillAfter(lookEvery + time.Second)
		wantCounts(t, keeper.Waiting(), map[string]int64{"outside": 3000})
	})
}

func addressOf(failed nodelink.FailedLogins) string {
	if !failed.Address.IsValid() {
		return ""
	}
	return failed.Address.String()
}

func wantCounts(t *testing.T, waiting nodelink.Logins, want map[string]int64) {
	t.Helper()
	got := map[string]int64{}
	for _, failed := range waiting.Failed {
		from := "outside"
		switch {
		case failed.Few:
			from = strings.TrimSpace("a few " + addressOf(failed))
		case failed.Address.IsValid():
			from = failed.Address.String()
		}
		got[from] += failed.Count
		if failed.FirstAt.After(failed.LastAt) || failed.Service != nodelink.LoginSSH {
			t.Errorf("failed logins = %+v", failed)
		}
	}
	if len(got) != len(want) {
		t.Fatalf("counted %v, want %v", got, want)
	}
	for address, count := range want {
		if got[address] != count {
			t.Fatalf("counted %v, want %v", got, want)
		}
	}
}

func TestAComputerWithoutAJournalDoesNotClaimToSeeFailures(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := &fakeJournal{isGone: true}
		keeper := keeping(nil, source.look, slog.New(slog.DiscardHandler))
		ctx, end := context.WithCancel(t.Context())
		defer end()
		go keeper.Run(ctx)
		until.StillAfter(lookEvery + time.Second)
		if keeper.Waiting().Sees.FailedLogins {
			t.Error("it claims to see failed logins without a journal")
		}
		source.mutex.Lock()
		source.isGone = false
		source.mutex.Unlock()
		source.fail("203.0.113.9", 2)
		until.StillAfter(4 * lookEvery)
		if waiting := keeper.Waiting(); !waiting.Sees.FailedLogins {
			t.Error("it does not say that it sees failed logins by now")
		} else {
			wantCounts(t, waiting, map[string]int64{"outside": 2})
		}
	})
}

func TestAJournalThatHangsIsNotSeen(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := &fakeJournal{}
		var log strings.Builder
		keeper := keeping(nil, source.look, slog.New(slog.NewTextHandler(&log, nil)))
		ctx, end := context.WithCancel(t.Context())
		defer end()
		go keeper.Run(ctx)
		until.StillAfter(time.Second)
		if !keeper.Waiting().Sees.FailedLogins {
			t.Fatal("it does not say that it sees failed logins")
		}

		source.turnSilent(true)
		source.fail("203.0.113.9", 3)
		until.StillAfter(lookEvery + journalLimit)
		if keeper.Waiting().Sees.FailedLogins {
			t.Error("it claims to see failed logins in a journal that does not answer")
		}
		source.turnSilent(false)
		until.StillAfter(2*lookEvery + time.Second)
		waiting := keeper.Waiting()
		if !waiting.Sees.FailedLogins {
			t.Error("it does not say that it sees failed logins again")
		}
		wantCounts(t, waiting, map[string]int64{"outside": 3})
		end()
		synctest.Wait()
		if !strings.Contains(log.String(), errSilentJournal.Error()) {
			t.Errorf("the log says %q", log.String())
		}
	})
}

func TestFailuresWaitForTheHubByTheHour(t *testing.T) {
	t.Parallel()
	keeper := keeping(nil, nil, slog.New(slog.DiscardHandler))
	began := time.Date(2026, 5, 4, 12, 30, 0, 0, time.UTC)
	const days = 60
	for hour := range days * 24 {
		keeper.addFailure(outside, began.Add(time.Duration(hour)*time.Hour))
		keeper.addFailure(outside, began.Add(time.Duration(hour)*time.Hour-time.Minute))
	}
	if len(keeper.failed) != 2*mostWaiting {
		t.Fatalf("%d hours wait", len(keeper.failed))
	}
	first := keeper.Waiting().Failed
	if len(first) != nodelink.MostLogins || !first[0].LastAt.Equal(began.Add((days*24-2*mostWaiting)*time.Hour)) {
		t.Errorf("%d hours are told, the first is %+v", len(first), first[0])
	}
	for _, failed := range first {
		if failed.Count != 2 || failed.LastAt.Sub(failed.FirstAt) != time.Minute {
			t.Errorf("an hour = %+v", failed)
		}
	}

	if len(keeper.news) > 0 {
		t.Error("every failure is told on its own")
	}
	keeper.announceFailures()
	if len(keeper.news) != 1 {
		t.Error("nobody hears of the failures")
	}

	crowded := keeping(nil, nil, slog.New(slog.DiscardHandler))
	address := netip.MustParseAddr("fe80::1")
	for range mostWaiting + 50 {
		crowded.addFailure(source{address: address}, began)
		address = address.Next()
	}
	if folded := crowded.failed[counter{from: aFewNearby, hour: began.Truncate(time.Hour)}]; folded.Count != 50 || !folded.Few || folded.Address.IsValid() {
		t.Errorf("what is beyond = %+v", folded)
	}
}
