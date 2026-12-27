//go:build darwin || linux

package git

import (
	"errors"
	"maps"
	"net/http"
	"net/http/cgi"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node/executabletest"
	"github.com/xicko/tsynapse/server/internal/until"
)

type remote struct {
	bench   *bench
	folder  string
	address string
	isOpen  bool
}

func (b *bench) remote() *remote {
	b.t.Helper()
	backend := filepath.Join(strings.TrimSpace(b.git(b.home, "--exec-path")), "git-http-backend")
	if _, err := os.Stat(backend); err != nil {
		b.t.Skip("this Git cannot serve a repository")
	}
	base := b.t.TempDir()
	there := &remote{bench: b, folder: filepath.Join(base, "shop.git")}
	b.git(base, "init", "-q", "--bare", "-b", "main", there.folder)
	b.git(there.folder, "config", "http.receivepack", "true")
	serving := &cgi.Handler{Path: backend, Env: []string{"GIT_PROJECT_ROOT=" + base, "GIT_HTTP_EXPORT_ALL=1", "GIT_CONFIG_NOSYSTEM=1", "HOME=" + b.home}, Stderr: b.t.Output()}
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if name, password, _ := request.BasicAuth(); !there.isOpen && (name != "someone" || password != "a-password") {
			response.Header().Set("WWW-Authenticate", `Basic realm="shop"`)
			http.Error(response, "who are you", http.StatusUnauthorized)
			return
		}
		serving.ServeHTTP(response, request)
	}))
	b.t.Cleanup(server.Close)
	there.address = server.URL + "/shop.git"
	b.git(b.folder, "push", "-q", there.folder, "main")
	b.git(b.folder, "remote", "add", "origin", there.address)
	b.git(b.folder, "update-ref", "refs/remotes/origin/main", "main")
	return there
}

func (r *remote) read(arguments ...string) string {
	r.bench.t.Helper()
	return strings.TrimSpace(r.bench.git(r.folder, arguments...))
}

func (b *bench) signIn() {
	b.t.Helper()
	helper := "!f() { echo username=someone; echo password=a-password; }; f"
	b.git(b.home, "config", "--file", filepath.Join(b.home, ".gitconfig"), "--add", "credential.helper", helper)
	b.git(b.home, "config", "--file", filepath.Join(b.home, ".gitconfig"), "user.name", "The Owner")
	b.git(b.home, "config", "--file", filepath.Join(b.home, ".gitconfig"), "user.email", "owner@example.com")
}

func (b *bench) pack(branch string) (Parcel, error) {
	b.t.Helper()
	place, err := b.program.Locate(b.t.Context(), b.folder)
	if err != nil {
		b.t.Fatal(explained(err))
	}
	return b.program.Pack(b.t.Context(), b.t.TempDir(), place, branch)
}

func (b *bench) packed(branch string) Parcel {
	b.t.Helper()
	parcel, err := b.pack(branch)
	if err != nil {
		b.t.Fatal(explained(err))
	}
	return parcel
}

