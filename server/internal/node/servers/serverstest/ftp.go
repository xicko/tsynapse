package serverstest

import (
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	ftpserver "github.com/fclairamb/ftpserverlib"
	"github.com/spf13/afero"
)

type FTP struct {
	Host        string
	Port        int
	Fingerprint string

	folder    string
	settings  ftpserver.Settings
	keys      *tls.Config
	passwords atomic.Int64
	clients   atomic.Int64
	untilLost atomic.Int64
}

func (f *FTP) Passwords() int64 { return f.passwords.Load() }

func (f *FTP) Clients() int64 { return f.clients.Load() }

func (f *FTP) GetSettings() (*ftpserver.Settings, error) { return &f.settings, nil }

func (f *FTP) ClientConnected(ftpserver.ClientContext) (string, error) {
	f.clients.Add(1)
	return "files", nil
}

func (f *FTP) ClientDisconnected(ftpserver.ClientContext) { f.clients.Add(-1) }

func (f *FTP) AuthUser(_ ftpserver.ClientContext, login, password string) (ftpserver.ClientDriver, error) {
	f.passwords.Add(1)
	if login != Login || subtle.ConstantTimeCompare([]byte(password), []byte(Password)) != 1 {
		return nil, errors.New("another password")
	}
	return afero.NewBasePathFs(afero.NewOsFs(), f.folder), nil
}

func (f *FTP) GetTLSConfig() (*tls.Config, error) {
	if f.keys == nil {
		return nil, errors.New("no key")
	}
	return f.keys, nil
}

func ServeFTP(t *testing.T, folder string, isEncrypted, isOld bool) *FTP {
	t.Helper()
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address, _ := listener.Addr().(*net.TCPAddr)
	made := &FTP{Host: "127.0.0.1", Port: address.Port, folder: folder, settings: ftpserver.Settings{Listener: listener, DisableMLSD: isOld, DisableMLST: isOld}}
	if isEncrypted {
		lender := httptest.NewTLSServer(http.NotFoundHandler())
		defer lender.Close()
		made.keys = &tls.Config{Certificates: lender.TLS.Certificates, MinVersion: tls.VersionTLS12}
		made.Fingerprint = strings.ReplaceAll(fmt.Sprintf("% X", sha256.Sum256(lender.Certificate().Raw)), " ", ":")
		made.settings.TLSRequired = ftpserver.MandatoryEncryption
		made.settings.TLSSessionReuse = ftpserver.TLSSessionReuseRequired
	}
	running := ftpserver.NewFtpServer(made)
	if err := running.Listen(); err != nil {
		t.Fatal(err)
	}
	served := make(chan struct{})
	go func() {
		defer close(served)
		_ = running.Serve()
	}()
	t.Cleanup(func() {
		_ = running.Stop()
		<-served
	})
	return made
}
