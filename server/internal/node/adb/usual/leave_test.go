package usual

import (
	"context"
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
	takesOut = "host:disconnect:"
	onACable = "USB0123\tdevice\n"
	byItself = "adb-SAMPLE-abc._adb-tls-connect._tcp\tdevice\nadb-SAMPLE-def._adb-tls-connect._tcp.\tdevice\n"
	ofTheHub = "100.64.0.7:5555\tdevice\n"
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
			answering.Go(func() {
				defer ownserver.CloseWith(t.Context(), connection)()
				fake.answer(connection)
			})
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
		f.devices = strings.ReplaceAll(f.devices, strings.TrimPrefix(service, takesOut)+"\tdevice\n", "")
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

func (f *fakeServer) disconnected() []string {
	var serials []string
	for _, service := range f.services() {
		if serial, isTakenOut := strings.CutPrefix(service, takesOut); isTakenOut {
			serials = append(serials, serial)
		}
	}
	return serials
}

func (f *fakeServer) wants(t *testing.T, leaving *Leaving, isEnded bool, when string) {
	t.Helper()
	if err := leaving.GoOn(t.Context()); err != nil {
		t.Fatalf("%s: %v", when, err)
	}
	if wasKilled := slices.Contains(f.services(), kill); wasKilled != isEnded || leaving.left.IsOver != isEnded {
		t.Fatalf("%s: ended %v, over %v, want %v, after %q", when, wasKilled, leaving.left.IsOver, isEnded, f.services())
	}
}

func TestTheServerOfTheOldNodeEndsWhenNobodyUsesIt(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	const nearby = "192.0.2.20:5555\tdevice\n"
	fake, server := startServer(t, ofTheHub+"[fd7a:115c:a1e0::7]:5555\tdevice\n"+nearby+byItself)
	fake.wants(t, NewLeaving(server, folder), false, "with a phone that somebody connected")
	if want := []string{"100.64.0.7:5555", "[fd7a:115c:a1e0::7]:5555"}; !slices.Equal(fake.disconnected(), want) {
		t.Fatalf("disconnected %q, want %q", fake.disconnected(), want)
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
	if again := NewLeaving(server, folder); again.GoOn(t.Context()) != nil || !again.left.IsOver {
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
	if err := first.GoOn(t.Context()); err != nil || !first.left.IsOver {
		t.Fatalf("with nobody there it is not over, %v", err)
	}
	later := NewLeaving(server, folder)
	if err := later.GoOn(t.Context()); err != nil || !later.left.IsOver || len(fake.services()) > 0 {
		t.Fatalf("a later server got %q, %v", fake.services(), err)
	}

	folder = t.TempDir()
	replaced := NewLeaving(server, folder)
	replaced.left = note{Program: &program{ID: int32(os.Getpid()), Started: time.Hour}}
	if err := replaced.write(); err != nil {
		t.Fatal(err)
	}
	replaced = NewLeaving(server, folder)
	if err := replaced.GoOn(t.Context()); err != nil || !replaced.left.IsOver || len(fake.services()) > 0 {
		t.Fatalf("a server in place of the old one got %q, %v", fake.services(), err)
	}
}

func TestLeavingIsTriedAgainAfterAFailure(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	fake, server := startServer(t, ofTheHub)
	fake.become(func(f *fakeServer) { f.isSilent = true })
	leaving := NewLeaving(server, folder)
	if err := leaving.GoOn(t.Context()); err == nil || leaving.left.IsOver {
		t.Fatal("a server that says nothing counts as left")
	}
	if _, err := os.Stat(filepath.Join(folder, noteFile)); err == nil {
		t.Fatal("a failure is remembered as done")
	}
	fake.become(func(f *fakeServer) { f.isSilent = false })
	fake.wants(t, leaving, true, "when it answers again")
	if len(fake.disconnected()) != 1 {
		t.Fatalf("the phone was not taken out, %q", fake.services())
	}
}

func TestNoPhoneIsTakenFromAProgramThatUsesTheServer(t *testing.T) {
	t.Parallel()
	fake, server := startServer(t, ofTheHub)
	log, err := server.Dial(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	leaving := NewLeaving(server, t.TempDir())
	for range 2 {
		fake.wants(t, leaving, false, "with a log that runs")
	}
	if taken := fake.disconnected(); len(taken) > 0 {
		t.Fatalf("the log lost its phone, %q", taken)
	}
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}
	fake.wants(t, leaving, true, "after the log")
	if len(fake.disconnected()) != 1 {
		t.Fatalf("the phone was not taken out, %q", fake.services())
	}
}

func TestTheConnectionOfTheNodeItselfKeepsNoServer(t *testing.T) {
	t.Parallel()
	fake, server := startServer(t, ofTheHub)
	own, err := server.Dial(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = own.Close() }()
	leaving := NewLeaving(server, t.TempDir())
	fake.wants(t, leaving, false, "before the node knows its connection")
	if err := leaving.GoOn(t.Context(), PortOf(own)); err != nil || !leaving.left.IsOver {
		t.Fatalf("over %v, %v, after %q", leaving.left.IsOver, err, fake.services())
	}
}

func TestPhonesAreTakenOutOnceAlsoWithoutANote(t *testing.T) {
	t.Parallel()
	folder := filepath.Join(t.TempDir(), "settings")
	fake, server := startServer(t, ofTheHub+onACable)
	leaving := NewLeaving(server, folder)
	if err := leaving.read(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(folder, nil, noteMode); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := leaving.GoOn(t.Context()); err == nil {
			t.Fatal("nobody hears that the note could not be written")
		}
		fake.become(func(f *fakeServer) { f.devices = ofTheHub + onACable })
	}
	if taken := fake.disconnected(); len(taken) != 1 {
		t.Fatalf("taken out %q, want the phone of the first time only", taken)
	}
}

func TestTheServerOfAnotherAccountIsLeftAlone(t *testing.T) {
	t.Parallel()
	fake, server := startServer(t, ofTheHub)
	leaving := NewLeaving(server, t.TempDir())
	leaving.ownProgram = func(context.Context) (program, []uint32, bool, error) { return program{}, nil, false, nil }
	if err := leaving.GoOn(t.Context()); err != nil || !leaving.left.IsOver || len(fake.services()) > 0 {
		t.Fatalf("over %v, %v, it was asked %q", leaving.left.IsOver, err, fake.services())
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
	if err := leaving.GoOn(t.Context()); err != nil || !leaving.left.IsOver {
		t.Fatalf("over %v, %v", leaving.left.IsOver, err)
	}
}
