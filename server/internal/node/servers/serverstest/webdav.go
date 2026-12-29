package serverstest

import (
	"crypto/sha256"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"golang.org/x/net/webdav"
)

const WebFolder = "/cloud/~ada"

type WebDAV struct {
	Host        string
	Port        int
	Fingerprint string

	logins    atomic.Int64
	elsewhere atomic.Pointer[string]
}

func (w *WebDAV) Logins() int64 { return w.logins.Load() }

func (w *WebDAV) SendTo(address string) { w.elsewhere.Store(&address) }

func ServeWebDAV(t *testing.T, folder string, isEncrypted bool) *WebDAV {
	t.Helper()
	made := &WebDAV{}
	files := &webdav.Handler{Prefix: WebFolder, FileSystem: webdav.Dir(folder), LockSystem: webdav.NewMemLS()}
	running := httptest.NewUnstartedServer(http.HandlerFunc(func(answer http.ResponseWriter, request *http.Request) {
		login, password, isTold := request.BasicAuth()
		if isTold {
			made.logins.Add(1)
		}
		if address := made.elsewhere.Load(); address != nil {
			http.Redirect(answer, request, *address, http.StatusTemporaryRedirect)
			return
		}
		if login != Login || password != Password {
			answer.Header().Set("WWW-Authenticate", `Basic realm="files"`)
			answer.WriteHeader(http.StatusUnauthorized)
			return
		}
		inside, isThere := strings.CutPrefix(request.URL.Path, WebFolder)
		if !isThere {
			answer.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		if details, err := webdav.Dir(folder).Stat(request.Context(), "/"+inside); err == nil && details.IsDir() && !strings.HasSuffix(inside, "/") {
			answer.Header().Set("Location", request.URL.EscapedPath()+"/")
			answer.WriteHeader(http.StatusMovedPermanently)
			return
		}
		files.ServeHTTP(answer, request)
	}))
	if isEncrypted {
		running.StartTLS()
		made.Fingerprint = strings.ReplaceAll(fmt.Sprintf("% X", sha256.Sum256(running.Certificate().Raw)), " ", ":")
	} else {
		running.Start()
	}
	t.Cleanup(running.Close)
	address, _ := running.Listener.Addr().(*net.TCPAddr)
	made.Host, made.Port = address.IP.String(), address.Port
	return made
}
