//go:build unix

package explorer

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/servers"
	"github.com/xicko/tsynapse/server/internal/node/servers/serverstest"
	"github.com/xicko/tsynapse/server/internal/node/slowdisk"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func (b *bench) attic(shown *serverstest.SFTP) nodelink.ExplorerServer {
	kind, host, port, login, password, name := "sftp", shown.Host, shown.Port, serverstest.Login, serverstest.Password, "Attic"
	return nodelink.ExplorerServer{Server: &kind, Host: &host, Port: &port, Login: &login, Password: &password, Name: &name, TrustFingerprint: shown.Fingerprint}
}

func (b *bench) other(kind, host string, port int, folder, fingerprint string) nodelink.ExplorerServer {
	login, password, isEncrypted := serverstest.Login, serverstest.Password, fingerprint != ""
	return nodelink.ExplorerServer{Folder: &folder, Server: &kind, Host: &host, Port: &port, Login: &login, Password: &password, IsEncrypted: &isEncrypted, TrustFingerprint: fingerprint}
}

var tries = make(chan struct{}, slowdisk.MostAtOnce/2)

func (b *bench) keep(asked nodelink.ExplorerServer) nodelink.ExplorerPlace {
	b.Helper()
	tries <- struct{}{}
	defer func() { <-tries }()
	told, err := ask[nodelink.ExplorerPlace](b, nodelink.MethodExplorerKeepServer, asked)
	if err != nil {
		b.Fatal(err)
	}
	return told
}

func (b *bench) listAt(placeID, path string) (nodelink.ExplorerFolder, error) {
	b.Helper()
	return ask[nodelink.ExplorerFolder](b, nodelink.MethodExplorerList, nodelink.ExplorerList{ExplorerSpot: nodelink.ExplorerSpot{PlaceID: placeID, Path: path}, Hidden: true, Limit: 200})
}

func (b *bench) servers() []nodelink.ExplorerPlace {
	b.Helper()
	told, err := ask[nodelink.ExplorerPlaces](b, nodelink.MethodExplorerPlaces, struct{}{})
	if err != nil {
		b.Fatal(err)
	}
	return slices.DeleteFunc(told.Items, func(one nodelink.ExplorerPlace) bool { return one.Kind != kindServer })
}

