package notifications

import (
	"bufio"
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

const ownConnection = ":1.99"

type fakeBus struct {
	login   string
	owners  map[string]string
	refuses string
	early   map[string][]*dbus.Message
	play    func(send func(*dbus.Message) error)

	mutex  sync.Mutex
	logins []string
	asked  []string
}

func (f *fakeBus) start(t *testing.T) bus {
	t.Helper()
	folder, err := os.MkdirTemp("", "bus")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(folder) })
	socket := filepath.Join(folder, "bus")
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	var serving sync.WaitGroup
	serving.Go(func() {
		for {
			client, err := listener.Accept()
			if err != nil {
				return
			}
			serving.Go(func() {
				defer func() { _ = client.Close() }()
				f.serve(client)
			})
		}
	})
	t.Cleanup(func() { _ = listener.Close(); serving.Wait() })
	return bus{
		dial:     func(ctx context.Context) (net.Conn, error) { return dialBus(ctx, "unix:path="+socket+",guid=0123") },
		now:      wallClock,
		patience: busTimeout,
	}
}

func (f *fakeBus) serve(client net.Conn) {
	connection := &busConnection{socket: client, input: bufio.NewReader(client)}
	for {
		line, err := connection.input.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimSpace(line)
		f.mutex.Lock()
		f.logins = append(f.logins, line)
		f.mutex.Unlock()
		if line == "BEGIN" {
			break
		}
		if f.login != "" {
			if _, err := client.Write([]byte(f.login)); err != nil {
				return
			}
		}
	}
	for {
		question, err := connection.receive()
		if err != nil {
			return
		}
		if err := f.answer(client, question); err != nil {
			return
		}
		if header(question, dbus.FieldMember) == "BecomeMonitor" && f.play != nil {
			f.play(func(message *dbus.Message) error { return writeMessage(client, message, 1) })
			return
		}
	}
}

func (f *fakeBus) answer(client net.Conn, question *dbus.Message) error {
	member := header(question, dbus.FieldMember)
	f.mutex.Lock()
	f.asked = append(f.asked, member)
	f.mutex.Unlock()
	reply := &dbus.Message{Type: dbus.TypeMethodReply, Headers: map[dbus.HeaderField]dbus.Variant{
		dbus.FieldSender:      hint(busName),
		dbus.FieldReplySerial: hint(question.Serial()),
	}}
	fail := func(name string) {
		reply.Type = dbus.TypeError
		reply.Headers[dbus.FieldErrorName] = hint(name)
	}
	switch member {
	case "Hello":
		reply.Body = []any{ownConnection}
	case "GetNameOwner":
		service, _ := question.Body[0].(string)
		for _, message := range f.early[service] {
			if err := writeMessage(client, message, 1); err != nil {
				return err
			}
		}
		if owner := f.owners[service]; owner != "" {
			reply.Body = []any{owner}
		} else {
			fail("org.freedesktop.DBus.Error.NameHasNoOwner")
		}
	}
	if member == f.refuses {
		fail("org.freedesktop.DBus.Error.AccessDenied")
	}
	if len(reply.Body) > 0 {
		reply.Headers[dbus.FieldSignature] = hint(dbus.SignatureOf(reply.Body...))
	}
	return writeMessage(client, reply, 1)
}

func playing(messages ...*dbus.Message) func(func(*dbus.Message) error) {
	return func(send func(*dbus.Message) error) {
		for _, message := range messages {
			if err := send(message); err != nil {
				return
			}
		}
	}
}

func simple(title string) *dbus.Message {
	return notify(chatConnection, "chat", 0, title, "Hello", hints{})
}

func TestBecomesAMonitorOfTheBus(t *testing.T) {
	t.Parallel()
	server := &fakeBus{
		login:  "OK 0123\r\n",
		owners: map[string]string{freedesktopService: shellConnection, gtkService: ":1.40"},
		early: map[string][]*dbus.Message{
			freedesktopService: {ownerChanged(freedesktopService, "", ":1.3"), simple("before the start")},
			gtkService:         {ownerChanged(freedesktopService, shellConnection, ":1.31"), ownerChanged(gtkService, "", ":1.3")},
		},
		play: playing(
			to(":1.31", simple("one")),
			to(":1.3", simple("another program")),
			to(shellConnection, simple("the one before")),
			ownerChanged(freedesktopService, ":1.31", ":1.30"),
			to(":1.30", simple("two")),
			to(":1.40", addNotification("org.example.Chat", "7", hints{"title": hint("three")})),
		),
	}
	seen := watchBus(t, server.start(t))
	seen.awaitReady(t)
	seen.want(t, "one", "two", "three")
	if err := seen.end(t); !errors.Is(err, errBusClosed) {
		t.Fatalf("watch() = %v on a bus that ended", err)
	}
	if want := []string{"Hello", "AddMatch", "GetNameOwner", "AddMatch", "GetNameOwner", "BecomeMonitor"}; !slices.Equal(server.asked, want) {
		t.Fatalf("asked %q, want %q", server.asked, want)
	}
	if len(server.logins) != 2 || !strings.HasPrefix(server.logins[0], "\x00AUTH EXTERNAL ") {
		t.Fatalf("the login %q asks for more than messages, for example for open files of other programs", server.logins)
	}
}

