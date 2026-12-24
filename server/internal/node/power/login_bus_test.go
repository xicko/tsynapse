package power

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/godbus/dbus/v5"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	ownUser  = 1000
	serialAt = 8
)

type fakeLoginService struct {
	flagless bool
	unsaved  bool
	quiet    bool

	mutex  sync.Mutex
	locked bool
	asked  []string
}

func (f *fakeLoginService) bus(t *testing.T) loginBus {
	t.Helper()
	var serving sync.WaitGroup
	t.Cleanup(serving.Wait)
	dial := func(ctx context.Context) (*dbus.Conn, error) {
		client, server := net.Pipe()
		serving.Go(func() { f.serve(server) })
		connection, err := dbus.NewConn(client, dbus.WithContext(ctx))
		if err != nil {
			return nil, err
		}
		if err := connection.Auth([]dbus.Auth{dbus.AuthAnonymous()}); err != nil {
			return nil, err
		}
		return connection, nil
	}
	return loginBus{user: ownUser, dial: dial, dialDesktop: dial}
}

func (f *fakeLoginService) serve(socket net.Conn) {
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
		if question.Flags&dbus.FlagNoReplyExpected != 0 {
			continue
		}
		var encoded bytes.Buffer
		if err := f.answer(question).EncodeTo(&encoded, binary.LittleEndian); err != nil {
			return
		}
		binary.LittleEndian.PutUint32(encoded.Bytes()[serialAt:], 1)
		if _, err := socket.Write(encoded.Bytes()); err != nil {
			return
		}
	}
}

func (f *fakeLoginService) answer(question *dbus.Message) *dbus.Message {
	path, _ := question.Headers[dbus.FieldPath].Value().(dbus.ObjectPath)
	member, _ := question.Headers[dbus.FieldMember].Value().(string)
	f.mutex.Lock()
	defer f.mutex.Unlock()
	reply := &dbus.Message{Type: dbus.TypeMethodReply, Headers: map[dbus.HeaderField]dbus.Variant{
		dbus.FieldReplySerial: dbus.MakeVariant(question.Serial()),
	}}
	if !strings.HasPrefix(member, "Can") && !strings.HasPrefix(member, "List") && member != "Get" && member != "IsInhibited" {
		f.asked = append(f.asked, fmt.Sprint(member, " ", dbus.SignatureOf(question.Body...), " ", question.Body))
	}
	switch member {
	case "CanSuspend":
		reply.Body = []any{"yes"}
	case "CanPowerOff":
		reply.Body = []any{"challenge"}
	case "CanReboot":
		reply.Body = []any{"na"}
	case "IsInhibited":
		reply.Body = []any{f.unsaved && question.Body[0] == uint32(1)}
	case "ListInhibitors":
		if f.quiet {
			reply.Body = []any{[]inhibitor{}}
			break
		}
		reply.Body = []any{[]inhibitor{{What: "shutdown", Who: "an editor", Why: "unsaved", Mode: "block", User: ownUser, PID: 7}}}
	case "ListSessions":
		reply.Body = []any{[]listedSession{
			{ID: "1", User: ownUser, Name: "me", Path: "/session/text"},
			{ID: "2", User: ownUser, Name: "me", Seat: "seat0", Path: "/session/desktop"},
			{ID: "3", User: 1001, Name: "other", Seat: "seat0", Path: "/session/other"},
		}}
	case "Get":
		reply.Body = []any{f.property(path, question.Body[1])}
	case "Lock":
		f.locked = true
	case "PowerOffWithFlags":
		if f.flagless {
			reply.Type = dbus.TypeError
			reply.Headers[dbus.FieldErrorName] = dbus.MakeVariant(unknownMethod)
		}
	}
	if len(reply.Body) > 0 {
		reply.Headers[dbus.FieldSignature] = dbus.MakeVariant(dbus.SignatureOf(reply.Body...))
	}
	return reply
}

func (f *fakeLoginService) property(path dbus.ObjectPath, name any) dbus.Variant {
	switch name {
	case "LockedHint":
		return dbus.MakeVariant(f.locked)
	case "State":
		return dbus.MakeVariant("active")
	default:
		if path == "/session/text" {
			return dbus.MakeVariant("tty")
		}
		return dbus.MakeVariant("wayland")
	}
}

func (f *fakeLoginService) take() []string {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	taken := f.asked
	f.asked = nil
	return taken
}

func TestWhatLogindIsAsked(t *testing.T) {
	t.Parallel()
	service := &fakeLoginService{}
	computer := linux{manager: service.bus(t)}
	offer := computer.Look(t.Context())
	if !slices.Equal(offer.Actions, []nodelink.PowerAction{nodelink.PowerSleep, nodelink.PowerLock}) {
		t.Fatalf("offer = %+v", offer)
	}
	if asked := service.take(); len(asked) != 0 {
		t.Fatalf("looking changed something: %q", asked)
	}
	for _, step := range []struct {
		change nodelink.PowerChange
		err    string
		asked  []string
	}{
		{nodelink.PowerChange{Action: nodelink.PowerShutDown}, "stopped by an editor", nil},
		{nodelink.PowerChange{Action: nodelink.PowerSleep}, "", []string{"Suspend b [false]"}},
		{nodelink.PowerChange{Action: nodelink.PowerShutDown, Force: true}, "", []string{"PowerOffWithFlags t [16]"}},
		{nodelink.PowerChange{Action: nodelink.PowerRestart, Force: true}, "", []string{"RebootWithFlags t [16]"}},
		{nodelink.PowerChange{Action: nodelink.PowerLock}, "", []string{"Lock  []"}},
	} {
		err := computer.Start(t.Context(), step.change)
		if (err == nil) != (step.err == "") || err != nil && err.Error() != step.err {
			t.Fatalf("%+v = %v, want %q", step.change, err, step.err)
		}
		if asked := service.take(); !slices.Equal(asked, step.asked) {
			t.Fatalf("%+v asked %q, want %q", step.change, asked, step.asked)
		}
	}
}

func TestAnOlderLogindIsForcedWithoutFlags(t *testing.T) {
	t.Parallel()
	service := &fakeLoginService{flagless: true}
	if err := (linux{manager: service.bus(t)}).Start(t.Context(), nodelink.PowerChange{Action: nodelink.PowerShutDown, Force: true}); err != nil {
		t.Fatal(err)
	}
	if asked := service.take(); !slices.Equal(asked, []string{"PowerOffWithFlags t [16]", "PowerOff b [false]"}) {
		t.Fatalf("asked %q", asked)
	}
}

func TestAProgramOnTheDesktopWithUnsavedWork(t *testing.T) {
	t.Parallel()
	service := &fakeLoginService{quiet: true, unsaved: true}
	restart := nodelink.PowerChange{Action: nodelink.PowerRestart}
	if err := (linux{manager: service.bus(t)}).Start(t.Context(), restart); !errors.Is(err, errUnsaved) {
		t.Fatalf("restart = %v", err)
	}
	saved := &fakeLoginService{quiet: true}
	if err := (linux{manager: saved.bus(t)}).Start(t.Context(), restart); err != nil {
		t.Fatal(err)
	}
	if asked := saved.take(); !slices.Equal(asked, []string{"Reboot b [false]"}) {
		t.Fatalf("asked %q", asked)
	}
}
