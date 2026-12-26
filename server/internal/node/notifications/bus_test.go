package notifications

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"

	"github.com/xicko/tsynapse/server/internal/clock"
)

const patience = time.Minute

const busSettings = `<busconfig>
<type>session</type>
<listen>unix:path=%s</listen>
<auth>EXTERNAL</auth>
<policy context="default">
<allow send_destination="*" eavesdrop="true"/>
<allow eavesdrop="true"/>
<allow own="*"/>
%s
</policy>
</busconfig>`

type sessionBus struct {
	address string
	process *exec.Cmd
}

func startBus(t *testing.T, folder, extraPolicy string) sessionBus {
	t.Helper()
	program, err := exec.LookPath("dbus-daemon")
	if err != nil {
		t.Skip("this computer has no dbus-daemon")
	}
	socket := filepath.Join(folder, "bus")
	settings := filepath.Join(folder, "bus.conf")
	if err := os.WriteFile(settings, fmt.Appendf(nil, busSettings, socket, extraPolicy), 0o600); err != nil {
		t.Fatal(err)
	}
	command := exec.CommandContext(t.Context(), program, "--config-file="+settings, "--nofork", "--print-address")
	output, err := command.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	address, err := bufio.NewReader(output).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	running := sessionBus{address: strings.TrimSpace(address), process: command}
	t.Cleanup(running.stop)
	return running
}

func (b sessionBus) stop() {
	_ = b.process.Process.Kill()
	_ = b.process.Wait()
	_ = os.Remove(strings.TrimPrefix(strings.Split(b.address, ",")[0], "unix:path="))
}

func (b sessionBus) source() bus {
	return bus{
		dial: func(ctx context.Context) (net.Conn, error) { return dialBus(ctx, b.address) },
		now:  clock.Now,

		patience: busTimeout,
	}
}

func (b sessionBus) connect(t *testing.T) *dbus.Conn {
	t.Helper()
	connection, err := dbus.Connect(b.address)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	return connection
}

type desktop struct{ shell *dbus.Conn }

func (d desktop) Notify(app string, replaced uint32, icon, title, body string, actions []string, extra hints, timeout int32) (uint32, *dbus.Error) {
	if d.shell != nil {
		d.shell.Object("org.gnome.Shell", "/org/freedesktop/Notifications").
			Call(freedesktopService+".Notify", dbus.FlagNoReplyExpected, app, replaced, icon, title, body, actions, extra, timeout)
	}
	return 1, nil
}

func (desktop) AddNotification(string, string, hints) *dbus.Error {
	return nil
}

func own(t *testing.T, connection *dbus.Conn, server desktop, name string, service string, path dbus.ObjectPath) {
	t.Helper()
	if err := connection.Export(server, path, service); err != nil {
		t.Fatal(err)
	}
	if reply, err := connection.RequestName(name, dbus.NameFlagDoNotQueue); err != nil || reply != dbus.RequestNameReplyPrimaryOwner {
		t.Fatalf("RequestName(%s) = %v, %v", name, reply, err)
	}
}

func send(t *testing.T, connection *dbus.Conn, title string, extra hints) {
	t.Helper()
	sent := connection.Object(freedesktopService, "/org/freedesktop/Notifications").
		Call(freedesktopService+".Notify", 0, "chat", uint32(0), "", title, "Hello", []string{}, extra, int32(-1))
	if sent.Err != nil {
		t.Fatal(sent.Err)
	}
}

type watched struct {
	posts    chan posted
	ready    chan struct{}
	finished chan error
	stop     func()
}

func watchBus(t *testing.T, source bus) watched {
	t.Helper()
	ctx, stop := context.WithCancel(t.Context())
	t.Cleanup(stop)
	running := watched{posts: make(chan posted, 100), ready: make(chan struct{}, 1), finished: make(chan error, 1), stop: stop}
	go func() {
		running.finished <- source.watch(ctx, func() { running.ready <- struct{}{} }, func(post posted) { running.posts <- post })
	}()
	return running
}

func (w watched) awaitReady(t *testing.T) {
	t.Helper()
	select {
	case <-w.ready:
	case err := <-w.finished:
		t.Fatalf("watch() = %v", err)
	case <-time.After(patience):
		t.Fatal("the bus never let the monitor in")
	}
}

func (w watched) want(t *testing.T, titles ...string) {
	t.Helper()
	for _, title := range titles {
		select {
		case post := <-w.posts:
			if post.title != title {
				t.Fatalf("saw %q, want %q", post.title, title)
			}
		case <-time.After(patience):
			t.Fatalf("never saw %q", title)
		}
	}
}

func (w watched) end(t *testing.T) error {
	t.Helper()
	select {
	case err := <-w.finished:
		return err
	case <-time.After(patience):
		t.Fatal("watch() goes on")
		return nil
	}
}

