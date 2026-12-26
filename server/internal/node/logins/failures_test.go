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
)

func TestOnlyAConnectionThatEndedWithoutALoginIsAFailure(t *testing.T) {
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
		"Disconnecting invalid user 10.0.0.9 port 22 fe80::1%eth0 port 40100: Too many authentication failures [preauth]": "[fe80::1]:40100",
		"Connection closed by 203.0.113.9 port 40100 [preauth]":                                                           "",
		"Disconnected from user guest 100.64.0.1 port 40100":                                                              "",
		"Failed publickey for guest from 100.64.0.1 port 40100 ssh2":                                                      "",
		"Accepted publickey for guest from 100.64.0.1 port 40100 ssh2: ED25519 SHA256:abc":                                "",
		"Invalid user Connection closed by invalid user a 10.0.0.9 port 22 from 203.0.113.9 port 40100":                   "",
		"Connection closed by invalid user admin UNKNOWN port 65535 [preauth]":                                            "",
		"Connection closed by invalid user admin 203.0.113.9 port 99999 [preauth]":                                        "",
	}
	for message, want := range tests {
		got := ""
		if from, isFailure := failureIn(message); isFailure {
			got = from.String()
		}
		if got != want {
			t.Errorf("%q came from %q, want %q", message, got, want)
		}
	}
}

func TestAFewFailuresNearbyAreNotTold(t *testing.T) {
	t.Parallel()
	began := time.Date(2026, 5, 4, 12, 0, 0, 0, time.UTC)
	near, far := netip.MustParseAddr("100.64.0.1"), netip.MustParseAddr("203.0.113.9")
	tests := map[string]struct {
		from    netip.Addr
		every   time.Duration
		times   int
		onePort bool
		want    int
	}{
		"four in a row":                   {from: near, every: time.Second, times: 4},
		"five in a row":                   {from: near, every: time.Second, times: 5, want: 5},
		"every one after the fifth":       {from: near, every: time.Second, times: 8, want: 8},
		"one every three minutes":         {from: near, every: 3 * time.Minute, times: 30},
		"one every two minutes":           {from: near, every: 2 * time.Minute, times: 30, want: 30},
		"several lines of one connection": {from: near, every: time.Second, times: 8, onePort: true},
		"each one from the internet":      {from: far, every: time.Hour, times: 3, want: 3},
		"lines of one from the internet":  {from: far, every: time.Second, times: 3, onePort: true, want: 1},
	}
	for name, test := range tests {
		var told int
		found := newFailures(func(address netip.Addr, _ time.Time) {
			if isFar := !address.IsValid(); isFar != (test.from == far) {
				t.Errorf("%s: told with the address %v", name, address)
			}
			told++
		})
		for number := range test.times {
			port := uint16(40000)
			if !test.onePort {
				port += uint16(number)
			}
			at := began.Add(time.Duration(number) * test.every)
			found.add(netip.AddrPortFrom(test.from, port), at)
			found.forget(at.Add(-failuresWithin))
		}
		if told != test.want {
			t.Errorf("%s: told %d, want %d", name, told, test.want)
		}
		found.forget(began.Add(1000 * time.Hour))
		if len(found.near)+len(found.counted) != 0 {
			t.Errorf("%s: %d addresses and %d connections are never forgotten", name, len(found.near), len(found.counted))
		}
	}
}

type fakeJournal struct {
	mutex    sync.Mutex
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

func (j *fakeJournal) look(_ context.Context, arguments []string, each func(line []byte)) error {
	j.mutex.Lock()
	defer j.mutex.Unlock()
	index := slices.IndexFunc(arguments, func(argument string) bool {
		return strings.HasPrefix(argument, "--since=") || strings.HasPrefix(argument, "--after-cursor=")
	})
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
		time.Sleep(lookEvery + time.Second)
		<-keeper.News()
		first := keeper.Waiting()
		if !first.Sees.FailedLogins {
			t.Error("it does not say that it sees failed logins")
		}
		wantCounts(t, first, map[string]int64{"invalid IP": 3, "192.168.1.9": 5})

		source.fail("192.168.1.9", 2)
		time.Sleep(lookEvery)
		wantCounts(t, keeper.Waiting(), map[string]int64{"invalid IP": 3, "192.168.1.9": 5})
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
		time.Sleep(lookEvery + time.Second)
		wantCounts(t, keeper.Waiting(), map[string]int64{"invalid IP": 3000})
	})
}

func wantCounts(t *testing.T, waiting nodelink.Logins, want map[string]int64) {
	t.Helper()
	got := map[string]int64{}
	for _, failed := range waiting.Failed {
		got[failed.Address.String()] = failed.Count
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
