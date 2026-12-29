package servers

import (
	"cmp"
	"context"
	"errors"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/studio-b12/gowebdav"
)

const (
	plainPort     = 80
	encryptedPort = 443
	encryptedWeb  = "https"
	webIdle       = time.Minute
)

type webdavSession struct {
	client *gowebdav.Client
	wires  *http.Transport
	root   string
	life   context.Context
	end    context.CancelFunc
}

type onlyThere struct {
	http.RoundTripper

	scheme string
	host   string
	life   context.Context
}

func (o onlyThere) RoundTrip(request *http.Request) (*http.Response, error) {
	if request.URL.Scheme != o.scheme || request.URL.Host != o.host {
		if request.Body != nil {
			_ = request.Body.Close()
		}
		return nil, ErrElsewhere
	}
	return o.RoundTripper.RoundTrip(request.WithContext(o.life))
}

func connectWebDAV(ctx context.Context, server Server) (Session, error) {
	scheme, port := "http", plainPort
	if server.IsEncrypted {
		scheme, port = encryptedWeb, encryptedPort
	}
	host := net.JoinHostPort(server.Host, strconv.Itoa(cmp.Or(server.Port, port)))
	login := gowebdav.NewEmptyAuth()
	if server.Login != "" {
		login = gowebdav.NewAutoAuth(server.Login, server.Password)
	}
	life, end := context.WithCancel(context.WithoutCancel(ctx))
	wires := &http.Transport{TLSClientConfig: certificatesFor(server), ForceAttemptHTTP2: true, IdleConnTimeout: webIdle}
	made := &webdavSession{
		wires:  wires,
		client: gowebdav.NewAuthClient((&url.URL{Scheme: scheme, Host: host}).String(), login),
		root:   path.Join("/", server.Folder), life: life, end: end,
	}
	made.client.SetTransport(onlyThere{RoundTripper: wires, scheme: scheme, host: host, life: life})
	interrupted := context.AfterFunc(ctx, end)
	_, err := made.Look(made.root)
	if !interrupted() {
		err = ErrUnreachable
	}
	if err != nil {
		return nil, errors.Join(err, made.Close())
	}
	return made, nil
}

func webdavProblem(err error) error {
	if err == nil {
		return nil
	}
	if told, isTold := errors.AsType[gowebdav.StatusError](err); isTold {
		switch told.Status {
		case http.StatusUnauthorized:
			return ErrLogin
		case http.StatusForbidden:
			return fs.ErrPermission
		case http.StatusNotFound, http.StatusGone, http.StatusConflict:
			return fs.ErrNotExist
		case http.StatusMethodNotAllowed, http.StatusNotImplemented, http.StatusOK:
			return ErrNoFiles
		default:
			return err
		}
	}
	if errors.Is(err, ErrElsewhere) {
		return ErrElsewhere
	}
	err = certificateProblem(err)
	if key, isKey := errors.AsType[*KeyError](err); isKey {
		return key
	}
	if _, isBroken := errors.AsType[*url.Error](err); isBroken {
		return ErrUnreachable
	}
	return err
}

type named struct {
	fs.FileInfo

	name string
}

func (n named) Name() string { return n.name }

func (w *webdavSession) Root() string { return w.root }

func (w *webdavSession) KeyType() string { return "" }

func (w *webdavSession) System() System { return AnySystem }

func (w *webdavSession) List(_ context.Context, folder string) ([]fs.FileInfo, error) {
	all, err := w.client.ReadDir(folder)
	if err != nil {
		return nil, webdavProblem(err)
	}
	found := all[:0]
	for _, one := range all {
		if name := one.Name(); name != "" && name != "." && name != ".." && !strings.Contains(name, "/") {
			found = append(found, one)
		}
	}
	return found, nil
}

func (w *webdavSession) Look(full string) (fs.FileInfo, error) {
	details, err := w.client.Stat(full)
	if err != nil {
		return nil, webdavProblem(err)
	}
	if file, isFile := details.(*gowebdav.File); !isFile || file == nil {
		return nil, fs.ErrNotExist
	}
	return named{FileInfo: details, name: path.Base(full)}, nil
}

func (w *webdavSession) Follow(full string) (fs.FileInfo, error) { return w.Look(full) }

func (w *webdavSession) Target(string) (string, error) { return "", os.ErrInvalid }

type webdavFile struct {
	*webdavSession

	full string
}

func (w *webdavSession) Open(full string) (File, error) {
	return webdavFile{webdavSession: w, full: full}, nil
}

func (f webdavFile) Stat() (fs.FileInfo, error) { return f.Look(f.full) }

func (f webdavFile) Part(offset, length int64) (io.ReadCloser, error) {
	if length <= 0 {
		return http.NoBody, nil
	}
	content, err := f.client.ReadStreamRange(f.full, offset, length)
	return content, webdavProblem(err)
}

func (webdavFile) Close() error { return nil }

func (w *webdavSession) Wait() { <-w.life.Done() }

func (w *webdavSession) Close() error {
	w.end()
	w.wires.CloseIdleConnections()
	return nil
}
