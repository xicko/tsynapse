package notifications

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/godbus/dbus/v5"
)

const (
	busTimeout = 10 * time.Second

	busName            = "org.freedesktop.DBus"
	freedesktopService = "org.freedesktop.Notifications"
	gtkService         = "org.gtk.Notifications"

	errNoOwner = busRefusalError(busName + ".Error.NameHasNoOwner")
)

var (
	services = []string{freedesktopService, gtkService}

	errBusSilent = errors.New("the session bus does not answer")
)

type bus struct {
	dial func(ctx context.Context) (net.Conn, error)
	apps appNames
	now  func() time.Time

	patience time.Duration
}

func (b bus) watch(ctx context.Context, ready func(), post func(posted)) error {
	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	patience := time.AfterFunc(b.patience, func() { stop(errBusSilent) })
	defer patience.Stop()
	err := b.connect(ctx, func() { patience.Stop(); ready() }, post)
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	return err
}

func (b bus) connect(ctx context.Context, ready func(), post func(posted)) error {
	socket, err := b.dial(ctx)
	if err != nil {
		return fmt.Errorf("reach the session bus: %w", err)
	}
	defer func() { _ = socket.Close() }()
	defer context.AfterFunc(ctx, func() { _ = socket.Close() })()

	connection := newBusConnection(socket)
	reader := &busReader{owners: map[string]string{}, apps: b.apps, now: b.now}
	if err := becomeMonitor(connection, reader); err != nil {
		return err
	}
	ready()
	for {
		message, err := connection.receive()
		if err != nil {
			return err
		}
		if found, shown := reader.read(message); shown {
			post(found)
		}
	}
}

func becomeMonitor(connection *busConnection, reader *busReader) error {
	if err := connection.logIn(); err != nil {
		return fmt.Errorf("log in to the session bus: %w", err)
	}
	if _, err := connection.ask(reader.follow, busName, "Hello"); err != nil {
		return fmt.Errorf("greet the session bus: %w", err)
	}
	watched := []string{
		"type='method_call',interface='" + freedesktopService + "',member='Notify'",
		"type='method_call',interface='" + gtkService + "',member='AddNotification'",
	}
	for _, service := range services {
		changes := ownerChanges(service)
		watched = append(watched, changes)
		if _, err := connection.ask(reader.follow, busName, "AddMatch", changes); err != nil {
			return fmt.Errorf("ask the session bus to say who shows notifications: %w", err)
		}
		owner, err := ownerOf(connection, reader, service)
		if err != nil {
			return fmt.Errorf("ask the session bus who shows notifications: %w", err)
		}
		reader.owners[service] = owner
	}
	_, err := connection.ask(reader.follow, busName+".Monitoring", "BecomeMonitor", watched, uint32(0))
	if refusal, ok := errors.AsType[busRefusalError](err); ok {
		return fmt.Errorf("the session bus does not let this program see notifications: %w", refusal)
	}
	return err
}

func ownerOf(connection *busConnection, reader *busReader, service string) (string, error) {
	var owner string
	reply, err := connection.ask(reader.follow, busName, "GetNameOwner", service)
	if errors.Is(err, errNoOwner) {
		return owner, nil
	}
	if err != nil {
		return owner, err
	}
	return owner, dbus.Store(reply.Body, &owner)
}

func ownerChanges(service string) string {
	return "type='signal',sender='" + busName + "',interface='" + busName + "',member='NameOwnerChanged',arg0='" + service + "'"
}
