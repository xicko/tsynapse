package notifications

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/godbus/dbus/v5"
)

const (
	busTimeout  = 10 * time.Second
	busMessages = 256

	busName            = "org.freedesktop.DBus"
	freedesktopService = "org.freedesktop.Notifications"
	gtkService         = "org.gtk.Notifications"
)

var (
	watchedMessages = []string{
		"type='method_call',interface='" + freedesktopService + "',member='Notify'",
		"type='method_call',interface='" + gtkService + "',member='AddNotification'",
		"type='signal',sender='" + busName + "',interface='" + busName + "',member='NameOwnerChanged',arg0='" + freedesktopService + "'",
	}

	errBusSilent = errors.New("the session bus does not answer")
	errBusClosed = errors.New("the session bus closed the connection")
)

type bus struct {
	dial func(options ...dbus.ConnOption) (*dbus.Conn, error)
	apps appNames
	now  func() time.Time

	patience time.Duration
}

func (b bus) watch(ctx context.Context, ready func(), post func(posted)) error {
	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	patience := time.AfterFunc(b.patience, func() { stop(errBusSilent) })
	defer patience.Stop()
	err := b.follow(ctx, func() { patience.Stop(); ready() }, post)
	if errors.Is(context.Cause(ctx), errBusSilent) {
		return errBusSilent
	}
	return err
}

func (b bus) follow(ctx context.Context, ready func(), post func(posted)) error {
	connection, err := b.connect(ctx)
	if err != nil {
		return fmt.Errorf("reach the session bus: %w", err)
	}
	defer func() { _ = connection.Close() }()
	reader := busReader{apps: b.apps, now: b.now}
	err = connection.BusObject().CallWithContext(ctx, busName+".GetNameOwner", 0, freedesktopService).Store(&reader.server)
	if err != nil && !isError(err, busName+".Error.NameHasNoOwner") {
		return fmt.Errorf("ask the session bus who shows notifications: %w", err)
	}

	messages := make(chan *dbus.Message, busMessages)
	connection.Eavesdrop(messages)
	connection.SendWithContext(ctx, becomeMonitor(), nil)
	if err := awaitMonitor(ctx, messages); err != nil {
		return err
	}
	ready()
	for {
		message, err := receive(ctx, messages)
		if err != nil {
			return err
		}
		if found, shown := reader.read(message); shown {
			post(found)
		}
	}
}

func (b bus) connect(ctx context.Context) (*dbus.Conn, error) {
	connection, err := b.dial(dbus.WithContext(ctx))
	if err != nil {
		return nil, err
	}
	if err := connection.Auth(nil); err != nil {
		return nil, errors.Join(err, connection.Close())
	}
	if err := connection.Hello(); err != nil {
		return nil, errors.Join(err, connection.Close())
	}
	return connection, nil
}

func becomeMonitor() *dbus.Message {
	return &dbus.Message{
		Type: dbus.TypeMethodCall,
		Headers: map[dbus.HeaderField]dbus.Variant{
			dbus.FieldDestination: dbus.MakeVariant(busName),
			dbus.FieldPath:        dbus.MakeVariant(dbus.ObjectPath("/org/freedesktop/DBus")),
			dbus.FieldInterface:   dbus.MakeVariant(busName + ".Monitoring"),
			dbus.FieldMember:      dbus.MakeVariant("BecomeMonitor"),
			dbus.FieldSignature:   dbus.MakeVariant(dbus.SignatureOf([]string{}, uint32(0))),
		},
		Body: []any{watchedMessages, uint32(0)},
	}
}

func awaitMonitor(ctx context.Context, messages <-chan *dbus.Message) error {
	for {
		message, err := receive(ctx, messages)
		if err != nil {
			return err
		}
		switch message.Type {
		case dbus.TypeMethodReply:
			return nil
		case dbus.TypeError:
			return fmt.Errorf("the session bus does not let this program see notifications: %s", header(message, dbus.FieldErrorName))
		default:
		}
	}
}

func receive(ctx context.Context, messages <-chan *dbus.Message) (*dbus.Message, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case message, open := <-messages:
		if !open {
			return nil, errBusClosed
		}
		return message, nil
	}
}

func isError(err error, name string) bool {
	var failure dbus.Error
	return errors.As(err, &failure) && failure.Name == name
}

func header(message *dbus.Message, field dbus.HeaderField) string {
	value, _ := message.Headers[field].Value().(string)
	return value
}
