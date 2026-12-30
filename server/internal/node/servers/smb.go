package servers

import (
	"bytes"
	"cmp"
	"context"
	"encoding/binary"
	"errors"
	"io/fs"
	"net"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/cloudsoda/go-smb2"
)

const (
	smbPort  = 445
	smbGuest = "guest"

	longestLogin    = 64 << 10
	smbSizeBytes    = 4
	smbStatusAt     = 8
	smbCommandAt    = 12
	smbFlagsAt      = 66
	smbLoginCommand = 1
	smbNobody       = 3

	statusBadShare       = 0xC00000CC
	statusShareGone      = 0xC00000C9
	statusSessionGone    = 0xC0000203
	statusSessionExpired = 0xC000035C
)

type smbSession struct {
	session    *smb2.Session
	connection *watched
	root       string

	mutex  sync.Mutex
	shares map[string]*smb2.Share
}

type watched struct {
	net.Conn

	once  sync.Once
	ended chan struct{}

	mutex     sync.Mutex
	login     []byte
	hasLogged bool
}

func (w *watched) Read(into []byte) (int, error) {
	read, err := w.Conn.Read(into)
	w.mutex.Lock()
	if !w.hasLogged && len(w.login)+read <= longestLogin {
		w.login = append(w.login, into[:read]...)
	}
	w.mutex.Unlock()
	if err != nil {
		w.end()
	}
	return read, err
}

func (w *watched) Close() error {
	defer w.end()
	return w.Conn.Close()
}

func (w *watched) isLoggedIn() bool {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	left, isPerson := w.login, false
	w.login, w.hasLogged = nil, true
	for len(left) >= smbSizeBytes {
		size := int(binary.BigEndian.Uint32(left) & 0xFFFFFF)
		left = left[smbSizeBytes:]
		if size > len(left) {
			break
		}
		packet := left[:size]
		left = left[size:]
		if len(packet) < smbFlagsAt+2 || !bytes.HasPrefix(packet, []byte("\xfeSMB")) || binary.LittleEndian.Uint16(packet[smbCommandAt:]) != smbLoginCommand {
			continue
		}
		isPerson = binary.LittleEndian.Uint32(packet[smbStatusAt:]) == 0 && binary.LittleEndian.Uint16(packet[smbFlagsAt:])&smbNobody == 0
	}
	return isPerson
}

func (w *watched) end() {
	w.once.Do(func() { close(w.ended) })
}