func TestTheFilesOfAServerLookLikeAllOthers(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("far/deep/b.txt", "far/a.txt", "far/.hidden")
	b.link("deep", "far/folder")
	b.link("nowhere", "far/broken")
	place := b.keep(b.attic(serverstest.ServeSFTP(t, filepath.Join(b.home, "far"))))
	if place.Kind != kindServer || place.Server != "sftp" || place.Name != "Attic" || place.State != stateReady || place.Folder != "" {
		t.Errorf("the place is %+v", place)
	}
	folder, err := b.listAt(place.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, one := range folder.Items {
		got = append(got, strings.TrimSpace(one.Kind+" "+one.Name+" "+one.LeadsTo))
	}
	if want := []string{"folder deep", "link folder folder", "file .hidden", "file a.txt", "link broken nothing"}; !slices.Equal(got, want) || !folder.CanWrite {
		t.Errorf("the folder has %q, want %q, and takes files: %v", got, want, folder.CanWrite)
	}
	inside, err := b.listAt(place.ID, "folder")
	if err != nil || !slices.Equal(namesOf(inside), []string{"b.txt"}) {
		t.Errorf("behind the link is %q, %v", namesOf(inside), err)
	}
	opened, err := ask[nodelink.ExplorerOpened](b, nodelink.MethodExplorerOpen, nodelink.ExplorerSpot{PlaceID: place.ID, Path: "deep/b.txt"})
	if err != nil || opened.Name != "b.txt" || string(opened.Start) != "far/deep/b.txt" || opened.Version == "" {
		t.Errorf("the file is %+v, %v", opened, err)
	}
	hidden, err := ask[nodelink.ExplorerOpened](b, nodelink.MethodExplorerOpen, nodelink.ExplorerSpot{PlaceID: place.ID, Path: ".hidden"})
	if err != nil || !hidden.IsPrivate || opened.IsPrivate {
		t.Errorf("a hidden file is %+v, %v", hidden, err)
	}
	_, err = b.listAt(place.ID, "missing")
	b.wantRefused("a folder that is not there", err, nodelink.CodeExplorerMissing)
	_, err = b.listAt(place.ID, "../far")
	b.wantRefused("a path out of the place", err, nodelink.CodeExplorerBadName)
}

var otherServers = map[string]func(b *bench, folder string) nodelink.ExplorerServer{
	"webdav": func(b *bench, folder string) nodelink.ExplorerServer {
		shown := serverstest.ServeWebDAV(b.T, folder, true)
		return b.other(servers.WebDAV, shown.Host, shown.Port, serverstest.WebFolder, shown.Fingerprint)
	},
	"ftp": func(b *bench, folder string) nodelink.ExplorerServer {
		shown := serverstest.ServeFTP(b.T, folder, true, false)
		return b.other(servers.FTP, shown.Host, shown.Port, "", shown.Fingerprint)
	},
	"old ftp": func(b *bench, folder string) nodelink.ExplorerServer {
		shown := serverstest.ServeFTP(b.T, folder, false, true)
		return b.other(servers.FTP, shown.Host, shown.Port, "/", "")
	},
}

func TestAServerThatNamesNoSystemLooksLikeAllOthers(t *testing.T) {
	t.Parallel()
	for name, serve := range otherServers {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			looksLikeAllOthers(newBench(t), serve)
		})
	}
}

func looksLikeAllOthers(b *bench, serve func(b *bench, folder string) nodelink.ExplorerServer) {
	b.Helper()
	b.write("far/deep/b.txt", "far/a.txt", "far/set~1/node.env", "far/.tsynapse-release/key")
	place := b.keep(serve(b, filepath.Join(b.home, "far")))
	if place.Kind != kindServer || place.State != stateReady {
		b.Errorf("the place is %+v", place)
	}
	folder, err := b.listAt(place.ID, "")
	if want := []string{"deep", "set~1", "a.txt"}; err != nil || !slices.Equal(namesOf(folder), want) || !folder.CanWrite {
		b.Errorf("the folder has %q, %v, want %q", namesOf(folder), err, want)
	}
	opened, err := ask[nodelink.ExplorerOpened](b, nodelink.MethodExplorerOpen, nodelink.ExplorerSpot{PlaceID: place.ID, Path: "deep/b.txt"})
	if err != nil || opened.Name != "b.txt" || string(opened.Start) != "far/deep/b.txt" || opened.Version == "" {
		b.Errorf("the file is %+v, %v", opened, err)
	}
	for path, code := range map[string]nodelink.Code{
		"set~1": nodelink.CodeExplorerDenied, "set~1/node.env": nodelink.CodeExplorerDenied, ".tsynapse-release/key": nodelink.CodeExplorerDenied,
		".T\u017fynap\u200bse-release": nodelink.CodeExplorerDenied, ".tsynapse-release.": nodelink.CodeExplorerDenied, ".tsynapse-release::$DATA": nodelink.CodeExplorerDenied,
		"TSYNAP~1": nodelink.CodeExplorerMissing, `deep\..\set~1`: nodelink.CodeExplorerBadName, "deep/missing": nodelink.CodeExplorerMissing,
	} {
		_, err := b.listAt(place.ID, path)
		b.wantRefused(path, err, code)
	}
}

