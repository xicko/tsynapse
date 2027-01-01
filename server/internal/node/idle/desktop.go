package idle

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/godbus/dbus/v5"

	"github.com/xicko/tsynapse/server/internal/clock"
)

const (
	loginName   = "org.freedesktop.login1"
	loginPath   = dbus.ObjectPath("/org/freedesktop/login1")
	userOf      = loginName + ".Manager.GetUser"
	sessionName = loginName + ".Session"
	properties  = "org.freedesktop.DBus.Properties"
	mutterName  = "org.gnome.Mutter.IdleMonitor"
	mutterPath  = dbus.ObjectPath("/org/gnome/Mutter/IdleMonitor/Core")
	mostUnread  = 10
)

var (
	errNoScreen  = errors.New("this account has no session with a screen")
	errBusClosed = errors.New("the system bus closed the connection")
)

type dial func(ctx context.Context) (*dbus.Conn, error)

type desktop struct {
	user    int64
	system  dial
	session dial
}

type screenSession struct {
	isAway    bool
	isInFront bool
	tellsIdle bool
	restedFor time.Duration
}

func (d desktop) look(ctx context.Context) (State, error) {
	screen, noScreen := d.screen(ctx)
	unused, isMute := d.unused(ctx)
	switch {
	case noScreen == nil && screen.isAway:
		return State{Unused: max(unused, screen.restedFor), IsAway: true}, nil
	case isMute == nil:
		return State{Unused: unused}, nil
	case noScreen == nil && screen.tellsIdle:
		return State{}, nil
	default:
		return State{}, fmt.Errorf("%w: %w", errSilent, errors.Join(noScreen, isMute))
	}
}

func (d desktop) unused(ctx context.Context) (time.Duration, error) {
	connection, err := d.session(ctx)
	if err != nil {
		return 0, fmt.Errorf("reach the session bus: %w", err)
	}
	defer func() { _ = connection.Close() }()
	var milliseconds uint64
	if err := connection.Object(mutterName, mutterPath).CallWithContext(ctx, mutterName+".GetIdletime", dbus.FlagNoAutoStart).Store(&milliseconds); err != nil {
		return 0, fmt.Errorf("ask the desktop: %w", err)
	}
	return time.Duration(min(milliseconds, math.MaxInt64/uint64(time.Millisecond))) * time.Millisecond, nil
}

func (d desktop) screen(ctx context.Context) (screenSession, error) {
	connection, err := d.system(ctx)
	if err != nil {
		return screenSession{}, fmt.Errorf("reach the system bus: %w", err)
	}
	defer func() { _ = connection.Close() }()
	path, err := d.pathOfScreen(ctx, connection)
	if err != nil {
		return screenSession{}, err
	}
	var known map[string]dbus.Variant
	if err := connection.Object(loginName, path).CallWithContext(ctx, properties+".GetAll", 0, sessionName).Store(&known); err != nil {
		return screenSession{}, fmt.Errorf("read the session: %w", err)
	}
	return screenOf(known), nil
}

func (d desktop) inFront(ctx context.Context) (bool, error) {
	screen, err := d.screen(ctx)
	if errors.Is(err, errNoScreen) {
		return false, nil
	}
	return err == nil && screen.isInFront, err
}

func (d desktop) pathOfScreen(ctx context.Context, connection *dbus.Conn) (dbus.ObjectPath, error) {
	if d.user < 0 || d.user > math.MaxUint32 {
		return "", errNoScreen
	}
	var user dbus.ObjectPath
	if err := connection.Object(loginName, loginPath).CallWithContext(ctx, userOf, 0, uint32(d.user)).Store(&user); err != nil {
		return "", fmt.Errorf("find the account: %w", err)
	}
	var found dbus.Variant
	if err := connection.Object(loginName, user).CallWithContext(ctx, properties+".Get", 0, loginName+".User", "Display").Store(&found); err != nil {
		return "", fmt.Errorf("find the session of the account: %w", err)
	}
	var screen struct {
		ID   string
		Path dbus.ObjectPath
	}
	if err := found.Store(&screen); err != nil {
		return "", fmt.Errorf("read the session of the account: %w", err)
	}
	if screen.ID == "" {
		return "", errNoScreen
	}
	return screen.Path, nil
}

func screenOf(known map[string]dbus.Variant) screenSession {
	is := func(name string) bool {
		holds, _ := known[name].Value().(bool)
		return holds
	}
	var seat struct {
		ID   string
		Path dbus.ObjectPath
	}
	hasSeat := known["Seat"].Store(&seat) == nil && seat.ID != ""
	changedAt, _ := known["IdleSinceHint"].Value().(uint64)
	isIdle, isInFront := is("IdleHint"), is("Active") && hasSeat && !is("Remote")
	screen := screenSession{
		isAway:    isIdle || is("LockedHint") || !isInFront,
		isInFront: isInFront,
		tellsIdle: changedAt > 0,
	}
	if isIdle && changedAt > 0 && changedAt <= math.MaxInt64 {
		screen.restedFor = clock.Since(time.UnixMicro(int64(changedAt)))
	}
	return screen
}

func (d desktop) follow(ctx context.Context, began, changed func()) error {
	connection, err := d.system(ctx)
	if err != nil {
		return fmt.Errorf("reach the system bus: %w", err)
	}
	defer func() { _ = connection.Close() }()
	path, err := d.pathOfScreen(ctx, connection)
	if err != nil {
		return err
	}
	signals := make(chan *dbus.Signal, mostUnread)
	connection.Signal(signals)
	if err := connection.AddMatchSignalContext(ctx, dbus.WithMatchObjectPath(path), dbus.WithMatchInterface(properties), dbus.WithMatchMember("PropertiesChanged")); err != nil {
		return fmt.Errorf("follow the session: %w", err)
	}
	began()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case _, isOpen := <-signals:
			if !isOpen {
				return cmp.Or(ctx.Err(), errBusClosed)
			}
			changed()
		}
	}
}
