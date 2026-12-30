package servers

import (
	"cmp"
	"context"
	"errors"
	"io"
	"io/fs"
	"net"
	"os"
	"regexp"
	"strconv"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

const sshPort = 22

var windowsRoot = regexp.MustCompile(`^/?[A-Za-z]:`)

type sftpSession struct {
	*sftp.Client

	connection *ssh.Client
	root       string
	keyType    string
}

func connectSFTP(ctx context.Context, server Server) (Session, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	address := net.JoinHostPort(server.Host, strconv.Itoa(cmp.Or(server.Port, sshPort)))
	raw, err := (&net.Dialer{}).DialContext(ctx, "tcp", address)
	if err != nil {
		return nil, ErrUnreachable
	}
	interrupted := context.AfterFunc(ctx, func() { _ = raw.Close() })
	made, err := shakeHands(raw, server, address, home)
	if err != nil {
		return nil, errors.Join(err, raw.Close())
	}
	if !interrupted() {
		return nil, errors.Join(ErrUnreachable, made.Close())
	}
	return made, nil
}

func shakeHands(raw net.Conn, server Server, address, home string) (*sftpSession, error) {
	key := newHostKey(server, address, home)
	ways, done := waysIn(server, home)
	defer done()
	connection, channels, requests, err := ssh.NewClientConn(raw, address, &ssh.ClientConfig{
		User: loginOf(server), Auth: ways, HostKeyCallback: key.check, HostKeyAlgorithms: key.algorithms(),
	})
	var broken net.Error
	switch {
	case err == nil:
	case key.problem != nil:
		return nil, key.problem
	case !key.isAccepted, errors.As(err, &broken), errors.Is(err, net.ErrClosed), errors.Is(err, io.EOF):
		return nil, ErrUnreachable
	default:
		return nil, ErrLogin
	}
	client := ssh.NewClient(connection, channels, requests)
	files, err := sftp.NewClient(client)
	if err != nil {
		return nil, ErrNoFiles
	}
	root, err := files.RealPath(cmp.Or(server.Folder, "."))
	if err != nil {
		return nil, asProblem(err)
	}
	return &sftpSession{Client: files, connection: client, root: root, keyType: key.keyType}, nil
}

func asProblem(err error) error {
	switch {
	case errors.Is(err, sftp.ErrSSHFxConnectionLost), errors.Is(err, net.ErrClosed):
		return ErrUnreachable
	default:
		return err
	}
}

func (s *sftpSession) Root() string { return s.root }

func (s *sftpSession) KeyType() string { return s.keyType }

func (s *sftpSession) System() System {
	if windowsRoot.MatchString(s.root) {
		return Windows
	}
	return Unix
}

func (s *sftpSession) List(ctx context.Context, folder string) ([]fs.FileInfo, error) {
	found, err := s.ReadDirContext(ctx, folder)
	return found, asProblem(err)
}

func (s *sftpSession) Look(path string) (fs.FileInfo, error) {
	details, err := s.Lstat(path)
	return details, asProblem(err)
}

func (s *sftpSession) Follow(path string) (fs.FileInfo, error) {
	details, err := s.Stat(path)
	return details, asProblem(err)
}

func (s *sftpSession) Target(link string) (string, error) {
	target, err := s.ReadLink(link)
	return target, asProblem(err)
}

func (s *sftpSession) Open(path string) (File, error) {
	file, err := s.Client.Open(path)
	if err != nil {
		return nil, asProblem(err)
	}
	return opened{file}, nil
}

func (s *sftpSession) Wait() {
	_ = s.connection.Wait()
}

func (s *sftpSession) Close() error {
	return s.connection.Close()
}
