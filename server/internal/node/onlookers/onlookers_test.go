package onlookers

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/adb/ownserver"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

var (
	laptop = netip.MustParseAddr("100.64.0.9")
	attic  = netip.MustParseAddr("100.64.0.8")
	phone  = netip.MustParseAddr("100.64.0.7")
)

type madeUpSource struct {
	mutex   sync.Mutex
	views   []nodelink.ScreenView
	failure error
}

func (m *madeUpSource) shows(failure error, views ...nodelink.ScreenView) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.views, m.failure = views, failure
}

func (m *madeUpSource) look(context.Context, programs) ([]nodelink.ScreenView, error) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	return slices.Clone(m.views), m.failure
}

func viewersOf(views []nodelink.ScreenView) []netip.Addr {
	var from []netip.Addr
	for _, view := range views {
		from = append(from, view.From)
	}
	return from
}

func TestAViewIsToldOnceWithTheTimeWhenItBegan(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		start := time.Now().UTC()
		var screen, phones madeUpSource
		var failure error
		keeper := keeping(func(context.Context) ([]program, error) { return nil, nil }, &screen, &phones, slog.New(slog.DiscardHandler))
		screen.shows(nil, nodelink.ScreenView{Way: nodelink.WayVNC, From: laptop})
		ctx, end := context.WithCancel(t.Context())
		defer end()
		go keeper.Run(ctx)
		hears := func(want ...nodelink.ScreenView) {
			t.Helper()
			synctest.Wait()
			select {
			case <-keeper.News():
			default:
				t.Fatal("it told no news")
			}
			if now := keeper.Now(); !now.Equal(nodelink.ScreenViews{Views: want, Sees: failure == nil}) {
				t.Fatalf("it sees %+v, want %+v", now, want)
			}
		}
		before := nodelink.ScreenView{Way: nodelink.WayVNC, From: laptop, Since: start, BeganBefore: true}
		hears(before)

		until.StillAfter(3 * lookEvery)
		synctest.Wait()
		if len(keeper.News()) > 0 {
			t.Fatal("it told the same again")
		}

		screen.shows(nil, nodelink.ScreenView{Way: nodelink.WayVNC, From: laptop}, nodelink.ScreenView{Way: nodelink.WayVNC, From: attic, Since: start.Add(-time.Hour)})
		phones.shows(nil, nodelink.ScreenView{Way: nodelink.WayScrcpy, Phone: []netip.Addr{phone}, Since: start.Add(3*lookEvery + 4*time.Second)})
		until.StillAfter(lookEvery)
		began := start.Add(4 * lookEvery)
		shown := nodelink.ScreenView{Way: nodelink.WayScrcpy, Phone: []netip.Addr{phone}, Since: start.Add(3*lookEvery + 4*time.Second)}
		second := nodelink.ScreenView{Way: nodelink.WayVNC, From: attic, Since: began}
		hears(shown, second, before)

		failure = errors.New("nothing to read")
		screen.shows(failure)
		until.StillAfter(lookEvery)
		hears(shown)
	})
}

func TestALookThatFailedOnceMakesNoNewView(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		start := time.Now().UTC()
		var screen, phones madeUpSource
		keeper := keeping(func(context.Context) ([]program, error) { return nil, nil }, &screen, &phones, slog.New(slog.DiscardHandler))
		view := nodelink.ScreenView{Way: nodelink.WayScreenSharing, From: laptop, Since: start.Add(-time.Hour)}
		sinceOf := func() time.Time {
			t.Helper()
			until.StillAfter(lookEvery)
			synctest.Wait()
			now := keeper.Now()
			if len(now.Views) != 1 {
				t.Fatalf("it sees %+v", now)
			}
			return now.Views[0].Since
		}
		misses := func(looks int) {
			screen.shows(errors.New("the list took too long"))
			until.StillAfter(time.Duration(looks) * lookEvery)
			screen.shows(nil, view)
		}
		ctx, end := context.WithCancel(t.Context())
		defer end()
		go keeper.Run(ctx)
		until.StillAfter(time.Second)
		screen.shows(nil, view)
		began := sinceOf()
		misses(2)
		if again := sinceOf(); !again.Equal(began) {
			t.Fatalf("after a look that failed the view began at %s, before at %s", again, began)
		}
		misses(int(rememberedFor/lookEvery) + 2)
		if again := sinceOf(); again.Equal(began) {
			t.Fatal("a view after a long time without a look still counts as the old one")
		}
		screen.shows(nil)
		until.StillAfter(lookEvery)
		screen.shows(nil, view)
		if again := sinceOf(); again.Equal(began) {
			t.Fatal("a view that ended and came again counts as the old one")
		}
	})
}

