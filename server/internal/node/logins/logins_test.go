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
	"github.com/xicko/tsynapse/server/internal/until"
)

type tries struct {
	at     []time.Time
	begins int
	login  nodelink.Login
}

func (t *tries) watch(_ context.Context, began func(), tell func(session)) error {
	t.at = append(t.at, time.Now())
	if len(t.at) == t.begins {
		began()
		tell(session{login: t.login})
	}
	return errors.New("no bus")
}

func loginAt(second int, address string) nodelink.Login {
	return nodelink.Login{Service: nodelink.LoginSSH, Address: netip.MustParseAddr(address), At: time.Unix(int64(second), 0).UTC()}
}

func TestAComputerWithoutABusIsTriedEverMoreRarely(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := &tries{login: loginAt(1, "100.64.0.1"), begins: 12}
		keeper := keeping([]sessions{source}, nil, slog.New(slog.DiscardHandler))
		ctx, end := context.WithCancel(t.Context())
		defer end()
		go keeper.Run(ctx)
		<-keeper.News()
		if got := keeper.Waiting().Logins; !slices.Equal(got, []nodelink.Login{source.login}) {
			t.Errorf("waiting = %+v", got)
		}
		keeper.Told(nodelink.Logins{Logins: []nodelink.Login{source.login}})
		if got := keeper.Waiting().Logins; len(got) != 0 {
			t.Errorf("after it was told, %+v waits", got)
		}
		until.StillAfter(time.Minute)
		var pauses []time.Duration
		for index := range source.at[1:] {
			pauses = append(pauses, source.at[index+1].Sub(source.at[index])/time.Second)
		}
		if want := []time.Duration{10, 20, 40, 80, 160, 320, 640, 1280, 2560, 3600, 3600, 10, 20}; !slices.Equal(pauses, want) {
			t.Errorf("the pauses are %d s, want %d", pauses, want)
		}
	})
}

type steady struct {
	mayEnd chan struct{}
}

func (s *steady) watch(_ context.Context, began func(), _ func(session)) error {
	began()
	<-s.mayEnd
	return errors.New("ended")
}

func TestAComputerSeesLoginsAsLongAsOneSourceIsOpen(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		one, other := &steady{mayEnd: make(chan struct{})}, &steady{mayEnd: make(chan struct{})}
		keeper := keeping([]sessions{&tries{}, one, other}, nil, slog.New(slog.DiscardHandler))
		ctx, end := context.WithCancel(t.Context())
		go keeper.Run(ctx)
		want := func(sees bool) {
			t.Helper()
			synctest.Wait()
			if got := keeper.Waiting().Sees.Logins; got != sees {
				t.Errorf("it sees logins: %v, want %v", got, sees)
			}
		}
		want(true)
		one.mayEnd <- struct{}{}
		want(true)
		other.mayEnd <- struct{}{}
		want(false)
		until.StillAfter(firstPause)
		want(true)
		end()
		close(one.mayEnd)
		close(other.mayEnd)
	})
}

func TestALoginWaitsOnce(t *testing.T) {
	t.Parallel()
	keeper := keeping(nil, nil, slog.New(slog.DiscardHandler))
	for range 2 {
		keeper.add(loginAt(1, "100.64.0.1"))
		keeper.add(loginAt(2, "100.64.0.1"))
	}
	if waiting := keeper.Waiting().Logins; len(waiting) != 2 {
		t.Errorf("waiting = %+v", waiting)
	}
}

func TestAFloodDoesNotPushOutARareLogin(t *testing.T) {
	t.Parallel()
	keeper := keeping(nil, nil, slog.New(slog.DiscardHandler))
	rare := loginAt(0, "203.0.113.9")
	keeper.add(rare)
	for second := range mostWaiting + 50 {
		keeper.add(loginAt(second+1, "100.64.0.1"))
	}
	waiting := keeper.Waiting().Logins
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
