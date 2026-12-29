package servers

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"github.com/skeema/knownhosts"
	"golang.org/x/crypto/ssh"

	"github.com/xicko/tsynapse/server/internal/node/servers/serverstest"
	"github.com/xicko/tsynapse/server/internal/until"
)

func serverAt(shown *serverstest.SFTP) Server {
	return Server{ID: "one", Kind: SFTP, Host: shown.Host, Port: shown.Port, Login: serverstest.Login, Password: serverstest.Password, Fingerprint: shown.Fingerprint}
}

func connectFrom(t *testing.T, home string, server Server) (*sftpSession, error) {
	t.Helper()
	address := net.JoinHostPort(server.Host, strconv.Itoa(server.Port))
	raw, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = raw.Close() })
	return shakeHands(raw, server, address, home)
}

func TestNoPasswordGoesToAServerThatNobodyTrusts(t *testing.T) {
	t.Parallel()
	shown := serverstest.ServeSFTP(t, t.TempDir())
	for name, trusted := range map[string]string{"unknown": "", "changed": "SHA256:another"} {
		server := serverAt(shown)
		server.Fingerprint = trusted
		_, err := connectFrom(t, t.TempDir(), server)
		var key *KeyError
		if !errors.As(err, &key) || key.Fingerprint != shown.Fingerprint || key.IsChanged != (trusted != "") {
			t.Errorf("%s: the answer is %v", name, err)
		}
	}
	if got := shown.Passwords(); len(got) != 0 {
		t.Errorf("the server got %d passwords", len(got))
	}
	if _, err := connectFrom(t, t.TempDir(), serverAt(shown)); err != nil {
		t.Errorf("a trusted server is refused: %v", err)
	}
}

func TestAServerThatSSHKnowsNeedsNoQuestion(t *testing.T) {
	t.Parallel()
	shown := serverstest.ServeSFTP(t, t.TempDir())
	other := serverstest.ServeSFTP(t, t.TempDir())
	address := net.JoinHostPort(shown.Host, strconv.Itoa(shown.Port))
	for name, step := range map[string]struct {
		key       ssh.PublicKey
		isTrusted bool
	}{"its own key": {shown.Key, true}, "another key": {other.Key, false}} {
		home := t.TempDir()
		if err := errors.Join(
			os.Mkdir(filepath.Join(home, ".ssh"), 0o700),
			os.WriteFile(filepath.Join(home, ".ssh", "known_hosts"), []byte(knownhosts.Line([]string{knownhosts.Normalize(address)}, step.key)+"\n"), 0o600),
		); err != nil {
			t.Fatal(err)
		}
		server := serverAt(shown)
		server.Fingerprint = ""
		_, err := connectFrom(t, home, server)
		var key *KeyError
		if step.isTrusted && err != nil || !step.isTrusted && (!errors.As(err, &key) || !key.IsChanged) {
			t.Errorf("%s: the answer is %v", name, err)
		}
	}
}

func TestTheKeyThatSSHWouldShowComesFirst(t *testing.T) {
	t.Parallel()
	for keyType, want := range map[string]string{"": ssh.KeyAlgoED25519, ssh.KeyAlgoED25519: ssh.KeyAlgoED25519, ssh.KeyAlgoECDSA256: ssh.KeyAlgoECDSA256, ssh.KeyAlgoRSA: ssh.KeyAlgoRSASHA512, "of tomorrow": ssh.KeyAlgoED25519} {
		all := newHostKey(Server{KeyType: keyType}, "attic:22", t.TempDir()).algorithms()
		if all[0] != want || len(all) != len(ssh.SupportedAlgorithms().HostKeys) {
			t.Errorf("after %q the keys are %q", keyType, all)
		}
	}
}

