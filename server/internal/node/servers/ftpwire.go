package servers

import (
	"cmp"
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net"
	"net/textproto"
	"regexp"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/jlaffaye/ftp"
)

const (
	ftpPort       = 21
	implicitPort  = 990
	nobody        = "anonymous"
	afterTransfer = 5 * time.Second
)

var asksForEncryption = regexp.MustCompile(`(?i)\b(tls|ssl|encrypt\w*)\b`)

type boundWire struct {
	net.Conn

	letGo func() bool
}

func (b boundWire) Close() error {
	b.letGo()
	return b.Conn.Close()
}

type ftpWires struct {
	server  Server
	address string
	life    context.Context
}

func newWires(life context.Context, server Server) ftpWires {
	return ftpWires{server: server, address: net.JoinHostPort(server.Host, strconv.Itoa(cmp.Or(server.Port, ftpPort))), life: life}
}

func (w ftpWires) isImplicit() bool {
	return w.server.IsEncrypted && w.server.Port == implicitPort
}

type sessionOfControl struct{ tls.ClientSessionCache }

func (sessionOfControl) Put(string, *tls.ClientSessionState) {}

func (w ftpWires) dialer(control *tls.Config) func(network, address string) (net.Conn, error) {
	var hasControl atomic.Bool
	data := control.Clone()
	if data != nil {
		data.ClientSessionCache = sessionOfControl{control.ClientSessionCache}
	}
	return func(network, address string) (net.Conn, error) {
		raw, err := (&net.Dialer{Timeout: connectPatience}).DialContext(w.life, network, address)
		if err != nil {
			return nil, ErrUnreachable
		}
		wire := boundWire{Conn: raw, letGo: context.AfterFunc(w.life, func() { _ = raw.Close() })}
		isControl := hasControl.CompareAndSwap(false, true)
		switch {
		case control != nil && !isControl:
			return tls.Client(wire, data), nil
		case isControl && w.isImplicit():
			return tls.Client(wire, control), nil
		default:
			return wire, nil
		}
	}
}

func (w ftpWires) connect(isListedWhole bool) (*ftp.ServerConn, error) {
	var settings *tls.Config
	if w.server.IsEncrypted {
		settings = certificatesFor(w.server)
	}
	ways := []ftp.DialOption{ftp.DialWithDialFunc(w.dialer(settings)), ftp.DialWithForceListHidden(isListedWhole), ftp.DialWithShutTimeout(afterTransfer)}
	switch {
	case w.isImplicit():
		ways = append(ways, ftp.DialWithTLS(settings))
	case w.server.IsEncrypted:
		ways = append(ways, ftp.DialWithExplicitTLS(settings))
	}
	made, err := ftp.Dial(w.address, ways...)
	if err != nil {
		return nil, w.refusal(err, false)
	}
	login, password := w.server.Login, w.server.Password
	if login == "" {
		login, password = nobody, nobody
	}
	if err := made.Login(login, password); err != nil {
		_ = made.Quit()
		return nil, w.refusal(err, true)
	}
	return made, nil
}

func isBroken(err error) bool {
	if _, isTold := errors.AsType[*textproto.Error](err); isTold {
		return false
	}
	_, isOfTheNetwork := errors.AsType[net.Error](err)
	return isOfTheNetwork || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, net.ErrClosed) || errors.Is(err, ErrUnreachable)
}

func (w ftpWires) refusal(err error, isLogin bool) error {
	if key, isKey := errors.AsType[*KeyError](certificateProblem(err)); isKey {
		return key
	}
	told, _ := errors.AsType[*textproto.Error](err)
	_, isOther := errors.AsType[textproto.ProtocolError](err)
	_, isPlain := errors.AsType[tls.RecordHeaderError](err)
	switch {
	case isOther:
		return ErrNoFiles
	case isPlain:
		return ErrNotEncrypted
	case isBroken(err), told != nil && told.Code == ftp.StatusNotAvailable:
		return ErrUnreachable
	case !w.server.IsEncrypted && asksForEncryption.MatchString(err.Error()):
		return ErrOnlyEncrypted
	case w.server.IsEncrypted && (!isLogin || told != nil && told.Code >= ftp.StatusBadCommand && told.Code < ftp.StatusNotLoggedIn):
		return ErrNotEncrypted
	case isLogin:
		return ErrLogin
	default:
		return ErrUnreachable
	}
}