func TestTheFolderOfTsynapseStaysClosedOnAServer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("far/a.txt", "far/settings/node.env", "far/settings/deep/key", "far/passwords/explorer-servers.json", "far/.tsynapse-release/key", "far/passwords/deep/key")
	b.link("../settings/deep", "far/passwords/short")
	b.link("settings/deep", "far/short")
	b.link("short", "far/shorter")
	place := b.keep(b.attic(serverstest.ServeSFTP(t, filepath.Join(b.home, "far"))))
	for _, path := range []string{"settings", "settings/deep", "passwords", "passwords/deep", "passwords/short", "short", "shorter", ".tsynapse-release", ".TSYNAPSE-release"} {
		_, err := b.listAt(place.ID, path)
		b.wantRefused(path, err, nodelink.CodeExplorerDenied)
	}
	for _, path := range []string{"settings/node.env", "shorter/key", "passwords/explorer-servers.json"} {
		for _, method := range []string{nodelink.MethodExplorerOpen, nodelink.MethodExplorerLook} {
			_, err := b.executor.Handlers(nil)[method](t.Context(), []byte(`{"placeId":"`+place.ID+`","path":"`+path+`"}`), nil)
			b.wantRefused(method+" "+path, err, nodelink.CodeExplorerDenied)
		}
	}
	folder, err := b.listAt(place.ID, "")
	if err != nil || slices.Contains(namesOf(folder), ".tsynapse-release") {
		t.Errorf("the folder has %q, %v", namesOf(folder), err)
	}
}

type windowsLike struct{ servers.Session }

func (windowsLike) System() servers.System { return servers.Windows }

func (w windowsLike) List(ctx context.Context, folder string) ([]fs.FileInfo, error) {
	found, err := w.Session.List(ctx, folder)
	return slices.DeleteFunc(found, func(one fs.FileInfo) bool { return one.Name() == "TSYNAP~1" }), err
}

func (windowsLike) Target(string) (string, error) { return `C:\far\secret.`, nil }

func TestAnotherWayToWriteANameOnWindowsLeadsNowhere(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("far/TSYNAP~1/key", "far/plain~1/a.txt")
	b.link("plain~1", "far/link")
	far := remote{ctx: t.Context(), Session: windowsLike{Session: b.session(serverstest.ServeSFTP(t, filepath.Join(b.home, "far")))}}
	for inside, code := range map[string]nodelink.Code{
		"TSYNAP~1": nodelink.CodeExplorerMissing, "TSYNAP~1/key": nodelink.CodeExplorerMissing, `plain~1\..\TSYNAP~1`: nodelink.CodeExplorerBadName,
		".tsynapse-release.": nodelink.CodeExplorerBadName, "plain~1/a.txt:stream": nodelink.CodeExplorerBadName, "link": nodelink.CodeExplorerMissing,
	} {
		_, err := far.list(t.Context(), nodelink.ExplorerList{ExplorerSpot: nodelink.ExplorerSpot{Path: inside}})
		b.wantRefused(inside, explained(err), code)
	}
	if found, err := far.list(t.Context(), nodelink.ExplorerList{ExplorerSpot: nodelink.ExplorerSpot{Path: "plain~1"}}); err != nil || len(found.entries) != 1 {
		t.Errorf("a name with a tilde of its own is refused: %v", err)
	}
	_, err := far.look(nodelink.ExplorerSpot{Path: "TSYNAP~1"})
	b.wantRefused("the details of a short name", explained(err), nodelink.CodeExplorerMissing)
}

func (b *bench) session(shown *serverstest.SFTP) servers.Session {
	b.Helper()
	made, err := servers.Connect(b.Context(), servers.Server{Kind: servers.SFTP, Host: shown.Host, Port: shown.Port, Login: serverstest.Login, Password: serverstest.Password, Fingerprint: shown.Fingerprint})
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { _ = made.Close() })
	return made
}

