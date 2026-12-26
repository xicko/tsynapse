package logins

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/netip"
	"time"

	"github.com/godbus/dbus/v5"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	loginName    = "org.freedesktop.login1"
	loginPath    = dbus.ObjectPath("/org/freedesktop/login1")
	managerName  = loginName + ".Manager"
	sessionName  = loginName + ".Session"
	allOf        = "org.freedesktop.DBus.Properties.GetAll"
	sessionBegan = "SessionNew"

	sshService      = "sshd"
	mostUnread      = 100
	questionTimeout = 5 * time.Second
)

var errBusClosed = errors.New("the system bus closed the connection")

type logind struct {
	dial   func(ctx context.Context) (*dbus.Conn, error)
	newest time.Time
}

type listedSession struct {
	ID   string
	User uint32
	Name string
	Seat string
	Path dbus.ObjectPath
}

func (l *logind) watch(ctx context.Context, tell func(nodelink.Login)) error {
	connection, err := l.dial(ctx)
	if err != nil {
		return fmt.Errorf("reach the system bus: %w", err)
	}
	defer func() { _ = connection.Close() }()
	began := make(chan *dbus.Signal, mostUnread)
	connection.Signal(began)
	if err := connection.AddMatchSignalContext(ctx, dbus.WithMatchObjectPath(loginPath), dbus.WithMatchInterface(managerName), dbus.WithMatchMember(sessionBegan)); err != nil {
		return fmt.Errorf("follow the logins: %w", err)
	}
	var open []listedSession
	if err := connection.Object(loginName, loginPath).CallWithContext(ctx, managerName+".ListSessions", 0).Store(&open); err != nil {
		return fmt.Errorf("list the sessions: %w", err)
	}
	since := l.newest
	for _, session := range open {
		l.look(ctx, connection, session.Path, since, tell)
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case signal, isOpen := <-began:
			if !isOpen {
				return errBusClosed
			}
			if path, isSession := sessionIn(signal); isSession {
				l.look(ctx, connection, path, since, tell)
			}
		}
	}
}

func sessionIn(signal *dbus.Signal) (dbus.ObjectPath, bool) {
	if signal.Name != managerName+"."+sessionBegan || len(signal.Body) < 2 {
		return "", false
	}
	path, isPath := signal.Body[1].(dbus.ObjectPath)
	return path, isPath
}

func (l *logind) look(ctx context.Context, connection *dbus.Conn, path dbus.ObjectPath, since time.Time, tell func(nodelink.Login)) {
	ctx, cancel := context.WithTimeout(ctx, questionTimeout)
	defer cancel()
	var known map[string]dbus.Variant
	if err := connection.Object(loginName, path).CallWithContext(ctx, allOf, 0, sessionName).Store(&known); err != nil {
		return
	}
	login, isRemote := loginOf(known)
	if !isRemote || !login.At.After(since) {
		return
	}
	if login.At.After(l.newest) {
		l.newest = login.At
	}
	tell(login)
}

func loginOf(session map[string]dbus.Variant) (nodelink.Login, bool) {
	isRemote, _ := session["Remote"].Value().(bool)
	host, _ := session["RemoteHost"].Value().(string)
	service, _ := session["Service"].Value().(string)
	began, _ := session["Timestamp"].Value().(uint64)
	if !isRemote || began == 0 || began > math.MaxInt64 {
		return nodelink.Login{}, false
	}
	login := nodelink.Login{Service: nodelink.LoginRemote, At: time.UnixMicro(int64(began)).UTC()}
	if service == sshService {
		login.Service = nodelink.LoginSSH
	}
	if address, err := netip.ParseAddr(host); err == nil {
		login.Address = address.Unmap().WithZone("")
	}
	return login, true
}
