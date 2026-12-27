package logins

import (
	"errors"
	"net/netip"
	"sync"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"

	"github.com/xicko/tsynapse/server/internal/node/bustest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

const leader = 113

var patience = until.Patience()

type fakeSession struct {
	remote  bool
	host    string
	service string
	began   time.Time
}

type fakeLogind struct {
	*bustest.Bus
	mutex    sync.Mutex
	sessions map[dbus.ObjectPath]fakeSession
	followed chan struct{}
}

func newFakeLogind(t *testing.T, sessions map[dbus.ObjectPath]fakeSession) *fakeLogind {
	t.Helper()
	fake := &fakeLogind{sessions: sessions, followed: make(chan struct{}, 10)}
	fake.Bus = bustest.New(t, fake.answer)
	return fake
}

func (f *fakeLogind) answer(question bustest.Question) (body []any, problem string) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	switch question.Member {
	case "ListSessions":
		listed := []listedSession{}
		for open := range f.sessions {
			listed = append(listed, listedSession{ID: "1", User: 1000, Name: "somebody", Path: open})
		}
		f.followed <- struct{}{}
		return []any{listed}, ""
	case "GetAll":
		session, isOpen := f.sessions[question.Path]
		if !isOpen {
			return nil, "org.freedesktop.DBus.Error.UnknownObject"
		}
		return []any{map[string]dbus.Variant{
			"Remote":     dbus.MakeVariant(session.remote),
			"RemoteHost": dbus.MakeVariant(session.host),
			"Service":    dbus.MakeVariant(session.service),
			"Timestamp":  dbus.MakeVariant(uint64(session.began.UnixMicro())),
			"Name":       dbus.MakeVariant("somebody"),
			"Leader":     dbus.MakeVariant(uint32(leader)),
		}}, ""
	}
	return nil, ""
}

func (f *fakeLogind) begin(t *testing.T, path dbus.ObjectPath, session fakeSession) {
	t.Helper()
	f.mutex.Lock()
	f.sessions[path] = session
	f.mutex.Unlock()
	f.announce(t, path)
}

func (f *fakeLogind) announce(t *testing.T, path dbus.ObjectPath) {
	t.Helper()
	if err := f.Signal(loginPath, managerName, sessionBegan, "7", path); err != nil {
		t.Fatal(err)
	}
}

func within[T any](t *testing.T, what string, arrived <-chan T) T {
	t.Helper()
	select {
	case value := <-arrived:
		return value
	case <-time.After(patience):
		t.Fatalf("waited in vain for %s", what)
		panic("unreachable")
	}
}

func TestLoginsFromOtherComputersAreSeen(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 5, 4, 12, 0, 0, 123000, time.UTC)
	fake := newFakeLogind(t, map[dbus.ObjectPath]fakeSession{
		"/session/desk":  {service: "gdm-password", began: at},
		"/session/early": {remote: true, host: "100.64.0.1", service: "sshd", began: at},
	})
	watched := &logind{dial: fake.Dial}
	told := make(chan session, 10)
	ended := make(chan error, 1)
	watch := func() { ended <- watched.watch(t.Context(), func() {}, func(seen session) { told <- seen }) }
	go watch()
	want := func(service nodelink.LoginService, address string, began time.Time) {
		t.Helper()
		login := nodelink.Login{Service: service, At: began}
		if address != "" {
			login.Address = netip.MustParseAddr(address)
		}
		if got := within(t, "a login", told); got != (session{login: login, process: leader}) {
			t.Fatalf("saw %+v, want %+v", got, login)
		}
	}
	within(t, "the list", fake.followed)
	want(nodelink.LoginSSH, "100.64.0.1", at)

	fake.begin(t, "/session/local", fakeSession{service: "login", began: at.Add(time.Minute)})
	fake.announce(t, "/session/ended")
	fake.begin(t, "/session/mapped", fakeSession{remote: true, host: "::ffff:203.0.113.9", service: "sshd", began: at.Add(time.Minute)})
	want(nodelink.LoginSSH, "203.0.113.9", at.Add(time.Minute))
	fake.begin(t, "/session/zone", fakeSession{remote: true, host: "fe80::1%eth0", service: "login", began: at.Add(2 * time.Minute)})
	want(nodelink.LoginRemote, "fe80::1", at.Add(2*time.Minute))
	fake.begin(t, "/session/name", fakeSession{remote: true, host: "a-name", service: "sshd", began: at.Add(3 * time.Minute)})
	want(nodelink.LoginSSH, "", at.Add(3*time.Minute))

	if err := fake.HangUp(); err != nil {
		t.Fatal(err)
	}
	if err := within(t, "the end", ended); !errors.Is(err, errBusClosed) {
		t.Fatalf("the watch ended with %v", err)
	}
	fake.mutex.Lock()
	fake.sessions = map[dbus.ObjectPath]fakeSession{"/session/meanwhile": {remote: true, host: "100.64.0.2", service: "sshd", began: at.Add(-time.Hour)}}
	fake.mutex.Unlock()
	go watch()
	want(nodelink.LoginSSH, "100.64.0.2", at.Add(-time.Hour))
}
