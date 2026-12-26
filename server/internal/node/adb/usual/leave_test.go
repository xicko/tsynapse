package usual

import (
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/adb/ownserver"
)

const (
	kill     = "host:kill"
	onACable = "USB0123\tdevice\n"
	byItself = "adb-SAMPLE-abc._adb-tls-connect._tcp\tdevice\n"
)

type fakeServer struct {
	listener net.Listener

	mutex    sync.Mutex
	devices  string
	forwards string
	isSilent bool
	asked    []string
}

func startServer(t *testing.T, devices string) (*fakeServer, Server) {
	t.Helper()
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	fake := &fakeServer{listener: listener, devices: devices}
	var answering sync.WaitGroup
	answering.Go(func() {
		for {
			connection, err := listener.Accept()
			if err != nil {
				return
			}
			answering.Go(func() { fake.answer(connection) })
		}
	})
	t.Cleanup(func() {
		_ = listener.Close()
		answering.Wait()
	})
	return fake, Server{network: "tcp", address: listener.Addr().String()}
}

func (f *fakeServer) answer(connection net.Conn) {
	defer func() { _ = connection.Close() }()
	service, err := ownserver.ReadAnswer(connection)
	if err != nil {
		return
	}
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if f.isSilent {
		return
	}
	f.asked = append(f.asked, service)
	var answer string
	switch service {
	case "host:devices":
		answer = f.devices
	case "host:list-forward":
		answer = f.forwards
	case kill:
		_, _ = io.WriteString(connection, "OKAY")
		_ = f.listener.Close()
		return
	default:
		f.devices = strings.ReplaceAll(f.devices, strings.TrimPrefix(service, "host:disconnect:")+"\tdevice\n", "")
	}
	_, _ = fmt.Fprintf(connection, "OKAY%04x%s", len(answer), answer)
}

func (f *fakeServer) become(change func(*fakeServer)) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	change(f)
}

func (f *fakeServer) services() []string {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return slices.Clone(f.asked)
}

func (f *fakeServer) wants(t *testing.T, leaving *Leaving, isEnded bool, when string) {
	t.Helper()
	if err := leaving.GoOn(t.Context()); err != nil {
		t.Fatalf("%s: %v", when, err)
	}
	if wasKilled := slices.Contains(f.services(), kill); wasKilled != isEnded || leaving.IsOver() != isEnded {
		t.Fatalf("%s: ended %v, over %v, want %v, after %q", when, wasKilled, leaving.IsOver(), isEnded, f.services())
	}
}

func TestTheServerOfTheOldNodeEndsWhenNobodyUsesIt(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	const nearby = "192.0.2.20:5555\tdevice\n"
	fake, server := startServer(t, "100.64.0.7:5555\tdevice\n[fd7a:115c:a1e0::7]:5555\tdevice\n"+nearby+byItself)
	fake.wants(t, NewLeaving(server, folder), false, "with a phone that somebody connected")
	disconnected := slices.DeleteFunc(fake.services(), func(service string) bool { return !strings.HasPrefix(service, "host:disconnect:") })
	if want := []string{"host:disconnect:100.64.0.7:5555", "host:disconnect:[fd7a:115c:a1e0::7]:5555"}; !slices.Equal(disconnected, want) {
		t.Fatalf("disconnected %q, want %q", disconnected, want)
	}

	leaving := NewLeaving(server, folder)
	fake.become(func(f *fakeServer) { f.devices = byItself + onACable })
	fake.wants(t, leaving, false, "with a phone on a cable")
	fake.become(func(f *fakeServer) { f.devices, f.forwards = byItself, "SAMPLE tcp:1 tcp:2\n" })
	fake.wants(t, leaving, false, "with a forwarded port")
	fake.become(func(f *fakeServer) { f.forwards = "" })
	client, err := server.Dial(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	fake.wants(t, leaving, false, "with another client")
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	fake.wants(t, leaving, true, "without anybody")
	if again := NewLeaving(server, folder); again.GoOn(t.Context()) != nil || !again.IsOver() {
		t.Fatal("it is not remembered that this is over")
	}
}

func TestAServerThatCameAfterTheUpdateIsLeftAlone(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	fake, server := startServer(t, "")
	nobody, gone := startServer(t, "")
	if err := nobody.listener.Close(); err != nil {
		t.Fatal(err)
	}
	first := NewLeaving(gone, folder)
	if err := first.GoOn(t.Context()); err != nil || !first.IsOver() {
		t.Fatalf("with nobody there it is not over, %v", err)
	}
	later := NewLeaving(server, folder)
	if err := later.GoOn(t.Context()); err != nil || !later.IsOver() || len(fake.services()) > 0 {
		t.Fatalf("a later server got %q, %v", fake.services(), err)
	}

	folder = t.TempDir()
	replaced := NewLeaving(server, folder)
	if err := replaced.write(note{Program: &program{ID: int32(os.Getpid()), Started: time.Now().Add(-24 * time.Hour)}}); err != nil {
		t.Fatal(err)
	}
	if err := replaced.GoOn(t.Context()); err != nil || !replaced.IsOver() || len(fake.services()) > 0 {
		t.Fatalf("a server in place of the old one got %q, %v", fake.services(), err)
	}
}

func TestLeavingIsTriedAgainAfterAFailure(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	fake, server := startServer(t, "100.64.0.7:5555\tdevice\n")
	fake.become(func(f *fakeServer) { f.isSilent = true })
	leaving := NewLeaving(server, folder)
	if err := leaving.GoOn(t.Context()); err == nil || leaving.IsOver() {
		t.Fatal("a server that says nothing counts as left")
	}
	if _, err := os.Stat(filepath.Join(folder, noteFile)); err == nil {
		t.Fatal("a failure is remembered as done")
	}
	fake.become(func(f *fakeServer) { f.isSilent = false })
	fake.wants(t, leaving, true, "when it answers again")
	if !slices.Contains(fake.services(), "host:disconnect:100.64.0.7:5555") {
		t.Fatalf("the phone was not taken out, %q", fake.services())
	}
}

func TestAProgramThatIsNoAdbIsLeftAlone(t *testing.T) {
	t.Parallel()
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	go func() {
		for {
			connection, err := listener.Accept()
			if err != nil {
				return
			}
			_, _ = ownserver.ReadAnswer(connection)
			_, _ = io.WriteString(connection, "HTTP/1.1 400 Bad Request\r\n\r\n")
			_ = connection.Close()
		}
	}()
	leaving := NewLeaving(Server{network: "tcp", address: listener.Addr().String()}, t.TempDir())
	if err := leaving.GoOn(t.Context()); err != nil || !leaving.IsOver() {
		t.Fatalf("over %v, %v", leaving.IsOver(), err)
	}
}
