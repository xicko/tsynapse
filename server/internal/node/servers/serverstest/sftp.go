package serverstest

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"net"
	"sync"
	"testing"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

const (
	Login    = "ada"
	Password = "made-up-password"
)

type SFTP struct {
	Host        string
	Port        int
	Fingerprint string
	Key         ssh.PublicKey

	mutex     sync.Mutex
	passwords []string
	open      []net.Conn
}

func (s *SFTP) Passwords() []string {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return append([]string{}, s.passwords...)
}

func (s *SFTP) HangUp() int {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	count := len(s.open)
	for _, connection := range s.open {
		_ = connection.Close()
	}
	s.open = nil
	return count
}

func ServeSFTP(t *testing.T, folder string, trusted ...ssh.PublicKey) *SFTP {
	t.Helper()
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(private)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address, isTCP := listener.Addr().(*net.TCPAddr)
	if !isTCP {
		t.Fatal("the server has no port")
	}
	made := &SFTP{Host: "127.0.0.1", Port: address.Port, Fingerprint: ssh.FingerprintSHA256(signer.PublicKey()), Key: signer.PublicKey()}
	settings := &ssh.ServerConfig{
		PasswordCallback: func(who ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
			made.mutex.Lock()
			made.passwords = append(made.passwords, string(password))
			made.mutex.Unlock()
			if who.User() == Login && subtle.ConstantTimeCompare(password, []byte(Password)) == 1 {
				return nil, nil
			}
			return nil, errors.New("another password")
		},
		PublicKeyCallback: func(_ ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			for _, one := range trusted {
				if ssh.FingerprintSHA256(one) == ssh.FingerprintSHA256(key) {
					return nil, nil
				}
			}
			return nil, errors.New("another key")
		},
	}
	settings.AddHostKey(signer)
	var running sync.WaitGroup
	running.Go(func() {
		for {
			connection, err := listener.Accept()
			if err != nil {
				return
			}
			made.mutex.Lock()
			made.open = append(made.open, connection)
			made.mutex.Unlock()
			running.Go(func() { serve(connection, settings, folder) })
		}
	})
	t.Cleanup(func() {
		_ = listener.Close()
		made.HangUp()
		running.Wait()
	})
	return made
}

func serve(raw net.Conn, settings *ssh.ServerConfig, folder string) {
	defer func() { _ = raw.Close() }()
	connection, channels, requests, err := ssh.NewServerConn(raw, settings)
	if err != nil {
		return
	}
	defer func() { _ = connection.Close() }()
	go ssh.DiscardRequests(requests)
	for offered := range channels {
		if offered.ChannelType() != "session" {
			_ = offered.Reject(ssh.UnknownChannelType, "only files")
			continue
		}
		channel, asked, err := offered.Accept()
		if err != nil {
			return
		}
		go func() {
			for request := range asked {
				_ = request.Reply(request.Type == "subsystem", nil)
			}
		}()
		files, err := sftp.NewServer(channel, sftp.WithServerWorkingDirectory(folder))
		if err != nil {
			return
		}
		go func() { _ = files.Serve() }()
	}
}
