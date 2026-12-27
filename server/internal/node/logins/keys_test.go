package logins

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	publicKey   = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIAABAgMEBQYHCAkKCwwNDg8QERITFBUWFxgZGhscHR4f"
	fingerprint = "SHA256:ZkAslGjFiUHdGf/WUL8rQvkib4PTvQatUV0OUQSncCA"
)

func TestTheKeyOfALoginComesFromTheLineOfItsProcess(t *testing.T) {
	t.Parallel()
	const accepted = "Accepted publickey for sam from 203.0.113.9 port 40324 ssh2: ED25519 " + fingerprint
	at := time.Unix(1_800_000_000, 0).UTC()
	seen := session{login: nodelink.Login{Service: nodelink.LoginSSH, Address: netip.MustParseAddr("203.0.113.9"), At: at}, process: 113}
	tests := map[string]struct {
		line string
		want string
	}{
		"a key":                        {line: accepted, want: fingerprint},
		"another address":              {line: strings.Replace(accepted, "203.0.113.9", "203.0.113.8", 1)},
		"a password":                   {line: "Accepted password for sam from 203.0.113.9 port 40324 ssh2"},
		"a certificate":                {line: accepted + " ID sam (serial 0) CA ED25519 " + fingerprint},
		"a name that looks like a key": {line: "Invalid user " + accepted},
	}
	for name, test := range tests {
		var asked []string
		keeper := keeping(nil, func(_ context.Context, arguments []string, each func(line []byte)) error {
			asked = arguments
			each(fmt.Appendf(nil, `{"MESSAGE":%q}`, test.line))
			return nil
		}, slog.New(slog.DiscardHandler))
		if got := keeper.withKey(t.Context(), seen); got.Key != test.want || got.Address != seen.login.Address || !got.At.Equal(at) {
			t.Errorf("%s: the login is %+v, want the key %q", name, got, test.want)
		}
		if !slices.Contains(asked, "_PID=113") || !slices.Contains(asked, "--since=@1799999940") || !slices.Contains(asked, "_UID=0") {
			t.Errorf("%s: asked for %q", name, asked)
		}
	}
}

func TestALineThatIsNotWrittenYetIsReadASecondLater(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		seen := session{login: loginAt(1, "203.0.113.9"), process: 7}
		var asked int
		var failure error
		keeper := keeping(nil, func(_ context.Context, _ []string, each func(line []byte)) error {
			if asked++; asked == 2 {
				each(fmt.Appendf(nil, `{"MESSAGE":"Accepted publickey for sam from 203.0.113.9 port 1 ssh2: RSA %s"}`, fingerprint))
			}
			return failure
		}, slog.New(slog.DiscardHandler))
		if got := keeper.withKey(t.Context(), seen); got.Key != "" || asked != 1 {
			t.Errorf("without the journal it was asked %d times, and the key is %q", asked, got.Key)
		}
		asked, keeper.sees.FailedLogins = 0, true
		if got := keeper.withKey(t.Context(), seen); got.Key != fingerprint {
			t.Errorf("the key is %q", got.Key)
		}
		asked, failure = 1, errors.New("no journal")
		if got := keeper.withKey(t.Context(), seen); got.Key != "" {
			t.Errorf("a journal that failed has the key %q", got.Key)
		}
	})
}

func TestOnlyKeysWithTheirPrivateHalfAreOwn(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	for name, content := range map[string]string{
		"id_ed25519":      "never read",
		"id_ed25519.pub":  publicKey + " sam@desk\n",
		"copy":            "never read",
		"copy.pub":        publicKey,
		"friend.pub":      strings.Replace(publicKey, "AABAgM", "AABAgQ", 1),
		"broken":          "never read",
		"broken.pub":      "ssh-ed25519 not-base64",
		"other":           "never read",
		"other.pub":       "ssh-rsa " + strings.Fields(publicKey)[1],
		"empty":           "",
		"empty.pub":       "",
		"authorized_keys": publicKey,
	} {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(folder, "folder.pub"), 0o700); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if err := errors.Join(os.Symlink("id_ed25519", filepath.Join(folder, "linked")), os.Symlink("id_ed25519.pub", filepath.Join(folder, "linked.pub"))); err != nil {
			t.Fatal(err)
		}
	}
	if got := keysIn(os.DirFS(folder)); !slices.Equal(got, []string{fingerprint}) {
		t.Errorf("the keys are %q", got)
	}
	if got := keysIn(os.DirFS(filepath.Join(folder, "missing"))); got == nil || len(got) != 0 {
		t.Errorf("without a folder the keys are %#v", got)
	}
	if got := keysIn(os.DirFS(filepath.Join(folder, "empty"))); got != nil {
		t.Errorf("a folder that cannot be read has the keys %#v", got)
	}
}