func TestAServerIsKeptOnlyWhenItWorks(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("far/a.txt")
	shown := serverstest.ServeSFTP(t, filepath.Join(b.home, "far"))
	asked := b.attic(shown)
	asked.TrustFingerprint = ""
	check := func(asked nodelink.ExplorerServer) nodelink.ExplorerServerCheck {
		t.Helper()
		told, err := ask[nodelink.ExplorerServerCheck](b, nodelink.MethodExplorerCheckServer, asked)
		if err != nil {
			t.Fatal(err)
		}
		return told
	}
	if told := check(asked); told.State != stateUnknownKey || told.Fingerprint != shown.Fingerprint || told.Reason == "" {
		t.Errorf("the check is %+v", told)
	}
	_, err := ask[nodelink.ExplorerPlace](b, nodelink.MethodExplorerKeepServer, asked)
	b.wantRefused("a server that nobody trusts", err, nodelink.CodeExplorerChangedKey)
	if len(shown.Passwords()) != 0 || len(b.servers()) != 0 {
		t.Error("an unknown server got the password or was kept")
	}
	asked.TrustFingerprint = shown.Fingerprint
	wrong := "another"
	bad := asked
	bad.Password = &wrong
	if told := check(bad); told.State != stateLogin {
		t.Errorf("the check with a wrong password is %+v", told)
	}
	missing := "nowhere"
	bad = asked
	bad.Folder = &missing
	_, err = ask[nodelink.ExplorerPlace](b, nodelink.MethodExplorerKeepServer, bad)
	b.wantRefused("a folder that is not there", err, nodelink.CodeExplorerMissing)
	if told := check(asked); told.State != stateReady {
		t.Errorf("the check is %+v", told)
	}
	first := b.keep(asked)
	if again := b.keep(asked); again.ID != first.ID || len(b.servers()) != 1 {
		t.Errorf("the same server is there twice: %+v", b.servers())
	}
}

func TestAPasswordGoesToNoOtherAddress(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("far/a.txt")
	place := b.keep(b.attic(serverstest.ServeSFTP(t, filepath.Join(b.home, "far"))))
	other := serverstest.ServeSFTP(t, b.home)
	login := "root"
	for name, asked := range map[string]nodelink.ExplorerServer{
		"another port":  {Port: &other.Port, TrustFingerprint: other.Fingerprint},
		"another login": {Login: &login},
		"another key":   {TrustFingerprint: other.Fingerprint},
	} {
		asked.PlaceID = place.ID
		for _, method := range []string{nodelink.MethodExplorerKeepServer, nodelink.MethodExplorerCheckServer} {
			_, err := ask[struct{}](b, method, asked)
			b.wantRefused(name, err, nodelink.CodeExplorerLogin)
		}
	}
	if len(other.Passwords()) != 0 {
		t.Error("the password went to another server")
	}
	name := "Cellar"
	if told := b.keep(nodelink.ExplorerServer{PlaceID: place.ID, Name: &name}); told.Name != name || told.ID != place.ID {
		t.Errorf("the place is %+v", told)
	}
	told, err := json.Marshal(b.servers())
	if err != nil {
		t.Fatal(err)
	}
	if at := b.servers()[0].Address; at == nil || at.Host != "127.0.0.1" || at.Port == 0 || at.Login != serverstest.Login || strings.Contains(string(told), serverstest.Password) {
		t.Errorf("the places are %s", told)
	}
}

func TestServersAreRememberedInTheClosedFolder(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("far/a.txt")
	shown := serverstest.ServeSFTP(t, filepath.Join(b.home, "far"))
	place := b.keep(b.attic(shown))
	file := filepath.Join(b.state, passwordsFile)
	details, err := os.Stat(file)
	if err != nil || details.Mode().Perm() != 0o600 {
		t.Errorf("the file is %v, %v", details, err)
	}
	b.reopen()
	if _, err := b.listAt(place.ID, ""); err != nil {
		t.Errorf("after a restart the server is not there: %v", err)
	}
	if _, err := ask[struct{}](b, nodelink.MethodExplorerForgetServer, nodelink.ExplorerPlaceID{PlaceID: place.ID}); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(file)
	if err != nil || strings.Contains(string(content), serverstest.Password) {
		t.Errorf("the password is still there, %v", err)
	}
	_, err = b.listAt(place.ID, "")
	b.wantRefused("a server that was removed", err, nodelink.CodeExplorerGone)
}

