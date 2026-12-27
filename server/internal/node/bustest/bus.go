package bustest

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"net"
	"strings"
	"sync"
	"testing"

	"github.com/godbus/dbus/v5"
)

const serialAt = 8

type Question struct {
	Path   dbus.ObjectPath
	Member string
	Body   []any
}

type Answer func(question Question) (body []any, problem string)

type Bus struct {
	answer  Answer
	serving sync.WaitGroup

	mutex  sync.Mutex
	newest net.Conn
}

func New(t *testing.T, answer Answer) *Bus {
	t.Helper()
	bus := &Bus{answer: answer}
	t.Cleanup(bus.serving.Wait)
	return bus
}

func (b *Bus) Dial(ctx context.Context) (*dbus.Conn, error) {
	client, server := net.Pipe()
	b.mutex.Lock()
	b.newest = server
	b.mutex.Unlock()
	b.serving.Go(func() { b.serve(server) })
	connection, err := dbus.NewConn(client, dbus.WithContext(ctx))
	if err != nil {
		return nil, err
	}
	if err := connection.Auth([]dbus.Auth{dbus.AuthAnonymous()}); err != nil {
		return nil, err
	}
	return connection, nil
}

func (b *Bus) Signal(path dbus.ObjectPath, from, member string, body ...any) error {
	b.mutex.Lock()
	newest := b.newest
	b.mutex.Unlock()
	return b.write(newest, &dbus.Message{Type: dbus.TypeSignal, Headers: map[dbus.HeaderField]dbus.Variant{
		dbus.FieldPath:      dbus.MakeVariant(path),
		dbus.FieldInterface: dbus.MakeVariant(from),
		dbus.FieldMember:    dbus.MakeVariant(member),
	}, Body: body})
}

func (b *Bus) HangUp() error {
	b.mutex.Lock()
	newest := b.newest
	b.mutex.Unlock()
	return newest.Close()
}

func (b *Bus) serve(socket net.Conn) {
	defer func() { _ = socket.Close() }()
	input := bufio.NewReader(socket)
	if !letIn(socket, input) {
		return
	}
	for {
		question, err := dbus.DecodeMessage(input)
		if err != nil {
			return
		}
		if question.Flags&dbus.FlagNoReplyExpected != 0 {
			continue
		}
		if err := b.write(socket, b.reply(question)); err != nil {
			return
		}
	}
}

func letIn(socket net.Conn, input *bufio.Reader) bool {
	for {
		line, err := input.ReadString('\n')
		if err != nil {
			return false
		}
		line = strings.Trim(line, "\x00\r\n")
		if line == "BEGIN" {
			return true
		}
		answer := "OK 0123456789abcdef0123456789abcdef\r\n"
		if line == "AUTH" {
			answer = "REJECTED ANONYMOUS\r\n"
		}
		if _, err := socket.Write([]byte(answer)); err != nil {
			return false
		}
	}
}

func (b *Bus) reply(question *dbus.Message) *dbus.Message {
	path, _ := question.Headers[dbus.FieldPath].Value().(dbus.ObjectPath)
	member, _ := question.Headers[dbus.FieldMember].Value().(string)
	body, problem := b.answer(Question{Path: path, Member: member, Body: question.Body})
	reply := &dbus.Message{Type: dbus.TypeMethodReply, Body: body, Headers: map[dbus.HeaderField]dbus.Variant{
		dbus.FieldReplySerial: dbus.MakeVariant(question.Serial()),
	}}
	if problem != "" {
		reply.Type = dbus.TypeError
		reply.Headers[dbus.FieldErrorName] = dbus.MakeVariant(problem)
	}
	return reply
}

func (b *Bus) write(socket net.Conn, message *dbus.Message) error {
	if len(message.Body) > 0 {
		message.Headers[dbus.FieldSignature] = dbus.MakeVariant(dbus.SignatureOf(message.Body...))
	}
	var encoded bytes.Buffer
	if err := message.EncodeTo(&encoded, binary.LittleEndian); err != nil {
		return err
	}
	binary.LittleEndian.PutUint32(encoded.Bytes()[serialAt:], 1)
	b.mutex.Lock()
	defer b.mutex.Unlock()
	_, err := socket.Write(encoded.Bytes())
	return err
}