func connectSMB(ctx context.Context, server Server) (Session, error) {
	address := net.JoinHostPort(server.Host, strconv.Itoa(cmp.Or(server.Port, smbPort)))
	raw, err := (&net.Dialer{}).DialContext(ctx, "tcp", address)
	if err != nil {
		return nil, ErrUnreachable
	}
	connection := &watched{Conn: raw, ended: make(chan struct{})}
	interrupted := context.AfterFunc(ctx, func() { _ = connection.Close() })
	domain, login, hasDomain := strings.Cut(server.Login, `\`)
	if !hasDomain {
		domain, login = "", server.Login
	}
	dialer := &smb2.Dialer{
		Negotiator: smb2.Negotiator{RequireMessageSigning: login != ""},
		Initiator:  &smb2.NTLMInitiator{User: cmp.Or(login, smbGuest), Password: server.Password, Domain: domain},
	}
	session, err := dialer.DialConn(ctx, connection, server.Host)
	if err != nil {
		return nil, errors.Join(smbLoginProblem(err), connection.Close())
	}
	if isPerson := connection.isLoggedIn(); login != "" && !isPerson {
		return nil, errors.Join(ErrLogin, connection.Close())
	}
	if !interrupted() {
		return nil, errors.Join(ErrUnreachable, connection.Close())
	}
	folder := strings.ReplaceAll(server.Folder, `\`, "/")
	return &smbSession{session: session, connection: connection, root: path.Join("/", folder), shares: map[string]*smb2.Share{}}, nil
}

func smbLoginProblem(err error) error {
	if _, isRefusal := errors.AsType[*smb2.ResponseError](err); isRefusal || errors.Is(err, fs.ErrPermission) {
		return ErrLogin
	}
	if wrong, isWrong := errors.AsType[*smb2.InvalidResponseError](err); isWrong {
		if strings.Contains(wrong.Message, "account doesn't support signing") {
			return ErrLogin
		}
		return ErrNoFiles
	}
	return ErrUnreachable
}

func (s *smbSession) problem(err error) error {
	if err == nil {
		return nil
	}
	if _, isBroken := errors.AsType[*smb2.TransportError](err); isBroken || errors.Is(err, net.ErrClosed) {
		return ErrUnreachable
	}
	told, isTold := errors.AsType[*smb2.ResponseError](err)
	if !isTold {
		return err
	}
	switch told.Code {
	case statusFull, statusQuota:
		return ErrFull
	case statusInUse:
		return ErrInUse
	case statusBadShare:
		return fs.ErrNotExist
	case statusShareGone, statusSessionGone, statusSessionExpired:
		return errors.Join(ErrUnreachable, s.Close())
	default:
		return err
	}
}

func (s *smbSession) at(full string) (share *smb2.Share, inside string, err error) {
	name, inside, _ := strings.Cut(strings.TrimPrefix(full, "/"), "/")
	if strings.ContainsAny(name, `:\`) {
		return nil, "", fs.ErrNotExist
	}
	s.mutex.Lock()
	known := s.shares[strings.ToLower(name)]
	s.mutex.Unlock()
	if known != nil {
		return known, inside, nil
	}
	share, err = s.session.Mount(name)
	if err != nil {
		return nil, "", s.problem(err)
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.shares[strings.ToLower(name)] = share
	return share, inside, nil
}

type shelf struct{ name string }

func (s shelf) Name() string     { return s.name }
func (shelf) Size() int64        { return 0 }
func (shelf) Mode() fs.FileMode  { return fs.ModeDir | 0o777 }
func (shelf) ModTime() time.Time { return time.Time{} }
func (shelf) IsDir() bool        { return true }
func (shelf) Sys() any           { return nil }

func (s *smbSession) Root() string { return s.root }

func (s *smbSession) KeyType() string { return "" }

func (s *smbSession) System() System { return Windows }

func (s *smbSession) List(ctx context.Context, folder string) ([]fs.FileInfo, error) {
	if folder == "/" {
		return s.listShares(ctx)
	}
	share, inside, err := s.at(folder)
	if err != nil {
		return nil, err
	}
	found, err := share.WithContext(ctx).ReadDir(inside)
	return found, s.problem(err)
}

func (s *smbSession) listShares(ctx context.Context) ([]fs.FileInfo, error) {
	all, err := s.session.WithContext(ctx).ListShares()
	if err != nil {
		return nil, s.problem(err)
	}
	all = slices.DeleteFunc(all, func(one smb2.ShareInfo) bool {
		return one.Type() != smb2.ShareTypeDiskTree || one.IsSpecial() || strings.HasSuffix(one.Name, "$")
	})
	found := make([]fs.FileInfo, len(all))
	for index, one := range all {
		found[index] = shelf{name: one.Name}
	}
	return found, nil
}

func (s *smbSession) details(full string, look func(share *smb2.Share, inside string) (fs.FileInfo, error)) (fs.FileInfo, error) {
	if full == "/" {
		return shelf{name: "/"}, nil
	}
	share, inside, err := s.at(full)
	if err != nil {
		return nil, err
	}
	if inside == "" {
		return shelf{name: path.Base(full)}, nil
	}
	details, err := look(share, inside)
	return details, s.problem(err)
}

func (s *smbSession) Look(full string) (fs.FileInfo, error) {
	return s.details(full, func(share *smb2.Share, inside string) (fs.FileInfo, error) { return share.Lstat(inside) })
}

func (s *smbSession) Follow(full string) (fs.FileInfo, error) {
	return s.details(full, func(share *smb2.Share, inside string) (fs.FileInfo, error) { return share.Stat(inside) })
}

func (s *smbSession) Target(link string) (string, error) {
	share, inside, err := s.at(link)
	if err != nil {
		return "", err
	}
	target, err := share.Readlink(inside)
	return target, s.problem(err)
}

func (s *smbSession) Open(full string) (File, error) {
	share, inside, err := s.at(full)
	if err != nil {
		return nil, err
	}
	file, err := share.Open(inside)
	if err != nil {
		return nil, s.problem(err)
	}
	return opened{file}, nil
}

func (s *smbSession) Wait() {
	<-s.connection.ended
}

func (s *smbSession) Close() error {
	return s.connection.Close()
}