func TestAServerWithAnotherKeyIsLeftAlone(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("far/a.txt")
	place := b.keep(b.attic(serverstest.ServeSFTP(t, filepath.Join(b.home, "far"))))
	other := serverstest.ServeSFTP(t, filepath.Join(b.home, "far"))
	b.executor.book.all[0].Port = other.Port
	b.executor.book.pool.DropAll()
	_, err := b.listAt(place.ID, "")
	b.wantRefused("a server with another key", err, nodelink.CodeExplorerChangedKey)
	if told := b.servers(); len(other.Passwords()) != 0 || told[0].State != stateChangedKey || told[0].Reason == "" {
		t.Errorf("the place is %+v", told)
	}
	if told, err := ask[nodelink.ExplorerServerCheck](b, nodelink.MethodExplorerCheckServer, nodelink.ExplorerServer{PlaceID: place.ID}); err != nil || told.State != stateChangedKey || told.Fingerprint != other.Fingerprint {
		t.Errorf("the check is %+v, %v", told, err)
	}
	password := serverstest.Password
	b.keep(nodelink.ExplorerServer{PlaceID: place.ID, TrustFingerprint: other.Fingerprint, Password: &password})
	if _, err := b.listAt(place.ID, ""); err != nil || b.servers()[0].State != stateReady {
		t.Errorf("a key that is trusted now is refused: %v", err)
	}
}

func TestAPartOfAFileComesFromAServer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("far/a.txt")
	place := b.keep(b.attic(serverstest.ServeSFTP(t, filepath.Join(b.home, "far"))))
	spot := nodelink.ExplorerSpot{PlaceID: place.ID, Path: "a.txt"}
	opened, err := ask[nodelink.ExplorerOpened](b, nodelink.MethodExplorerOpen, spot)
	if err != nil {
		t.Fatal(err)
	}
	got := make(chan string, 1)
	b.executor.sender = newSender(func(_ context.Context, call node.Call) (*http.Response, error) {
		content, err := io.ReadAll(call.Body)
		got <- string(content)
		return &http.Response{Body: http.NoBody}, err
	}, slog.New(slog.DiscardHandler))
	if _, err := ask[struct{}](b, nodelink.MethodExplorerRead, nodelink.ExplorerRead{ExplorerSpot: spot, Version: opened.Version, Offset: 4, Length: 3, Ticket: "t"}); err != nil {
		t.Fatal(err)
	}
	if part := <-got; part != "a.t" {
		t.Errorf("the part is %q", part)
	}
	_, err = ask[struct{}](b, nodelink.MethodExplorerRead, nodelink.ExplorerRead{ExplorerSpot: spot, Version: "older", Length: 3, Ticket: "t"})
	b.wantRefused("a file that changed", err, nodelink.CodeExplorerStale)
}