func TestAMacNamesWhoeverSeesItsScreen(t *testing.T) {
	t.Parallel()
	began := time.Date(2026, 5, 4, 12, 0, 0, 0, time.UTC)
	isSharing := false
	open := []connection{{port: portOfVNC, from: laptop, sent: 900}, {port: portOfVNC, from: attic, sent: enoughForAPicture}, {port: 22, from: phone, sent: enoughForAPicture}}
	asked := 0
	screen := newMac(
		func(context.Context, int32) (time.Time, error) { return began, nil },
		func(context.Context) ([]connection, error) { asked++; return open, nil },
		func(_ context.Context, each func(line []byte)) error {
			each(logLine(t, "Authentication: SUCCEEDED :: User Name: a :: Viewer Address: 100.64.0.9 :: Type: DH"))
			return errors.New("ended")
		},
		slog.New(slog.DiscardHandler),
	)
	sees := func(want ...netip.Addr) {
		t.Helper()
		views, err := screen.look(t.Context(), func() ([]program, error) {
			if isSharing {
				return []program{{1, "launchd"}, {2, sharingProgram}}, nil
			}
			return []program{{1, "launchd"}}, nil
		})
		if got := viewersOf(views); err != nil || !slices.Equal(got, want) {
			t.Fatalf("it sees %v, %v, want %v", got, err, want)
		}
	}
	sees()
	if asked != 0 {
		t.Fatal("it listed the connections although nobody shares the screen")
	}
	isSharing = true
	sees(attic)

	ctx, end := context.WithCancel(t.Context())
	screen.follow(ctx, end)
	sees(laptop, attic)
	sees(laptop, attic)
	open = open[1:]
	sees(attic)
	open = append(open, connection{port: portOfVNC, from: laptop, sent: 900})
	sees(attic)
}

func TestLinuxNamesWhoeverSeesItsScreen(t *testing.T) {
	t.Parallel()
	views, err := linux{list: func(context.Context) ([]connection, error) { return connectionsOfLinux(printedOnLinux), nil }}.look(t.Context(), nil)
	want := []nodelink.ScreenView{{Way: nodelink.WayRemoteDesktop, From: laptop}, {Way: nodelink.WayVNC, From: netip.MustParseAddr("fe80::9")}}
	if err != nil || !slices.EqualFunc(views, want, nodelink.ScreenView.IsSameAs) {
		t.Fatalf("it sees %+v, %v, want %+v", views, err, want)
	}
}

func TestTheAdbOfScrcpyNamesItsPhone(t *testing.T) {
	t.Parallel()
	const server = "CLASSPATH=/data/local/tmp/scrcpy-server.jar app_process / com.genymobile.scrcpy.Server 5.0.1 scid=1c86c2b2 log_level=info"
	for name, test := range map[string]struct {
		arguments string
		want      shownPhone
		isShown   bool
	}{
		"control":     {"adb -s 100.64.0.7:5555 shell " + server, shownPhone{serial: "100.64.0.7:5555"}, true},
		"only a look": {"adb -s SAMPLE shell " + server + " audio=false control=false", shownPhone{serial: "SAMPLE", onlyWatches: true}, true},
		"a shell":     {"adb -s SAMPLE shell", shownPhone{}, false},
		"no phone":    {"adb shell " + server, shownPhone{}, false},
		"by the app":  {"adb -s SAMPLE shell CLASSPATH=/data/local/tmp/tsynapse-screen-1.jar app_process / com.genymobile.scrcpy.Server 5.2", shownPhone{}, false},
	} {
		if got, isShown := shownBy(strings.Fields(test.arguments)); got != test.want || isShown != test.isShown {
			t.Errorf("%s: read %+v, %v", name, got, isShown)
		}
	}
}

func TestAPhoneOnACableIsAskedOnceForItsAddresses(t *testing.T) {
	t.Parallel()
	const answer = "1: lo    inet 127.0.0.1/8 scope host lo\n30: wlan0    inet 192.168.1.7/24 brd 192.168.1.255 scope global wlan0\n" +
		"41: tun0    inet 100.64.0.7/32 scope global tun0\n41: tun0    inet6 fe80::7/64 scope link\n"
	asked := 0
	serials := map[int32]string{7: "SAMPLE", 8: "100.64.0.8:5555", 9: "BROKEN"}
	running := []program{{1, "init"}, {7, "adb"}, {8, "adb.exe"}, {9, "ADB.EXE"}, {10, "adbd"}}
	source := &phones{
		arguments: func(_ context.Context, id int32) ([]string, error) {
			serial, isADB := serials[id]
			if !isADB {
				t.Errorf("the arguments of %d were read, which is no adb", id)
			}
			return []string{"adb", "-s", serial, "shell", serverOfScrcpy}, nil
		},
		began: func(context.Context, int32) (time.Time, error) { return time.Time{}, nil },
		ask: func(_ context.Context, serial string) ([]netip.Addr, error) {
			asked++
			if serial == "BROKEN" {
				return nil, errNoAddress
			}
			here, there := net.Pipe()
			go func() {
				defer func() { _ = there.Close() }()
				if service, _ := ownserver.ReadAnswer(there); service == askAddresses {
					_, _ = there.Write([]byte("OKAY" + answer))
				}
			}()
			return addressesFrom(here)
		},
	}
	for range 2 {
		views, err := source.look(t.Context(), func() ([]program, error) { return running, nil })
		if !errors.Is(err, errNoAddress) || len(views) != 2 {
			t.Fatalf("saw %+v, %v", views, err)
		}
		if want := []netip.Addr{netip.MustParseAddr("192.168.1.7"), phone}; !slices.Equal(views[0].Phone, want) || !slices.Equal(views[1].Phone, []netip.Addr{attic}) {
			t.Fatalf("the phones are at %v and %v", views[0].Phone, views[1].Phone)
		}
	}
	if asked != 3 {
		t.Errorf("the phones were asked %d times, want once for the one that answered and twice for the other", asked)
	}
}
