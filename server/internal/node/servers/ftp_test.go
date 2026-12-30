package servers

import (
	"crypto/tls"
	"errors"
	"io"
	"io/fs"
	"net"
	"net/textproto"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/jlaffaye/ftp"

	"github.com/xicko/tsynapse/server/internal/node/servers/serverstest"
	"github.com/xicko/tsynapse/server/internal/until"
)

func ftpAt(shown *serverstest.FTP) Server {
	return Server{ID: "one", Kind: FTP, Host: shown.Host, Port: shown.Port, Login: serverstest.Login, Password: serverstest.Password, IsEncrypted: shown.Fingerprint != "", Fingerprint: shown.Fingerprint}
}

func enterFTP(t *testing.T, server Server) Session {
	t.Helper()
	session, err := Connect(t.Context(), server)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

func fill(t *testing.T, folder string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		if err := errors.Join(os.MkdirAll(filepath.Dir(filepath.Join(folder, name)), 0o700), os.WriteFile(filepath.Join(folder, name), []byte(content), 0o600)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestNoPasswordGoesToAnFTPServerThatNobodyTrusts(t *testing.T) {
	t.Parallel()
	shown, plain := serverstest.ServeFTP(t, t.TempDir(), true, false), serverstest.ServeFTP(t, t.TempDir(), false, false)
	for name, trusted := range map[string]string{"unknown": "", "changed": "AA:BB"} {
		server := ftpAt(shown)
		server.Fingerprint = trusted
		_, err := Connect(t.Context(), server)
		var key *KeyError
		if !errors.As(err, &key) || key.Fingerprint != shown.Fingerprint || key.IsChanged != (trusted != "") {
			t.Errorf("%s: the answer is %v", name, err)
		}
	}
	server := ftpAt(plain)
	server.IsEncrypted = true
	if _, err := Connect(t.Context(), server); !errors.Is(err, ErrNotEncrypted) {
		t.Errorf("a server without encryption is %v", err)
	}
	server = ftpAt(shown)
	server.IsEncrypted = false
	if _, err := Connect(t.Context(), server); !errors.Is(err, ErrOnlyEncrypted) {
		t.Errorf("a server that wants encryption is %v", err)
	}
	if count := shown.Passwords() + plain.Passwords(); count != 0 {
		t.Errorf("the servers got %d passwords", count)
	}
	enterFTP(t, ftpAt(shown))
}

func TestWhatKeepsAnFTPServerAwayIsTold(t *testing.T) {
	t.Parallel()
	shown := serverstest.ServeFTP(t, t.TempDir(), false, false)
	mail, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = mail.Close() })
	go func() {
		if one, err := mail.Accept(); err == nil {
			_, _ = io.WriteString(one, "+OK ready\r\n")
			_ = one.Close()
		}
	}()
	address, _ := mail.Addr().(*net.TCPAddr)
	for name, one := range map[string]struct {
		change func(*Server)
		want   error
	}{
		"a wrong password": {func(s *Server) { s.Password = "another" }, ErrLogin},
		"no login":         {func(s *Server) { s.Login, s.Password = "", "" }, ErrLogin},
		"a missing folder": {func(s *Server) { s.Folder = "missing" }, fs.ErrNotExist},
		"no server":        {func(s *Server) { s.Port = 1 }, ErrUnreachable},
		"another server":   {func(s *Server) { s.Port = address.Port }, ErrNoFiles},
	} {
		server := ftpAt(shown)
		one.change(&server)
		if _, err := Connect(t.Context(), server); !errors.Is(err, one.want) {
			t.Errorf("%s is %v", name, err)
		}
	}
	until.True(t, "all connections to end", func() bool { return shown.Clients() == 0 })
}

func TestAnFTPServerShowsAFolderAsItIs(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	fill(t, folder, map[string]string{"50% #1 [ä]/ b.txt": "0123456789", ".hidden": "", "a.txt": "a"})
	for name, isOld := range map[string]bool{"new": false, "old": true} {
		session := enterFTP(t, ftpAt(serverstest.ServeFTP(t, folder, !isOld, isOld)))
		found, err := session.List(t.Context(), "/")
		var names []string
		for _, one := range found {
			names = append(names, one.Mode().Type().String()+one.Name())
		}
		slices.Sort(names)
		if want := []string{"----------.hidden", "----------a.txt", "d---------50% #1 [ä]"}; err != nil || !slices.Equal(names, want) {
			t.Errorf("%s: the folder has %q, %v", name, names, err)
		}
		if details, err := session.Look("/50% #1 [ä]/ b.txt"); err != nil || details.Size() != 10 || details.IsDir() {
			t.Errorf("%s: the file is %+v, %v", name, details, err)
		}
		if _, err := session.List(t.Context(), "/missing"); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s: a missing folder is %v", name, err)
		}
	}
}