func TestABusThatDoesNotLetTheNodeIn(t *testing.T) {
	t.Parallel()
	const denied = "org.freedesktop.DBus.Error.AccessDenied"
	for name, test := range map[string]struct {
		server *fakeBus
		want   string
	}{
		"another user":  {&fakeBus{login: "REJECTED EXTERNAL\r\n"}, "log in to the session bus: the session bus does not accept this user"},
		"no greeting":   {&fakeBus{login: "OK 0123\r\n", refuses: "Hello"}, "greet the session bus: " + denied},
		"no answer":     {&fakeBus{login: "OK 0123\r\n", refuses: "GetNameOwner"}, "ask the session bus who shows notifications: " + denied},
		"no monitors":   {&fakeBus{login: "OK 0123\r\n", refuses: "BecomeMonitor"}, "the session bus does not let this program see notifications: " + denied},
		"no owner news": {&fakeBus{login: "OK 0123\r\n", refuses: "AddMatch"}, "ask the session bus to say who shows notifications: " + denied},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			seen := watchBus(t, test.server.start(t))
			if err := seen.end(t); err == nil || err.Error() != test.want {
				t.Fatalf("watch() = %v, want %s", err, test.want)
			}
			if len(seen.ready) != 0 {
				t.Fatal("said that it reads notifications")
			}
		})
	}
}

func TestABusThatDoesNotAnswer(t *testing.T) {
	t.Parallel()
	for name, server := range map[string]*fakeBus{
		"nothing at all": {},
		"no monitor":     {login: "OK 0123\r\n", play: func(func(*dbus.Message) error) {}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			source := server.start(t)
			source.patience = 100 * time.Millisecond
			dial := source.dial
			if server.play != nil {
				source.dial = func(ctx context.Context) (net.Conn, error) {
					socket, err := dial(ctx)
					return deafConnection{socket}, err
				}
			}
			started := time.Now()
			if err := source.watch(t.Context(), func() {}, func(posted) {}); !errors.Is(err, errBusSilent) {
				t.Fatalf("watch() = %v", err)
			}
			if waited := time.Since(started); waited > 5*time.Second {
				t.Fatalf("waited %v for a bus that says nothing", waited)
			}
		})
	}
}

type deafConnection struct{ net.Conn }

func (d deafConnection) Write(line []byte) (int, error) {
	if strings.Contains(string(line), "BecomeMonitor") {
		return len(line), nil
	}
	return d.Conn.Write(line)
}

func TestStopsWhileNotificationsArrive(t *testing.T) {
	t.Parallel()
	server := &fakeBus{login: "OK 0123\r\n", play: func(send func(*dbus.Message) error) {
		message := simple("one of many")
		for send(message) == nil {
		}
	}}
	source := server.start(t)
	for range 200 {
		ctx, stop := context.WithCancel(t.Context())
		seen := 0
		err := source.watch(ctx, func() {}, func(posted) {
			if seen++; seen == 3 {
				stop()
			}
		})
		stop()
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("watch() = %v after a stop", err)
		}
	}
}

func TestAMessageThatIsTooLongIsPassedOver(t *testing.T) {
	t.Parallel()
	server := &fakeBus{login: "OK 0123\r\n", play: playing(
		simple("one"),
		notify(chatConnection, "chat", 0, "too long", strings.Repeat("a", longestMessage), hints{}),
		notify(chatConnection, "chat", 0, "two", strings.Repeat("a", longestMessage/2), hints{"image-data": hint(make([]byte, 64<<10))}),
	)}
	watchBus(t, server.start(t)).want(t, "one", "two")
}

func TestABusThatSendsSomethingElse(t *testing.T) {
	t.Parallel()
	near, far := net.Pipe()
	defer func() { _ = near.Close() }()
	go func() { _, _ = far.Write([]byte("HTTP/1.1 400 Bad Request\r\n")) }()
	if _, err := newBusConnection(near).receive(); !errors.Is(err, errBusGarbled) {
		t.Fatalf("receive() = %v", err)
	}
}

func TestWhereTheSessionBusIs(t *testing.T) {
	for address, want := range map[string]string{
		"unix:path=/run/user/7/bus":                 "/run/user/7/bus",
		"unix:path=/tmp/a%20bus,guid=0123":          "/tmp/a bus",
		"unix:guid=0123,abstract=/tmp/dbus-example": "@/tmp/dbus-example",
		"unix:path=%zz":                             "",
		"unix:tmpdir=/tmp":                          "",
		"tcp:host=127.0.0.1,port=7":                 "",
		"":                                          "",
	} {
		if got := socketName(address); got != want {
			t.Errorf("socketName(%q) = %q, want %q", address, got, want)
		}
	}
	server := &fakeBus{login: "OK 0123\r\n", play: playing(simple("one"))}
	source := server.start(t)
	socket, err := source.dial(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	running := socket.RemoteAddr().String()
	_ = socket.Close()

	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "tcp:host=127.0.0.1,port=7;unix:path=/nowhere/bus;unix:path="+running)
	source.dial = dialSessionBus
	watchBus(t, source).want(t, "one")
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "autolaunch:")
	t.Setenv("XDG_RUNTIME_DIR", filepath.Dir(running))
	watchBus(t, source).want(t, "one")
	t.Setenv("XDG_RUNTIME_DIR", "")
	if address := sessionBusAddress(); !strings.HasPrefix(address, "unix:path=/run/user/") {
		t.Errorf("looks for the bus at %s", address)
	}
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "tcp:host=127.0.0.1,port=7")
	if _, err := dialSessionBus(t.Context()); !errors.Is(err, errNoSocket) {
		t.Errorf("dialSessionBus() = %v", err)
	}
}
