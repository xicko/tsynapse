package logins

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"net"
	"net/netip"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	serialAt = 8
	patience = 10 * time.Second
)

type fakeSession struct {
	remote  bool
	host    string
	service string
	began   time.Time
}

type fakeLogind struct {
	mutex    sync.Mutex
	socket   net.Conn
	sessions map[dbus.ObjectPath]fakeSession
	followed chan struct{}
}

func newFakeLogind(sessions map[dbus.ObjectPath]fakeSession) *fakeLogind {
	return &fakeLogind{sessions: sessions, followed: make(chan struct{}, 10)}
}

func (f *fakeLogind) dial(ctx context.Context) (*dbus.Conn, error) {
	client, server := net.Pipe()
	f.mutex.Lock()
	f.socket = server
	f.mutex.Unlock()
	go f.serve(server)
	connection, err := dbus.NewConn(client, dbus.WithContext(ctx))
	if err != nil {
		return nil, err
	}
	return connection, connection.Auth([]dbus.Auth{dbus.AuthAnonymous()})
}

func (f *fakeLogind) serve(socket net.Conn) {
	defer func() { _ = socket.Close() }()
	input := bufio.NewReader(socket)
	for {
		line, err := input.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.Trim(line, "\x00\r\n")
		if line == "BEGIN" {
			break
		}
		answer := "OK 0123456789abcdef0123456789abcdef\r\n"
		if line == "AUTH" {
			answer = "REJECTED ANONYMOUS\r\n"
		}
		if _, err := socket.Write([]byte(answer)); err != nil {
			return
		}
	}
	for {
		question, err := dbus.DecodeMessage(input)
		if err != nil {
			return
		}
		if err := f.write(socket, f.answer(question)); err != nil {
			return
		}
		if question.Headers[dbus.FieldMember].Value() == "ListSessions" {
			f.followed <- struct{}{}
		}
	}
}

func (f *fakeLogind) write(socket net.Conn, message *dbus.Message) error {
	if len(message.Body) > 0 {
		message.Headers[dbus.FieldSignature] = dbus.MakeVariant(dbus.SignatureOf(message.Body...))
	}
	var encoded bytes.Buffer
	if err := message.EncodeTo(&encoded, binary.LittleEndian); err != nil {
		return err
	}
	binary.LittleEndian.PutUint32(encoded.Bytes()[serialAt:], 1)
	f.mutex.Lock()
	defer f.mutex.Unlock()
	_, err := socket.Write(encoded.Bytes())
	return err
}

func (f *fakeLogind) answer(question *dbus.Message) *dbus.Message {
	path, _ := question.Headers[dbus.FieldPath].Value().(dbus.ObjectPath)
	reply := &dbus.Message{Type: dbus.TypeMethodReply, Headers: map[dbus.HeaderField]dbus.Variant{
		dbus.FieldReplySerial: dbus.MakeVariant(question.Serial()),
	}}
	f.mutex.Lock()
	defer f.mutex.Unlock()
	switch question.Headers[dbus.FieldMember].Value() {
	case "ListSessions":
		listed := []listedSession{}
		for open := range f.sessions {
			listed = append(listed, listedSession{ID: "1", User: 1000, Name: "somebody", Path: open})
		}
		reply.Body = []any{listed}
	case "GetAll":
		session, isOpen := f.sessions[path]
		if !isOpen {
			reply.Type = dbus.TypeError
			reply.Headers[dbus.FieldErrorName] = dbus.MakeVariant("org.freedesktop.DBus.Error.UnknownObject")
			break
		}
		reply.Body = []any{map[string]dbus.Variant{
			"Remote":     dbus.MakeVariant(session.remote),
			"RemoteHost": dbus.MakeVariant(session.host),
			"Service":    dbus.MakeVariant(session.service),
			"Timestamp":  dbus.MakeVariant(uint64(session.began.UnixMicro())),
			"Name":       dbus.MakeVariant("somebody"),
		}}
	}
	return reply
}

func (f *fakeLogind) begin(t *testing.T, path dbus.ObjectPath, session fakeSession) {
	t.Helper()
	f.mutex.Lock()
	f.sessions[path] = session
	socket := f.socket
	f.mutex.Unlock()
	f.announce(t, socket, path)
}

func (f *fakeLogind) announce(t *testing.T, socket net.Conn, path dbus.ObjectPath) {
	t.Helper()
	if err := f.write(socket, &dbus.Message{Type: dbus.TypeSignal, Headers: map[dbus.HeaderField]dbus.Variant{
		dbus.FieldPath:      dbus.MakeVariant(loginPath),
		dbus.FieldInterface: dbus.MakeVariant(managerName),
		dbus.FieldMember:    dbus.MakeVariant(sessionBegan),
	}, Body: []any{"7", path}}); err != nil {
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
	fake := newFakeLogind(map[dbus.ObjectPath]fakeSession{
		"/session/desk":  {service: "gdm-password", began: at},
		"/session/early": {remote: true, host: "100.64.0.1", service: "sshd", began: at},
	})
	watched := &logind{dial: fake.dial}
	told := make(chan nodelink.Login, 10)
	ended := make(chan error, 1)
	watch := func() { ended <- watched.watch(t.Context(), func(login nodelink.Login) { told <- login }) }
	go watch()
	want := func(service nodelink.LoginService, address string, began time.Time) {
		t.Helper()
		login := nodelink.Login{Service: service, At: began}
		if address != "" {
			login.Address = netip.MustParseAddr(address)
		}
		if got := within(t, "a login", told); got != login {
			t.Fatalf("saw %+v, want %+v", got, login)
		}
	}
	within(t, "the list", fake.followed)
	want(nodelink.LoginSSH, "100.64.0.1", at)

	fake.begin(t, "/session/local", fakeSession{service: "login", began: at.Add(time.Minute)})
	fake.announce(t, fake.socket, "/session/ended")
	fake.begin(t, "/session/mapped", fakeSession{remote: true, host: "::ffff:203.0.113.9", service: "sshd", began: at.Add(time.Minute)})
	want(nodelink.LoginSSH, "203.0.113.9", at.Add(time.Minute))
	fake.begin(t, "/session/zone", fakeSession{remote: true, host: "fe80::1%eth0", service: "login", began: at.Add(2 * time.Minute)})
	want(nodelink.LoginRemote, "fe80::1", at.Add(2*time.Minute))
	fake.begin(t, "/session/name", fakeSession{remote: true, host: "a-name", service: "sshd", began: at.Add(3 * time.Minute)})
	want(nodelink.LoginSSH, "", at.Add(3*time.Minute))

	if err := fake.socket.Close(); err != nil {
		t.Fatal(err)
	}
	if err := within(t, "the end", ended); !errors.Is(err, errBusClosed) {
		t.Fatalf("the watch ended with %v", err)
	}
	fake.mutex.Lock()
	fake.sessions["/session/meanwhile"] = fakeSession{remote: true, host: "100.64.0.2", service: "sshd", began: at.Add(4 * time.Minute)}
	fake.mutex.Unlock()
	go watch()
	want(nodelink.LoginSSH, "100.64.0.2", at.Add(4*time.Minute))
	within(t, "the list", fake.followed)
	if len(told) > 0 {
		t.Fatalf("saw %+v again", <-told)
	}
}
