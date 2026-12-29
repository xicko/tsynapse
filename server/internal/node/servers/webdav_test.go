package servers

import (
	"errors"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/servers/serverstest"
)

func webAt(shown *serverstest.WebDAV) Server {
	return Server{ID: "one", Kind: WebDAV, Host: shown.Host, Port: shown.Port, Login: serverstest.Login, Password: serverstest.Password, IsEncrypted: shown.Fingerprint != "", Fingerprint: shown.Fingerprint}
}

func TestNoPasswordGoesToACertificateThatNobodyTrusts(t *testing.T) {
	t.Parallel()
	shown := serverstest.ServeWebDAV(t, t.TempDir(), true)
	for name, trusted := range map[string]string{"unknown": "", "changed": "AA:BB"} {
		server := webAt(shown)
		server.Fingerprint = trusted
		_, err := Connect(t.Context(), server)
		var key *KeyError
		if !errors.As(err, &key) || key.Fingerprint != shown.Fingerprint || key.IsChanged != (trusted != "") {
			t.Errorf("%s: the answer is %v", name, err)
		}
	}
	if count := shown.Logins(); count != 0 {
		t.Errorf("the server got %d passwords", count)
	}
	session, err := Connect(t.Context(), webAt(shown))
	if err != nil {
		t.Fatalf("a trusted server is refused: %v", err)
	}
	if err := session.Close(); err != nil {
		t.Error(err)
	}
}

func TestAWebDAVServerSendsNobodyToAnotherAddress(t *testing.T) {
	t.Parallel()
	shown, other := serverstest.ServeWebDAV(t, t.TempDir(), false), serverstest.ServeWebDAV(t, t.TempDir(), false)
	session, err := Connect(t.Context(), webAt(shown))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	shown.SendTo("http://" + net.JoinHostPort(other.Host, strconv.Itoa(other.Port)))
	if _, err := session.List(t.Context(), "/"); !errors.Is(err, ErrElsewhere) {
		t.Errorf("the list is %v", err)
	}
	if count := other.Logins(); count != 0 {
		t.Errorf("the other server got %d passwords", count)
	}
}

func TestWhatKeepsAWebDAVServerAwayIsTold(t *testing.T) {
	t.Parallel()
	shown := serverstest.ServeWebDAV(t, t.TempDir(), false)
	page := httptest.NewServer(http.HandlerFunc(func(answer http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(answer, "<p>hello") }))
	t.Cleanup(page.Close)
	address, _ := page.Listener.Addr().(*net.TCPAddr)
	for name, one := range map[string]struct {
		change func(*Server)
		want   error
	}{
		"a wrong password":   {func(s *Server) { s.Password = "another" }, ErrLogin},
		"no login":           {func(s *Server) { s.Login, s.Password = "", "" }, ErrLogin},
		"a missing folder":   {func(s *Server) { s.Folder = "missing" }, fs.ErrNotExist},
		"no server":          {func(s *Server) { s.Port = 1 }, ErrUnreachable},
		"a plain one by TLS": {func(s *Server) { s.IsEncrypted = true }, ErrUnreachable},
		"only a page":        {func(s *Server) { s.Port = address.Port }, ErrNoFiles},
	} {
		server := webAt(shown)
		one.change(&server)
		if _, err := Connect(t.Context(), server); !errors.Is(err, one.want) {
			t.Errorf("%s is %v", name, err)
		}
	}
}

func TestAPartComesFromAWebDAVServer(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	name := "50% #1 ä;b?.txt"
	if err := errors.Join(os.WriteFile(filepath.Join(folder, name), []byte("0123456789"), 0o600), os.WriteFile(filepath.Join(folder, "empty"), nil, 0o600)); err != nil {
		t.Fatal(err)
	}
	session, err := Connect(t.Context(), webAt(serverstest.ServeWebDAV(t, folder, true)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	for _, one := range []struct {
		name           string
		offset, length int64
		want           string
	}{{name, 3, 4, "3456"}, {name, 0, 10, "0123456789"}, {"empty", 0, 0, ""}} {
		file, err := session.Open("/" + one.name)
		if err != nil {
			t.Fatal(err)
		}
		part, err := file.Part(one.offset, one.length)
		if err != nil {
			t.Fatalf("%s: %v", one.name, err)
		}
		if got, err := io.ReadAll(part); err != nil || string(got) != one.want {
			t.Errorf("%s has %q, %v", one.name, got, err)
		}
		if err := errors.Join(part.Close(), file.Close()); err != nil {
			t.Error(err)
		}
	}
}
