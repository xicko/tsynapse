package notifications

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io"
	"net"
	"os"
	"strconv"

	"github.com/godbus/dbus/v5"
)

const (
	bodyLengthAt   = 4
	serialAt       = 8
	fieldsLengthAt = 12
	fixedLength    = 16

	longestMessage = 16 << 20
)

var (
	errBusClosed  = errors.New("the session bus closed the connection")
	errBusGarbled = errors.New("the session bus sent something else than messages")
	errBusLogin   = errors.New("the session bus does not accept this user")
)

type busRefusalError string

func (r busRefusalError) Error() string {
	return string(r)
}

type busConnection struct {
	socket net.Conn
	input  *bufio.Reader
	serial uint32
}

func newBusConnection(socket net.Conn) *busConnection {
	return &busConnection{socket: socket, input: bufio.NewReader(socket)}
}

func (c *busConnection) logIn() error {
	user := hex.EncodeToString([]byte(strconv.Itoa(os.Geteuid())))
	if _, err := io.WriteString(c.socket, "\x00AUTH EXTERNAL "+user+"\r\n"); err != nil {
		return err
	}
	answer, err := c.input.ReadSlice('\n')
	if err != nil {
		return closedOr(err)
	}
	if !bytes.HasPrefix(answer, []byte("OK")) {
		return errBusLogin
	}
	_, err = io.WriteString(c.socket, "BEGIN\r\n")
	return err
}

func (c *busConnection) ask(meanwhile func(*dbus.Message), scope, member string, arguments ...any) (*dbus.Message, error) {
	c.serial++
	question := &dbus.Message{
		Type: dbus.TypeMethodCall,
		Headers: map[dbus.HeaderField]dbus.Variant{
			dbus.FieldDestination: dbus.MakeVariant(busName),
			dbus.FieldPath:        dbus.MakeVariant(dbus.ObjectPath("/org/freedesktop/DBus")),
			dbus.FieldInterface:   dbus.MakeVariant(scope),
			dbus.FieldMember:      dbus.MakeVariant(member),
		},
		Body: arguments,
	}
	if len(arguments) > 0 {
		question.Headers[dbus.FieldSignature] = dbus.MakeVariant(dbus.SignatureOf(arguments...))
	}
	if err := writeMessage(c.socket, question, c.serial); err != nil {
		return nil, err
	}
	for {
		message, err := c.receive()
		if err != nil {
			return nil, err
		}
		if message.Headers[dbus.FieldReplySerial].Value() != any(c.serial) {
			meanwhile(message)
			continue
		}
		if message.Type == dbus.TypeError {
			return nil, busRefusalError(header(message, dbus.FieldErrorName))
		}
		return message, nil
	}
}

func (c *busConnection) receive() (*dbus.Message, error) {
	for {
		length, err := c.nextLength()
		if err != nil {
			return nil, closedOr(err)
		}
		content := io.LimitReader(c.input, length)
		var message *dbus.Message
		if length <= longestMessage {
			if decoded, err := dbus.DecodeMessage(content); err == nil {
				message = decoded
			}
		}
		if _, err := io.Copy(io.Discard, content); err != nil {
			return nil, err
		}
		if message != nil {
			return message, nil
		}
	}
}

func (c *busConnection) nextLength() (int64, error) {
	start, err := c.input.Peek(fixedLength)
	if err != nil {
		return 0, err
	}
	var order binary.ByteOrder
	switch start[0] {
	case 'l':
		order = binary.LittleEndian
	case 'B':
		order = binary.BigEndian
	default:
		return 0, errBusGarbled
	}
	fields := (int64(order.Uint32(start[fieldsLengthAt:])) + 7) / 8 * 8
	return fixedLength + fields + int64(order.Uint32(start[bodyLengthAt:])), nil
}

func writeMessage(output io.Writer, message *dbus.Message, serial uint32) error {
	var encoded bytes.Buffer
	if err := message.EncodeTo(&encoded, binary.LittleEndian); err != nil {
		return err
	}
	binary.LittleEndian.PutUint32(encoded.Bytes()[serialAt:], serial)
	_, err := output.Write(encoded.Bytes())
	return err
}

func closedOr(err error) error {
	if errors.Is(err, io.EOF) {
		return errBusClosed
	}
	return err
}

func header(message *dbus.Message, field dbus.HeaderField) string {
	value, _ := message.Headers[field].Value().(string)
	return value
}
