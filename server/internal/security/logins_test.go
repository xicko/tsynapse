package security

import (
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/security/store"
)

const (
	laptopAddress   = "100.64.0.1"
	strangerAddress = "203.0.113.9"
)

func newLoginBench(t *testing.T) *bench {
	t.Helper()
	made := newBench(t)
	made.Devices.Items = []core.Device{{ID: "n1", Name: "laptop.example.ts.net"}, {ID: "n2", Name: "server.example.ts.net"}}
	made.Places.At = map[netip.Addr]string{netip.MustParseAddr(laptopAddress): "n1"}
	return made
}

func (b *bench) loginFrom(address string, ago time.Duration) nodelink.Login {
	login := nodelink.Login{Service: nodelink.LoginSSH, At: b.now.Add(-ago)}
	if address != "" {
		login.Address = netip.MustParseAddr(address)
	}
	return login
}

func (b *bench) report(logins ...nodelink.Login) error {
	b.t.Helper()
	return b.reportAll(nodelink.Logins{Logins: logins})
}

func (b *bench) reportAll(told nodelink.Logins) error {
	b.t.Helper()
	body, err := json.Marshal(told)
	if err != nil {
		b.t.Fatal(err)
	}
	_, err = b.service.LinkHandlers("n2")[nodelink.MethodLogins](b.t.Context(), body, nil)
	return err
}

