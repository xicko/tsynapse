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
	homeAddress = "198.51.100.7"
	laptopKey   = "SHA256:ZkAslGjFiUHdGf/WUL8rQvkib4PTvQatUV0OUQSncCA"
	strangeKey  = "SHA256:47DEQpj8HBSa+/TImW+5JCeuQeRkm5NMpJWZG3hSuFU"
)

func newKeyBench(t *testing.T) *bench {
	t.Helper()
	made := newLoginBench(t)
	made.Devices.Items = append(made.Devices.Items, core.Device{ID: "n3", Name: "desk.example.ts.net"})
	made.Places.Out = map[netip.Addr][]string{netip.MustParseAddr(homeAddress): {"n1", "n3"}}
	return made
}

func (b *bench) hearKeys(nodeID string, keys []string) {
	b.t.Helper()
	body, err := json.Marshal(nodelink.Logins{Keys: keys})
	if err != nil {
		b.t.Fatal(err)
	}
	if _, err := b.service.LinkHandlers(nodeID)[nodelink.MethodLogins](b.t.Context(), body, nil); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) loginWith(key, address string) {
	b.t.Helper()
	b.now = b.now.Add(time.Minute)
	login := b.loginFrom(address, 0)
	login.Key = key
	if err := b.report(login); err != nil {
		b.t.Fatal(err)
	}
}

func TestAComputerIsKnownByItsKeyWhereItIs(t *testing.T) {
	t.Parallel()
	bench := newKeyBench(t)
	bench.hearKeys("n1", []string{laptopKey, "not a key"})

	bench.loginWith(laptopKey, homeAddress)
	first := bench.wantListed("Login with a new key on server")[0]
	if first.OtherDeviceID != "n1" || first.Address != "" || !strings.HasPrefix(first.Detail, "Over SSH from laptop, first time with this key. If that was not you,") {
		t.Errorf("the first login = %+v", first)
	}
	bench.wantTold("Login with a new key on server")

	bench.loginWith(laptopKey, homeAddress)
	bench.loginWith(laptopKey, homeAddress)
	known := bench.wantListed("Login on server", "Login with a new key on server")[0]
	if known.Detail != "Over SSH from laptop." || known.Count != 2 || known.Address != "" {
		t.Errorf("the known login = %+v", known)
	}
	bench.wantTold()
}

func TestAKeyAndAPlaceAreOnlyGoodTogether(t *testing.T) {
	t.Parallel()
	bench := newKeyBench(t)
	bench.hearKeys("n1", []string{laptopKey})
	bench.loginWith(laptopKey, homeAddress)
	bench.wantTold("Login with a new key on server")

	bench.loginWith(laptopKey, strangerAddress)
	bench.wantTold("Unknown login on server")
	bench.loginWith(strangeKey, homeAddress)
	bench.wantTold("Unknown login on server")
	bench.now = bench.now.Add(joinedWithin)
	bench.loginWith("", homeAddress)
	bench.wantTold("Unknown login on server")
}

func TestAKeyThatComesLaterIsSeenOnceMore(t *testing.T) {
	t.Parallel()
	bench := newKeyBench(t)
	bench.hearKeys("n1", []string{laptopKey})
	bench.loginWith(laptopKey, homeAddress)
	bench.wantTold("Login with a new key on server")

	bench.hearKeys("n3", []string{laptopKey, strangeKey})
	bench.hearKeys("n1", nil)
	bench.loginWith(laptopKey, homeAddress)
	bench.wantTold()
	if known := bench.page("").Items[0]; known.OtherDeviceID != "n1" {
		t.Errorf("whoever names the key later gets the login: %+v", known)
	}
	bench.loginWith(strangeKey, homeAddress)
	bench.wantTold("Login with a new key on server")

	bench.now = bench.now.Add(joinedWithin)
	bench.hearKeys("n1", []string{})
	bench.hearKeys("n3", []string{})
	bench.loginWith(laptopKey, homeAddress)
	bench.wantTold("Unknown login on server")
	bench.hearKeys("n1", []string{laptopKey})
	bench.loginWith(laptopKey, homeAddress)
	bench.wantTold("Login with a new key on server")
}

func TestKeysOfAComputerThatIsGoneAreForgotten(t *testing.T) {
	t.Parallel()
	bench := newKeyBench(t)
	bench.hearKeys("n1", []string{laptopKey})
	for range 3 {
		bench.now = bench.now.Add(retention / 2)
		bench.hearKeys("n1", []string{laptopKey})
	}
	count := func() (rows int) {
		if err := bench.Dependencies.Database.QueryRow(t.Context(), "SELECT count(*) FROM security_login_keys").Scan(&rows); err != nil {
			t.Fatal(err)
		}
		return rows
	}
	if err := bench.service.expire(t.Context()); err != nil || count() != 1 {
		t.Fatalf("a computer that is still here has %d keys, %v", count(), err)
	}
	bench.now = bench.now.Add(retention + time.Minute)
	if err := bench.service.expire(t.Context()); err != nil || count() != 0 {
		t.Fatalf("a computer that is gone has %d keys, %v", count(), err)
	}
}
