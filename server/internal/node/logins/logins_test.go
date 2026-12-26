package logins

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type tries struct {
	made  int
	login nodelink.Login
}

func (t *tries) watch(_ context.Context, tell func(nodelink.Login)) error {
	t.made++
	if t.made == 3 {
		tell(t.login)
	}
	return errors.New("no bus")
}

func loginAt(second int, address string) nodelink.Login {
	return nodelink.Login{Service: nodelink.LoginSSH, Address: netip.MustParseAddr(address), At: time.Unix(int64(second), 0).UTC()}
}

func TestAComputerWithoutABusIsTriedAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := &tries{login: loginAt(1, "100.64.0.1")}
		keeper := keeping(source, slog.New(slog.DiscardHandler))
		ctx, end := context.WithCancel(t.Context())
		defer end()
		go keeper.Run(ctx)
		<-keeper.News()
		if got := keeper.Waiting(); !slices.Equal(got, []nodelink.Login{source.login}) {
			t.Errorf("waiting = %+v", got)
		}
		keeper.Told([]nodelink.Login{source.login})
		if got := keeper.Waiting(); len(got) != 0 {
			t.Errorf("after it was told, %+v waits", got)
		}
	})
}

func TestAFloodDoesNotPushOutARareLogin(t *testing.T) {
	t.Parallel()
	keeper := keeping(nil, slog.New(slog.DiscardHandler))
	rare := loginAt(0, "203.0.113.9")
	keeper.add(rare)
	for second := range mostWaiting + 50 {
		keeper.add(loginAt(second+1, "100.64.0.1"))
	}
	waiting := keeper.Waiting()
	if len(keeper.waiting) != mostWaiting || waiting[0] != rare || len(waiting) != nodelink.MostLogins {
		t.Fatalf("%d logins wait, the first is %+v", len(keeper.waiting), waiting[0])
	}
	for number := range mostWaiting {
		keeper.add(loginAt(number+1000, fmt.Sprintf("10.%d.%d.1", number/250, number%250)))
	}
	if len(keeper.waiting) != mostWaiting {
		t.Fatalf("%d logins wait", len(keeper.waiting))
	}
}