func TestWatchesARealSessionBus(t *testing.T) {
	t.Parallel()
	running := startBus(t, t.TempDir(), "")
	server := running.connect(t)
	own(t, server, desktop{}, freedesktopService, freedesktopService, "/org/freedesktop/Notifications")
	own(t, running.connect(t), desktop{}, gtkService, gtkService, "/org/gtk/Notifications")
	app := running.connect(t)
	send(t, app, "before the start", nil)

	seen := watchBus(t, running.source())
	seen.awaitReady(t)
	send(t, app, "one", nil)
	send(t, app, "passing", hints{"transient": hint(true)})
	added := app.Object(gtkService, "/org/gtk/Notifications").
		Call(gtkService+".AddNotification", 0, "org.example.Chat", "7", hints{"title": hint("two"), "body": hint("Hello")})
	if added.Err != nil {
		t.Fatal(added.Err)
	}
	toItself := app.Object(app.Names()[0], "/org/freedesktop/Notifications").
		Go(freedesktopService+".Notify", dbus.FlagNoReplyExpected, nil, "chat", uint32(0), "", "nobody sees this", "Hello", []string{}, hints{}, int32(-1))
	if toItself.Err != nil {
		t.Fatal(toItself.Err)
	}
	toTheConnection := app.Object(server.Names()[0], "/org/freedesktop/Notifications").
		Call(freedesktopService+".Notify", 0, "chat", uint32(0), "", "three", "Hello", []string{}, hints{}, int32(-1))
	if toTheConnection.Err != nil {
		t.Fatal(toTheConnection.Err)
	}
	send(t, app, "four", nil)
	seen.want(t, "one", "two", "three", "four")

	seen.stop()
	if err := seen.end(t); !errors.Is(err, context.Canceled) {
		t.Fatalf("watch() = %v after a stop", err)
	}
}

func TestSeesANotificationOnceWhenGNOMEPassesItOn(t *testing.T) {
	t.Parallel()
	running := startBus(t, t.TempDir(), "")
	own(t, running.connect(t), desktop{}, "org.gnome.Shell", freedesktopService, "/org/freedesktop/Notifications")
	proxy := running.connect(t)
	own(t, proxy, desktop{shell: proxy}, freedesktopService, freedesktopService, "/org/freedesktop/Notifications")

	seen := watchBus(t, running.source())
	seen.awaitReady(t)
	app := running.connect(t)
	send(t, app, "one", nil)
	send(t, app, "two", nil)
	seen.want(t, "one", "two")

	if _, err := proxy.ReleaseName(freedesktopService); err != nil {
		t.Fatal(err)
	}
	next := running.connect(t)
	own(t, next, desktop{shell: next}, freedesktopService, freedesktopService, "/org/freedesktop/Notifications")
	send(t, app, "three", nil)
	send(t, app, "four", nil)
	seen.want(t, "three", "four")
}

func TestABusThatRefusesOrEnds(t *testing.T) {
	t.Parallel()
	refusing := startBus(t, t.TempDir(), `<deny send_destination="org.freedesktop.DBus" send_interface="org.freedesktop.DBus.Monitoring"/>`)
	err := watchBus(t, refusing.source()).end(t)
	if err == nil || !strings.Contains(err.Error(), "does not let this program see notifications: org.freedesktop.DBus.Error.AccessDenied") {
		t.Fatalf("watch() = %v on a bus that refuses", err)
	}

	ending := startBus(t, t.TempDir(), "")
	seen := watchBus(t, ending.source())
	seen.awaitReady(t)
	ending.stop()
	if err := seen.end(t); err == nil || errors.Is(err, context.Canceled) {
		t.Fatalf("watch() = %v on a bus that ended", err)
	}
}

func TestWatchesAgainAfterTheBusStarted(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	source := sessionBus{address: "unix:path=" + filepath.Join(folder, "bus")}.source()
	executor, written := loggedExecutor(source)
	ctx, stop := context.WithCancel(t.Context())
	finished := make(chan struct{})
	go func() { executor.Watch(ctx); close(finished) }()
	t.Cleanup(func() { stop(); <-finished })
	waitFor(t, func() bool { return strings.Contains(written.String(), "a capability is off") })

	running := startBus(t, folder, "")
	own(t, running.connect(t), desktop{}, freedesktopService, freedesktopService, "/org/freedesktop/Notifications")
	waitFor(t, func() bool { return strings.Contains(written.String(), "a capability is on again") })
	send(t, running.connect(t), "one", nil)
	waitFor(t, func() bool { return len(titles(executor.outbox)) == 1 })
}

func waitFor(t *testing.T, happened func() bool) {
	t.Helper()
	for deadline := time.Now().Add(patience); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if happened() {
			return
		}
	}
	t.Fatal("this never happened")
}
