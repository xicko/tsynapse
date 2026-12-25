package power

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/godbus/dbus/v5"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	loginName       = "org.freedesktop.login1"
	loginPath       = dbus.ObjectPath("/org/freedesktop/login1")
	managerCall     = loginName + ".Manager."
	sessionCall     = loginName + ".Session"
	propertyCall    = "org.freedesktop.DBus.Properties.Get"
	skipsInhibitors = uint64(1 << 4)

	desktopName = "org.gnome.SessionManager"
	desktopPath = dbus.ObjectPath("/org/gnome/SessionManager")
	loggingOut  = uint32(1)

	unknownMethod    = "org.freedesktop.DBus.Error.UnknownMethod"
	invalidArguments = "org.freedesktop.DBus.Error.InvalidArgs"
	closing          = "closing"
)

var loginMethods = map[nodelink.PowerAction]string{
	nodelink.PowerSleep:    "Suspend",
	nodelink.PowerShutDown: "PowerOff",
	nodelink.PowerRestart:  "Reboot",
}

type loginBus struct {
	dial        func(ctx context.Context) (*dbus.Conn, error)
	dialDesktop func(ctx context.Context) (*dbus.Conn, error)
	user        int
}

type listedSession struct {
	ID   string
	User uint32
	Name string
	Seat string
	Path dbus.ObjectPath
}

func (b loginBus) call(ctx context.Context, path dbus.ObjectPath, method string, result any, arguments ...any) error {
	connection, err := b.dial(ctx)
	if err != nil {
		return fmt.Errorf("reach the system bus: %w", err)
	}
	defer func() { _ = connection.Close() }()
	reply := connection.Object(loginName, path).CallWithContext(ctx, method, 0, arguments...)
	if reply.Err != nil || result == nil {
		return reply.Err
	}
	return reply.Store(result)
}

func (b loginBus) Can(ctx context.Context, action nodelink.PowerAction) (string, error) {
	var answer string
	err := b.call(ctx, loginPath, managerCall+"Can"+loginMethods[action], &answer)
	return answer, err
}

func (b loginBus) Inhibitors(ctx context.Context) ([]inhibitor, error) {
	var found []inhibitor
	err := b.call(ctx, loginPath, managerCall+"ListInhibitors", &found)
	return found, err
}

func (b loginBus) Begin(ctx context.Context, action nodelink.PowerAction, force bool) error {
	method := managerCall + loginMethods[action]
	if force {
		err := b.call(ctx, loginPath, method+"WithFlags", nil, skipsInhibitors)
		if !isTooOld(err) {
			return err
		}
	}
	return b.call(ctx, loginPath, method, nil, false)
}

func (b loginBus) DesktopRefuses(ctx context.Context) bool {
	connection, err := b.dialDesktop(ctx)
	if err != nil {
		return false
	}
	defer func() { _ = connection.Close() }()
	var refuses bool
	err = connection.Object(desktopName, desktopPath).CallWithContext(ctx, desktopName+".IsInhibited", dbus.FlagNoAutoStart, loggingOut).Store(&refuses)
	return err == nil && refuses
}

func isTooOld(err error) bool {
	var refusal dbus.Error
	return errors.As(err, &refusal) && slices.Contains([]string{unknownMethod, invalidArguments}, refusal.Name)
}

func (b loginBus) Desktops(ctx context.Context) ([]desktopSession, error) {
	var listed []listedSession
	if err := b.call(ctx, loginPath, managerCall+"ListSessions", &listed); err != nil {
		return nil, err
	}
	var desktops []desktopSession
	for _, session := range listed {
		if int(session.User) != b.user {
			continue
		}
		found := loginSession{bus: b, path: session.Path}
		kind, kindErr := found.text(ctx, "Type")
		state, stateErr := found.text(ctx, "State")
		if kindErr == nil && stateErr == nil && state != closing && slices.Contains([]string{"x11", "wayland", "mir"}, kind) {
			desktops = append(desktops, found)
		}
	}
	return desktops, nil
}

type loginSession struct {
	bus  loginBus
	path dbus.ObjectPath
}

func (s loginSession) property(ctx context.Context, name string) (dbus.Variant, error) {
	var value dbus.Variant
	err := s.bus.call(ctx, s.path, propertyCall, &value, sessionCall, name)
	return value, err
}

func (s loginSession) text(ctx context.Context, name string) (string, error) {
	value, err := s.property(ctx, name)
	text, _ := value.Value().(string)
	return text, err
}

func (s loginSession) Lock(ctx context.Context) error {
	return s.bus.call(ctx, s.path, sessionCall+".Lock", nil)
}

func (s loginSession) IsLocked(ctx context.Context) (bool, error) {
	value, err := s.property(ctx, "LockedHint")
	locked, _ := value.Value().(bool)
	return locked, err
}