func TestAPushTakesTheWorkToABranchOfItsOwn(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.repository(map[string]string{"changed.txt": "one\n", "gone.txt": "one\n", "same.txt": "one\n", "settings.txt": "one\n", ".gitattributes": "*.psd filter=lfs\n", ".gitignore": "*.log\n"})
	b.signIn()
	there := b.remote()
	b.write("committed.txt", "committed\n")
	b.git(b.folder, "add", "-A")
	b.git(b.folder, "commit", "-q", "-m", "second")
	b.write("changed.txt", "two\n")
	b.write("staged.txt", "staged\n")
	b.git(b.folder, "add", "staged.txt")
	b.write("new/файл.txt", "two\n")
	b.remove("gone.txt")
	b.write("debug.log", "two\n")
	b.write(".env", "NAME=value\n")
	b.write(".env.example", "NAME=\n")
	b.write("picture.psd", "two\n")
	b.write("settings.txt", "-----BEGIN OPENSSH PRIVATE KEY-----\n")
	b.write("large.bin", strings.Repeat("a", FileLimit+1))
	before := fingerprint(t, b.folder)

	parcel := b.packed("")
	if parcel.Commits != 1 || !strings.HasPrefix(parcel.Branch, "unfinished/main-") || !strings.HasSuffix(parcel.Address, "/shop") {
		t.Fatalf("the parcel is %+v", parcel)
	}
	if wanted := []string{".env.example", "changed.txt", "gone.txt", "new/файл.txt", "staged.txt"}; !slices.Equal(parcel.Files, wanted) {
		t.Fatalf("it takes %q", parcel.Files)
	}
	if wanted := []Omitted{{".env", LooksSecret}, {"large.bin", TooLarge}, {"picture.psd", NeedsFilter}, {"settings.txt", LooksSecret}}; !slices.Equal(parcel.Omitted, wanted) {
		t.Fatalf("it leaves out %+v", parcel.Omitted)
	}
	if again := b.packed(""); again.Seal != parcel.Seal || again.Branch != parcel.Branch {
		t.Fatal("the same work has another seal")
	}
	for range 2 {
		if err := b.program.Send(t.Context(), parcel); err != nil {
			t.Fatal(explained(err))
		}
	}
	names := there.read("-c", "core.quotePath=false", "ls-tree", "-r", "--name-only", parcel.Branch)
	if wanted := ".env.example\n.gitattributes\n.gitignore\nchanged.txt\ncommitted.txt\nnew/файл.txt\nsame.txt\nsettings.txt\nstaged.txt"; names != wanted {
		t.Fatalf("the branch has\n%s", names)
	}
	if settings := there.read("show", parcel.Branch+":settings.txt"); settings != "one" {
		t.Fatalf("a key went along: %s", settings)
	}
	if told := there.read("log", "-1", "--format=%an <%ae> %s", parcel.Branch); told != "The Owner <owner@example.com> Unfinished work on main [skip ci]" {
		t.Fatalf("the commit says %q", told)
	}
	if main := there.read("log", "--format=%s", "main"); main != "first" {
		t.Fatalf("the main branch has %q", main)
	}
	if after := fingerprint(t, b.folder); !maps.Equal(before, after) {
		t.Fatal("the push changed the folder")
	}
}

func TestABranchWithoutAFolderIsPushedAsItIs(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\n"})
	b.signIn()
	there := b.remote()
	b.git(b.folder, "switch", "-q", "-c", "fix/login")
	b.git(b.folder, "commit", "-q", "--allow-empty", "-m", "second")
	commit := strings.TrimSpace(b.git(b.folder, "rev-parse", "HEAD"))
	b.git(b.folder, "switch", "-q", "main")
	b.write("a.txt", "not of this branch\n")
	parcel := b.packed("fix/login")
	if err := b.program.Send(t.Context(), parcel); err != nil {
		t.Fatal(explained(err))
	}
	if parcel.Commits != 1 || len(parcel.Files) != 0 || there.read("rev-parse", "refs/heads/unfinished/fix/login-"+commit[:sealLetters]) != commit {
		t.Fatalf("the parcel is %+v", parcel)
	}
}

func TestAPushRunsNothingThatTheRepositoryNames(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\n"})
	there := b.remote()
	marker := filepath.Join(b.home, "ran")
	b.git(b.folder, "config", "credential.helper", "!touch "+marker+"; echo username=someone; echo password=a-password; true")
	b.git(b.folder, "config", "filter.own.clean", "touch "+marker)
	b.write(".git/hooks/pre-push", "#!/bin/sh\ntouch "+marker+"\n")
	if err := os.Chmod(filepath.Join(b.folder, ".git/hooks/pre-push"), 0o700); err != nil {
		t.Fatal(err)
	}
	b.write(".git/info/attributes", "*.own filter=own\n")
	b.write("a.own", "two\n")
	b.write("a.txt", "two\n")
	if err := b.program.Send(t.Context(), b.packed("")); !errors.Is(err, ErrSignedOut) {
		t.Fatalf("the push ended with %v", err)
	}
	there.isOpen = true
	if err := b.program.Send(t.Context(), b.packed("")); err != nil {
		t.Fatal(explained(err))
	}
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("a program of the repository ran")
	}
}