func TestAQuestionThatNobodyWaitsForCutsNoOther(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("far/a.txt")
	shown := serverstest.ServeSFTP(t, filepath.Join(b.home, "far"))
	place := b.keep(b.attic(shown))
	spot := nodelink.ExplorerSpot{PlaceID: place.ID, Path: "a.txt"}
	opened, err := ask[nodelink.ExplorerOpened](b, nodelink.MethodExplorerOpen, spot)
	if err != nil {
		t.Fatal(err)
	}
	begins, goesOn, got := make(chan struct{}), make(chan struct{}), make(chan string, 1)
	b.executor.sender = newSender(func(_ context.Context, call node.Call) (*http.Response, error) {
		close(begins)
		<-goesOn
		content, err := io.ReadAll(call.Body)
		got <- string(content)
		return &http.Response{Body: http.NoBody}, err
	}, slog.New(slog.DiscardHandler))
	if _, err := ask[struct{}](b, nodelink.MethodExplorerRead, nodelink.ExplorerRead{ExplorerSpot: spot, Version: opened.Version, Length: opened.SizeBytes, Ticket: "t"}); err != nil {
		t.Fatal(err)
	}
	<-begins
	left, leave := context.WithCancel(t.Context())
	leave()
	for range 2 * slowdisk.MostAtOnce {
		_, _ = onServer(left, b.executor.book, spot, func(far remote) (nodelink.ExplorerDetails, error) { return far.look(spot) })
	}
	var many sync.WaitGroup
	for range 3 * slowdisk.MostAtOnce {
		many.Go(func() {
			_, _ = b.executor.Handlers(nil)[nodelink.MethodExplorerLook](t.Context(), []byte(`{"placeId":"`+place.ID+`","path":"a.txt"}`), nil)
		})
	}
	many.Wait()
	close(goesOn)
	if content := <-got; content != "far/a.txt" {
		t.Errorf("the file came as %q", content)
	}
	if told := b.servers()[0]; told.State != stateReady {
		t.Errorf("the place is %+v", told)
	}
}

func TestAFileThatNobodyTakesIsClosed(t *testing.T) {
	t.Parallel()
	closed := 0
	content := func() lent {
		return lent{File: unread{}, done: func() { closed++ }}
	}
	var late handover[lent]
	late.leave()
	if _, err := late.offer(content()); err == nil || closed != 1 {
		t.Errorf("after the end the answer is %v, and %d are closed", err, closed)
	}
	var missed handover[lent]
	if _, err := missed.offer(content()); err != nil || closed != 1 {
		t.Errorf("the answer is %v, and %d are closed", err, closed)
	}
	if missed.leave(); closed != 2 {
		t.Errorf("%d are closed", closed)
	}
}

type unread struct{ servers.File }

func (unread) Close() error { return nil }

type frozen struct {
	servers.Session

	ends     chan struct{}
	isClosed sync.Once
}

func (f *frozen) Look(string) (fs.FileInfo, error) {
	<-f.ends
	return nil, servers.ErrUnreachable
}

func (f *frozen) Root() string           { return "/" }
func (f *frozen) System() servers.System { return servers.Unix }
func (f *frozen) Wait()                  { <-f.ends }

func (f *frozen) Close() error {
	f.isClosed.Do(func() { close(f.ends) })
	return nil
}

func TestAServerThatHangsIsCutAlsoWhenNobodyWaits(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var connections atomic.Int32
		pool := servers.NewPool(func(context.Context, servers.Server) (servers.Session, error) {
			connections.Add(1)
			return &frozen{ends: make(chan struct{})}, nil
		})
		known := &book{pool: pool, all: []servers.Server{{ID: "frozen"}}, problems: map[string]error{}}
		spot := nodelink.ExplorerSpot{PlaceID: serverPrefix + "frozen", Path: "a.txt"}
		look := func(patience time.Duration) error {
			ctx, cancel := context.WithTimeout(t.Context(), patience)
			defer cancel()
			_, err := onServer(ctx, known, spot, func(far remote) (nodelink.ExplorerDetails, error) { return far.look(spot) })
			return err
		}
		for range slowdisk.MostAtOnce {
			_ = look(time.Second)
		}
		if err := look(time.Minute); !nodelink.HasCode(err, nodelink.CodeExplorerUnreachable) || connections.Load() != 1 {
			t.Errorf("one question too many gets %v after %d connections", err, connections.Load())
		}
		until.StillAfter(diskPatience)
		if err := look(time.Minute); !errors.Is(err, servers.ErrUnreachable) || connections.Load() != 2 {
			t.Errorf("later the answer is %v after %d connections", err, connections.Load())
		}
		pool.Close()
	})
}