func TestWithoutAPasswordTheKeysOfTheAccountAreUsed(t *testing.T) {
	t.Setenv(agentSocket, "")
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	own, err := ssh.NewPublicKey(public)
	if err != nil {
		t.Fatal(err)
	}
	block, err := ssh.MarshalPrivateKey(private, "")
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	if err := errors.Join(os.Mkdir(filepath.Join(home, ".ssh"), 0o700), os.WriteFile(filepath.Join(home, ".ssh", "id_ed25519"), pem.EncodeToMemory(block), 0o600)); err != nil {
		t.Fatal(err)
	}
	server := serverAt(serverstest.ServeSFTP(t, t.TempDir(), own))
	server.Password = ""
	if _, err := connectFrom(t, home, server); err != nil {
		t.Errorf("the key of the account is refused: %v", err)
	}
	if _, err := connectFrom(t, t.TempDir(), server); !errors.Is(err, ErrLogin) {
		t.Errorf("without a key the answer is %v", err)
	}
}

func TestWhatKeepsAServerAwayIsTold(t *testing.T) {
	t.Parallel()
	shown := serverstest.ServeSFTP(t, t.TempDir())
	wrong := serverAt(shown)
	wrong.Password = "another"
	if _, err := Connect(t.Context(), wrong); !errors.Is(err, ErrLogin) {
		t.Errorf("a wrong password is %v", err)
	}
	silent, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = silent.Close() })
	hanging := serverAt(shown)
	address, _ := silent.Addr().(*net.TCPAddr)
	hanging.Port = address.Port
	ctx, cancel := context.WithCancel(t.Context())
	go func() {
		if one, err := silent.Accept(); err == nil {
			cancel()
			t.Cleanup(func() { _ = one.Close() })
		}
	}()
	if _, err := Connect(ctx, hanging); !errors.Is(err, ErrUnreachable) {
		t.Errorf("a server that says nothing is %v", err)
	}
	later := serverAt(shown)
	later.Kind = "gopher"
	if _, err := Connect(t.Context(), later); !errors.Is(err, ErrNewKind) {
		t.Errorf("an unknown kind is %v", err)
	}
}

func TestAConnectionIsSharedAndMadeAnew(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "a.txt"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	shown := serverstest.ServeSFTP(t, folder)
	pool := NewPool(Connect)
	t.Cleanup(pool.Close)
	look := func() error {
		session, done, err := pool.Use(t.Context(), serverAt(shown))
		if err != nil {
			return err
		}
		defer done()
		found, err := session.List(t.Context(), session.Root())
		if err == nil && (len(found) != 1 || found[0].Name() != "a.txt") {
			t.Errorf("the folder has %d entries", len(found))
		}
		return err
	}
	if err := errors.Join(look(), look()); err != nil {
		t.Fatal(err)
	}
	if count := shown.HangUp(); count != 1 {
		t.Errorf("the pool made %d connections, want 1", count)
	}
	until.True(t, "a new connection", func() bool { return look() == nil })
	pool.Close()
	if err := look(); !errors.Is(err, ErrUnreachable) {
		t.Errorf("a closed pool answers %v", err)
	}
	if got := shown.Passwords(); !slices.Equal(got, []string{serverstest.Password, serverstest.Password}) {
		t.Errorf("the server was asked with %d passwords", len(got))
	}
}

func TestAChangedServerGetsAConnectionOfItsOwn(t *testing.T) {
	t.Parallel()
	before, after := serverstest.ServeSFTP(t, t.TempDir()), serverstest.ServeSFTP(t, t.TempDir())
	pool := NewPool(Connect)
	t.Cleanup(pool.Close)
	use := func(shown *serverstest.SFTP) Session {
		t.Helper()
		session, done, err := pool.Use(t.Context(), serverAt(shown))
		if err != nil {
			t.Fatal(err)
		}
		done()
		return session
	}
	pool.Drop("one")
	old := use(before)
	if use(after) == old || len(after.Passwords()) != 1 {
		t.Error("the changed server got the old connection")
	}
	pool.Drop("one")
	if use(before) == old || use(after) == old {
		t.Error("a connection goes on after the server was dropped")
	}
}