func TestAPushUsesTheSSHOfTheOwner(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\n"})
	there := b.remote()
	standIn := filepath.Join(b.home, "ssh")
	if err := executabletest.WriteFile(standIn, []byte("#!/bin/sh\nfor last; do :; done\nexec sh -c \"$last\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	forWork := filepath.Join(b.home, "for-work")
	b.git(b.home, "config", "--file", filepath.Join(b.home, ".gitconfig"), "includeIf.gitdir:"+b.folder+"/.path", forWork)
	b.git(b.home, "config", "--file", forWork, "core.sshCommand", standIn)
	b.git(b.home, "config", "--file", forWork, "ssh.variant", "ssh")
	b.git(b.folder, "config", "core.sshCommand", "false")
	b.git(b.folder, "remote", "set-url", "--push", "origin", "git@example.com:"+there.folder)
	b.write("a.txt", "two\n")
	parcel := b.packed("")
	if err := b.program.Send(t.Context(), parcel); err != nil {
		t.Fatal(explained(err))
	}
	if !strings.HasPrefix(parcel.Address, "example.com/") || there.read("show", parcel.Branch+":a.txt") != "two" {
		t.Fatalf("the parcel is %+v", parcel)
	}
}

func TestAPushNeverReplacesABranch(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\n"})
	b.signIn()
	there := b.remote()
	b.write("a.txt", "two\n")
	parcel := b.packed("")
	there.read("branch", parcel.Branch, "main")
	var refused *RefusedError
	if err := b.program.Send(t.Context(), parcel); !errors.As(err, &refused) {
		t.Fatalf("the push ended with %v", err)
	}
	if there.read("rev-parse", parcel.Branch) != there.read("rev-parse", "main") {
		t.Fatal("the branch was replaced")
	}
}

func TestALoginThatWaitsEndsWithAllItStarted(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\n"})
	b.remote()
	helper := filepath.Join(b.home, "helper")
	b.git(b.home, "config", "--file", filepath.Join(b.home, ".gitconfig"), "--add", "credential.helper", "!echo $$ > "+helper+"; exec sleep 60 #")
	b.write("a.txt", "two\n")
	parcel := b.packed("")
	b.program.signInPatience = 2 * time.Second
	began := time.Now()
	if err := b.program.Send(t.Context(), parcel); !errors.Is(err, ErrLoginWaits) {
		t.Fatalf("the push ended with %v", err)
	}
	if took := clock.Since(began); took > 20*time.Second {
		t.Fatalf("it waited for %s", took)
	}
	content, err := os.ReadFile(helper)
	if err != nil {
		t.Fatal(err)
	}
	id, err := strconv.Atoi(strings.TrimSpace(string(content)))
	if err != nil {
		t.Fatal(err)
	}
	until.True(t, "the end of the helper", func() bool { return syscall.Kill(id, 0) != nil })
}

func TestARemoteThatRefusesSaysWhy(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\n"})
	b.signIn()
	there := b.remote()
	hook := filepath.Join(there.folder, "hooks", "pre-receive")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\necho 'error: This place is full.' >&2\nexit 1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(hook, 0o700); err != nil {
		t.Fatal(err)
	}
	b.write("a.txt", "two\n")
	var refused *RefusedError
	if err := b.program.Send(t.Context(), b.packed("")); !errors.As(err, &refused) || refused.Reason != "This place is full." {
		t.Fatalf("the push ended with %v, %+v", err, refused)
	}
	b.git(b.folder, "remote", "set-url", "origin", "http://127.0.0.1:1/shop.git")
	if err := b.program.Send(t.Context(), b.packed("")); !errors.Is(err, ErrUnreachable) {
		t.Fatalf("the push ended with %v", err)
	}
}

func TestSomeWorkCannotBePushed(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.repository(map[string]string{"a.txt": "one\n"})
	b.write("a.txt", "two\n")
	if _, err := b.pack(""); !errors.Is(err, ErrNoRemote) {
		t.Fatalf("without a remote it ends with %v", err)
	}
	b.git(b.folder, "remote", "add", "origin", b.home)
	if _, err := b.pack(""); !errors.Is(err, ErrAddress) {
		t.Fatalf("with a folder as remote it ends with %v", err)
	}
	b.git(b.folder, "remote", "set-url", "origin", "https://someone:hidden@example.com/someone/shop.git")
	if parcel := b.packed(""); parcel.Address != "example.com/someone/shop" {
		t.Fatalf("the address is %q", parcel.Address)
	}
	b.git(b.folder, "update-ref", "refs/remotes/origin/main", "main")
	b.git(b.folder, "checkout", "-q", "--", ".")
	b.write("id_ed25519", "a key\n")
	if parcel, err := b.pack(""); !errors.Is(err, ErrAllSent) || len(parcel.Omitted) != 1 {
		t.Fatalf("with only a key it ends with %v, %+v", err, parcel)
	}
	if _, err := b.pack("nowhere"); !errors.Is(err, ErrNoBranch) {
		t.Fatalf("without the branch it ends with %v", err)
	}
}