func TestAPartComesFromAnFTPServer(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	fill(t, folder, map[string]string{"a.txt": "0123456789", "empty": "", "large": strings.Repeat("0123456789", 1<<19)})
	shown := serverstest.ServeFTP(t, folder, true, false)
	session := enterFTP(t, ftpAt(shown))
	for _, one := range []struct {
		name           string
		offset, length int64
		want           string
	}{{"a.txt", 3, 4, "3456"}, {"a.txt", 0, 10, "0123456789"}, {"a.txt", 8, 2, "89"}, {"empty", 0, 0, ""}, {"large", 1, 2, "12"}} {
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
		if err := part.Close(); err != nil {
			t.Error(err)
		}
	}
	file, err := session.Open("/a.txt")
	if err != nil {
		t.Fatal(err)
	}
	part, err := file.Part(0, 20)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := io.ReadAll(part); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("a file that ends early has %q, %v", got, err)
	}
	if err := errors.Join(part.Close(), session.Close()); err != nil {
		t.Error(err)
	}
	until.True(t, "all connections to end", func() bool { return shown.Clients() == 0 })
}

func TestAQuestionToAnFTPServerSurvivesAClosedConnection(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	fill(t, folder, map[string]string{"a.txt": "a"})
	session := enterFTP(t, ftpAt(serverstest.ServeFTP(t, folder, false, false)))
	inner, isFTP := session.(*ftpSession)
	if !isFTP {
		t.Fatal("the session is of another kind")
	}
	if err := inner.control.Quit(); err != nil && !errors.Is(err, net.ErrClosed) {
		t.Fatal(err)
	}
	if found, err := session.List(t.Context(), "/"); err != nil || len(found) != 1 {
		t.Errorf("the folder has %d entries, %v", len(found), err)
	}
}

func TestADataConnectionKeepsTheSessionOfItsControl(t *testing.T) {
	t.Parallel()
	control := tls.NewLRUClientSessionCache(0)
	first, later := &tls.ClientSessionState{}, &tls.ClientSessionState{}
	control.Put("files", first)
	data := sessionOfControl{control}
	data.Put("files", later)
	data.Put("files", nil)
	if got, isKnown := data.Get("files"); !isKnown || got != first {
		t.Error("a data connection took the place of the control connection")
	}
}

func TestAFileThatIsGoneIsToldSoByAnFTPServer(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	fill(t, folder, map[string]string{"a.txt": "a"})
	session := enterFTP(t, ftpAt(serverstest.ServeFTP(t, folder, false, false)))
	for _, want := range []error{nil, fs.ErrNotExist} {
		if err := session.Remove("/a.txt", false); !errors.Is(err, want) {
			t.Errorf("removing the file is %v, want %v", err, want)
		}
	}
}

func TestALostDataConnectionIsACut(t *testing.T) {
	t.Parallel()
	for _, isEncrypted := range []bool{false, true} {
		folder := t.TempDir()
		fill(t, folder, map[string]string{"a.txt": "a", ".hidden": ""})
		shown := serverstest.ServeFTP(t, folder, isEncrypted, false)
		session := enterFTP(t, ftpAt(shown))
		shown.LoseDataAfter(0)
		if found, err := session.List(t.Context(), "/"); err != nil || len(found) != 2 {
			t.Errorf("the folder has %d entries, %v", len(found), err)
		}
		shown.LoseDataAfter(0)
		if err := session.Write("/b.txt", Upload{Content: strings.NewReader("b"), Size: 1}); !errors.Is(err, ErrUnreachable) {
			t.Errorf("a file that is sent is %v", err)
		}
		file, err := session.Open("/a.txt")
		if err != nil {
			t.Fatal(err)
		}
		shown.LoseDataAfter(0)
		if _, err := file.Part(0, 1); !errors.Is(err, ErrUnreachable) {
			t.Errorf("a file that is read is %v", err)
		}
		for kept := range int64(2) {
			shown.LoseDataAfter(kept)
			if _, err := Connect(t.Context(), ftpAt(shown)); !errors.Is(err, ErrUnreachable) {
				t.Errorf("a server that loses list %d at the beginning is %v", kept, err)
			}
		}
	}
}

func TestATransferThatTheServerBreaksOffIsACut(t *testing.T) {
	t.Parallel()
	for code, want := range map[int]error{ftp.StatusCanNotOpenDataConnection: ErrUnreachable, ftp.StatusTransfertAborted: ErrUnreachable, ftp.StatusFileUnavailable: fs.ErrNotExist, ftp.StatusExceededStorage: ErrFull} {
		if err := ftpProblem(&textproto.Error{Code: code}); !errors.Is(err, want) {
			t.Errorf("%d is %v, want %v", code, err, want)
		}
	}
}