func TestALoginIsToldOnlyWhenItsSourceIsUnknown(t *testing.T) {
	t.Parallel()
	bench := newLoginBench(t)
	if err := bench.report(bench.loginFrom(laptopAddress, time.Minute), bench.loginFrom(strangerAddress, 2*time.Minute), bench.loginFrom("", 3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	items := bench.wantListed("Login on server", "Unknown login on server", "Unknown login on server")
	if known := items[0]; known.Detail != "Over SSH from laptop." || known.Address != "" || known.OtherDeviceID != "n1" || known.DeviceID != "n2" {
		t.Errorf("the known login = %+v", known)
	}
	if unknown := items[1]; unknown.Address != strangerAddress || !strings.HasPrefix(unknown.Detail, "Over SSH from "+strangerAddress+", which is none of your devices.") {
		t.Errorf("the unknown login = %+v", unknown)
	}
	if nameless := items[2]; nameless.Address != "" || !strings.Contains(nameless.Detail, "does not name") {
		t.Errorf("the login without an address = %+v", nameless)
	}
	bench.wantTold("2 unknown logins on server")
	if sent := bench.Push.Sent()[0]; sent.Key != "security:unknown-login:n2" || !strings.HasPrefix(sent.Body, "From an address that the computer does not name and "+strangerAddress+". If that was not you,") {
		t.Errorf("message = %+v", sent)
	}

	bench.now = bench.now.Add(joinedWithin)
	if err := bench.report(bench.loginFrom(strangerAddress, 0)); err != nil {
		t.Fatal(err)
	}
	if sent := bench.Push.Sent()[1]; sent.Title != "Unknown login on server" || sent.Key != "security:unknown-login:n2:"+strangerAddress || sent.ExcludeDeviceID != "" {
		t.Errorf("message = %+v", sent)
	}
}

func TestASessionThatIsNamedAgainIsNotJudgedAgain(t *testing.T) {
	t.Parallel()
	bench := newLoginBench(t)
	home := netip.MustParseAddr("192.168.7.20")
	bench.Places.At[home] = "n1"
	open := bench.loginFrom(home.String(), time.Hour)
	for range 3 {
		if err := bench.report(open); err != nil {
			t.Fatal(err)
		}
		delete(bench.Places.At, home)
		bench.now = bench.now.Add(2 * 24 * time.Hour)
	}
	if only := bench.wantListed("Login on server")[0]; only.Count != 1 {
		t.Errorf("the row = %+v", only)
	}
	bench.wantTold()

	bench.now = open.At.Add(loginsKnownFor)
	if err := bench.service.expire(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := bench.report(open); err != nil {
		t.Fatal(err)
	}
	bench.wantListed("Login on server")

	bench.choose(core.KnownLogin, off)
	bench.Places.At[home] = "n1"
	unwanted := bench.loginFrom(home.String(), time.Minute)
	if err := bench.report(unwanted); err != nil {
		t.Fatal(err)
	}
	delete(bench.Places.At, home)
	if err := bench.report(unwanted); err != nil {
		t.Fatal(err)
	}
	bench.wantTold()
}

func strangers(from uint32, at time.Time) []nodelink.Login {
	logins := make([]nodelink.Login, 0, nodelink.MostLogins)
	for number := range uint32(nodelink.MostLogins) {
		address := netip.MustParseAddr("2001:db8::").As16()
		binary.BigEndian.PutUint32(address[12:], from+number)
		logins = append(logins, nodelink.Login{Service: nodelink.LoginSSH, Address: netip.AddrFrom16(address), At: at})
	}
	return logins
}

func TestInventedAddressesFillNeitherTheListNorThePhone(t *testing.T) {
	t.Parallel()
	bench := newLoginBench(t)
	const calls = 5
	for call := range uint32(calls) {
		if err := bench.report(strangers(call*nodelink.MostLogins, bench.now)...); err != nil {
			t.Fatal(err)
		}
	}
	items := bench.page("").Items
	if len(items) != mostAddresses+1 {
		t.Fatalf("%d rows, want %d", len(items), mostAddresses+1)
	}
	var counted int64
	for _, item := range items {
		counted += item.Count
		if item.Address == "" && (item.Count < 2 || !strings.HasPrefix(item.Detail, "Over SSH from more addresses that are none of your devices, after 20 others within a day.")) {
			t.Errorf("the row of the other addresses = %+v", item)
		}
	}
	if counted != calls*nodelink.MostLogins {
		t.Errorf("counted %d logins, want %d", counted, calls*nodelink.MostLogins)
	}
	bench.wantTold("100 unknown logins on server")
	if body := bench.Push.Sent()[0].Body; !strings.HasPrefix(body, "From 2001:db8::") || !strings.Contains(body, " and at least 18 more. If that was not you,") {
		t.Errorf("the message says %q", body)
	}

	bench.now = bench.now.Add(time.Hour)
	if err := bench.service.noteLogins(t.Context(), "n1", []nodelink.Login{bench.loginFrom(strangerAddress, 0)}); err != nil {
		t.Fatal(err)
	}
	bench.wantTold("Unknown login on laptop")
}

func TestEachNewStrangerRingsUpToThreeTimesADay(t *testing.T) {
	t.Parallel()
	bench := newLoginBench(t)
	began := bench.now
	for _, step := range []struct {
		address string
		rings   bool
		isLast  bool
	}{
		{address: "203.0.113.1", rings: true},
		{address: "203.0.113.1"},
		{address: "203.0.113.2", rings: true},
		{address: "203.0.113.1"},
		{address: "203.0.113.3", rings: true, isLast: true},
		{address: "203.0.113.4"},
		{address: "203.0.113.2"},
	} {
		if err := bench.report(bench.loginFrom(step.address, 0)); err != nil {
			t.Fatal(err)
		}
		if !step.rings {
			bench.wantTold()
		} else {
			bench.wantTold("Unknown login on server")
			last := bench.Push.Sent()[bench.told-1]
			if !strings.Contains(last.Body, step.address) || !strings.HasSuffix(last.Key, step.address) || strings.HasSuffix(last.Body, lastToday) != step.isLast {
				t.Errorf("the message about %s = %+v", step.address, last)
			}
		}
		bench.now = bench.now.Add(time.Hour)
	}
	if err := bench.service.noteLogins(t.Context(), "n1", []nodelink.Login{bench.loginFrom("203.0.113.4", 0)}); err != nil {
		t.Fatal(err)
	}
	bench.wantTold("Unknown login on laptop")

	bench.now = began.Add(joinedWithin)
	bench.service.tellOwed(t.Context())
	bench.wantTold()
	for _, address := range []string{"203.0.113.4", "203.0.113.5"} {
		if err := bench.report(bench.loginFrom(address, 0)); err != nil {
			t.Fatal(err)
		}
	}
	bench.wantTold("Unknown login on server")
	if items := bench.page("").Items; len(items) != 6 {
		t.Errorf("listed %q", titlesOf(items))
	}
}

func TestTheThirdMessageSaysSoAmongOthers(t *testing.T) {
	t.Parallel()
	bench := newLoginBench(t)
	stranger := func(number int) core.SecurityEvent {
		return core.SecurityEvent{Kind: core.UnknownLogin, DeviceID: "n2", DeviceName: "server", Service: "ssh", Address: fmt.Sprintf("203.0.113.%d", number)}
	}
	for number := range mostMessages - 1 {
		bench.note(stranger(number))
		bench.now = bench.now.Add(time.Minute)
	}
	bench.note(stranger(mostMessages), newDevice("n4", "tablet"))
	if last := bench.Push.Sent()[mostMessages-1]; last.Body != "New device: tablet\nUnknown login on server. "+lastToday {
		t.Errorf("message = %+v", last)
	}
}

func TestLoginsOfThePastDoNotRingForever(t *testing.T) {
	t.Parallel()
	bench := newLoginBench(t)
	const days = 20
	for day := range days {
		if err := bench.report(bench.loginFrom(strangerAddress, time.Duration(days-day)*25*time.Hour)); err != nil {
			t.Fatal(err)
		}
		bench.now = bench.now.Add(time.Minute)
	}
	if items := bench.page("").Items; len(items) != 6 {
		t.Errorf("%d rows, want the 6 of the last week", len(items))
	}
	bench.wantTold("Unknown login on server", "Unknown login on server", "Unknown login on server")
}

func TestLoginsThatComeOutOfOrderJoinTheirDay(t *testing.T) {
	t.Parallel()
	bench := newLoginBench(t)
	for _, ago := range []time.Duration{5 * time.Hour, 10 * time.Hour, 7 * time.Hour, 26 * time.Hour, 30 * time.Hour} {
		if err := bench.report(bench.loginFrom(strangerAddress, ago)); err != nil {
			t.Fatal(err)
		}
	}
	items := bench.wantListed("Unknown login on server", "Unknown login on server")
	for index, want := range []struct {
		count       int64
		first, last time.Duration
	}{{4, 26 * time.Hour, 5 * time.Hour}, {1, 30 * time.Hour, 30 * time.Hour}} {
		if got := items[index]; got.Count != want.count || !got.FirstAt.Equal(bench.now.Add(-want.first)) || !got.LastAt.Equal(bench.now.Add(-want.last)) {
			t.Errorf("row %d = %+v, want %+v", index, got, want)
		}
	}
}

func TestALoginThroughATunnelIsTold(t *testing.T) {
	t.Parallel()
	bench := newLoginBench(t)
	bench.Places.At[netip.MustParseAddr("127.0.0.1")] = "n2"
	for hour := range 3 {
		if err := bench.report(bench.loginFrom("127.0.0.1", time.Duration(hour)*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	only := bench.wantListed("Login through a tunnel on server")[0]
	if only.Kind != string(core.TunnelLogin) || only.Count != 3 || !strings.HasPrefix(only.Detail, "Over SSH from the computer itself.") {
		t.Errorf("the row = %+v", only)
	}
	bench.wantTold("Login through a tunnel on server")
}

func TestOneReportOfAComputerAtATime(t *testing.T) {
	t.Parallel()
	bench := newLoginBench(t)
	if err := bench.service.changing.Acquire(t.Context(), 1); err != nil {
		t.Fatal(err)
	}
	first := make(chan error, 1)
	go func() { first <- bench.report(bench.loginFrom(strangerAddress, 0)) }()
	for {
		if _, isBusy := bench.service.reporting.Load("n2"); isBusy {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if err := bench.report(bench.loginFrom(strangerAddress, 0)); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
		t.Errorf("the second report got %v", err)
	}
	bench.service.changing.Release(1)
	if err := <-first; err != nil {
		t.Fatal(err)
	}
	bench.wantListed("Unknown login on server")
}

func TestTheOldestLoginsOfAComputerAreForgotten(t *testing.T) {
	t.Parallel()
	bench := newLoginBench(t)
	remembered := func(nodeID string) int {
		var count int
		if err := bench.Dependencies.Database.QueryRow(t.Context(), "SELECT count(*) FROM security_logins WHERE device_id = $1", nodeID).Scan(&count); err != nil {
			t.Fatal(err)
		}
		return count
	}
	for _, nodeID := range []string{"n1", "n2"} {
		for hour := range 5 {
			if err := bench.service.noteLogins(t.Context(), nodeID, []nodelink.Login{bench.loginFrom(laptopAddress, time.Duration(hour)*time.Hour)}); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := bench.service.queries.ForgetLoginsBeyond(t.Context(), store.ForgetLoginsBeyondParams{DeviceID: "n2", Most: 3}); err != nil {
		t.Fatal(err)
	}
	if others, own := remembered("n1"), remembered("n2"); others != 5 || own != 3 {
		t.Errorf("%d and %d logins are remembered, want 5 and 3", others, own)
	}
}

func TestALoginThatIsReportedAgainCountsOnce(t *testing.T) {
	t.Parallel()
	bench := newLoginBench(t)
	first, second := bench.loginFrom(strangerAddress, 2*time.Hour), bench.loginFrom(strangerAddress, time.Hour)
	for _, reported := range [][]nodelink.Login{{first}, {second, first}, {first, second}} {
		if err := bench.report(reported...); err != nil {
			t.Fatal(err)
		}
	}
	items := bench.wantListed("Unknown login on server")
	if joined := items[0]; joined.Count != 2 || !joined.FirstAt.Equal(first.At) || !joined.LastAt.Equal(second.At) {
		t.Errorf("the joined row = %+v", joined)
	}
	bench.wantTold("Unknown login on server")
}

func TestAClockThatIsAheadDoesNotHideLaterLogins(t *testing.T) {
	t.Parallel()
	bench := newLoginBench(t)
	if err := bench.report(bench.loginFrom(strangerAddress, -48*time.Hour)); err != nil {
		t.Fatal(err)
	}
	noted := bench.now
	bench.now = bench.now.Add(time.Hour)
	if err := bench.report(bench.loginFrom(strangerAddress, 0)); err != nil {
		t.Fatal(err)
	}
	if joined := bench.wantListed("Unknown login on server")[0]; joined.Count != 2 || !joined.FirstAt.Equal(noted) {
		t.Errorf("the joined row = %+v", joined)
	}
}

func (b *bench) failedFrom(address string, count int64, ago time.Duration) nodelink.FailedLogins {
	failed := nodelink.FailedLogins{Service: nodelink.LoginSSH, Count: count, FirstAt: b.now.Add(-ago - time.Minute), LastAt: b.now.Add(-ago)}
	if address != "" {
		failed.Address = netip.MustParseAddr(address)
	}
	return failed
}

func TestOnlyFailedLoginsNearbyAreTold(t *testing.T) {
	t.Parallel()
	const neighbourAddress = "192.168.1.9"
	bench := newLoginBench(t)
	first := nodelink.Logins{Failed: []nodelink.FailedLogins{
		bench.failedFrom("", 300, time.Minute), bench.failedFrom(laptopAddress, 5, 2*time.Minute), bench.failedFrom(neighbourAddress, 6, 3*time.Minute),
	}}
	more := nodelink.Logins{Failed: []nodelink.FailedLogins{bench.failedFrom("", 20, 0), bench.failedFrom(laptopAddress, 2, 0)}}
	for _, told := range []nodelink.Logins{first, first, more} {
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
		wanted := want[item.Kind+":"+item.Address]
		if item.Count != wanted.count || item.OtherDeviceID != wanted.source || !strings.HasPrefix(item.Detail, wanted.detail) || !item.FirstAt.Before(item.LastAt) {
			t.Errorf("listed %+v, want %+v", item, wanted)
		}
	}
	if len(items) != len(want) {
		t.Errorf("listed %d rows", len(items))
	}
	bench.wantTold("2 security events")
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
			slow := bench.failedFrom("", everyHour, 0)
			slow.Nearby = true
			if err := bench.reportAll(nodelink.Logins{Failed: []nodelink.FailedLogins{slow}}); err != nil {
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
		few := bench.failedFrom("", count, 0)
		few.Nearby = true
		if err := bench.reportAll(nodelink.Logins{Failed: []nodelink.FailedLogins{few}}); err != nil {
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

func TestTheHubSaysWhatEachComputerCanSee(t *testing.T) {
	t.Parallel()
	bench := newLoginBench(t)
	for _, sees := range []nodelink.LoginSight{{Logins: true, FailedLogins: true}, {Logins: true}, {Logins: true}} {
		if err := bench.reportAll(nodelink.Logins{Sees: sees}); err != nil {
			t.Fatal(err)
		}
	}
	response := bench.api.Get("/security-watchers")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if got := coretest.Decode[SecurityWatcherList](t, response.Body.Bytes()).Items; !slices.Equal(got, []SecurityWatcher{{DeviceID: "n2", Logins: true}}) {
		t.Errorf("watchers = %+v", got)
	}
	if published := bench.Events.Published(); len(published) != 2 {
		t.Errorf("the app is told %d times", len(published))
	}
	bench.wantListed()
}

func TestTooManyLoginsAtOnceAreRefused(t *testing.T) {
	t.Parallel()
	bench := newLoginBench(t)
	if err := bench.report(make([]nodelink.Login, nodelink.MostLogins+1)...); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Fatalf("the answer is %v", err)
	}
	if err := bench.reportAll(nodelink.Logins{Failed: make([]nodelink.FailedLogins, nodelink.MostLogins+1)}); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Fatalf("the answer is %v", err)
	}
	bench.wantListed()
}
