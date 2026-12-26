package security

import (
	"encoding/json"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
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
	body, err := json.Marshal(nodelink.Logins{Logins: logins})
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
	bench.wantTold("2 security events")

	bench.now = bench.now.Add(joinedWithin)
	if err := bench.report(bench.loginFrom(strangerAddress, 0)); err != nil {
		t.Fatal(err)
	}
	if sent := bench.Push.Sent()[1]; sent.Title != "Unknown login on server" || sent.Key != "security:unknown-login:n2:"+strangerAddress || sent.ExcludeDeviceID != "" {
		t.Errorf("message = %+v", sent)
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

func TestTooManyLoginsAtOnceAreRefused(t *testing.T) {
	t.Parallel()
	bench := newLoginBench(t)
	if err := bench.report(make([]nodelink.Login, nodelink.MostLogins+1)...); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Fatalf("the answer is %v", err)
	}
	bench.wantListed()
}
