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
	askForDetails = "PROPFIND"
	mayBeRepeated = "X-Idempotency-Key"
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
	asked := request.Clone(o.life)
	asked.Header.Del(gowebdav.XInhibitRedirect)
	if asked.Method == askForDetails {
		asked.Header[mayBeRepeated] = nil
	}
	answer, err := o.RoundTripper.RoundTrip(asked)
	if err != nil && asked.Method == http.MethodDelete {
		return &http.Response{StatusCode: http.StatusBadGateway, Body: http.NoBody, Request: request}, nil
	}
	if err == nil && (asked.Method == moveToName || asked.Method == http.MethodDelete) {
		asOneAnswer(answer)
	}
	return answer, err
}

func connectWebDAV(ctx context.Context, server Server) (Session, error) {
	scheme, port := "http", plainPort
	if server.IsEncrypted {
		scheme, port = encryptedWeb, encryptedPort
	}
	host := net.JoinHostPort(server.Host, strconv.Itoa(cmp.Or(server.Port, port)))
	life, end := context.WithCancel(context.WithoutCancel(ctx))
	wires := &http.Transport{TLSClientConfig: certificatesFor(server), ForceAttemptHTTP2: true, IdleConnTimeout: webIdle}
	made := &webdavSession{
		wires:  wires,
		client: gowebdav.NewAuthClient((&url.URL{Scheme: scheme, Host: host}).String(), webLogin(server)),
		root:   path.Join("/", server.Folder), life: life, end: end,
	}
	made.client.SetTransport(onlyThere{RoundTripper: wires, scheme: scheme, host: host, life: life})
	made.client.SetHeader(gowebdav.XInhibitRedirect, "1")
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
		if refusal := webdavRefusal(told.Status); refusal != nil {
			return refusal
		}
		switch told.Status {
		case http.StatusUnauthorized:
			return ErrLogin
		case http.StatusLocked:
			return ErrInUse
		case http.StatusForbidden, http.StatusFailedDependency:
			return fs.ErrPermission
		case http.StatusPreconditionFailed:
			return fs.ErrExist
		case http.StatusNotFound, http.StatusGone, http.StatusConflict:
			return fs.ErrNotExist
		case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
			return ErrUnreachable
		case http.StatusMethodNotAllowed, http.StatusNotImplemented, http.StatusOK:
			return ErrNoFiles
		default:
			if told.Status >= http.StatusMultipleChoices && told.Status < http.StatusBadRequest {
				return ErrElsewhere
			}
			return err
		}
	}
	for _, known := range []error{ErrElsewhere, ErrLogin, ErrUnreachable} {
		if errors.Is(err, known) {
			return known
		}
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
	err = webdavProblem(err)
	if errors.Is(err, ErrElsewhere) {
		details, err = w.client.Stat(gowebdav.FixSlash(full))
		err = webdavProblem(err)
	}
	if err != nil {
		return nil, err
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
