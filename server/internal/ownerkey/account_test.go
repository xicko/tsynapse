//go:build darwin || linux

package ownerkey

import (
	"errors"
	"os"
	"os/user"
	"path/filepath"
	"testing"
)

func TestSudoWithoutAPasswordIsNoticed(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		rights string
		isFree bool
	}{
		"everything":          {"User me may run the following commands on desk:\n    (ALL : ALL) NOPASSWD: ALL\n", true},
		"one command":         {"    (ALL) ALL\n    (root) NOPASSWD: /usr/bin/systemctl\n", true},
		"a setting":           {"Matching Defaults entries for me on desk:\n    env_reset, !authenticate\n", true},
		"a group":             {"    env_reset, exempt_group=staff\n", true},
		"the usual":           {"Matching Defaults entries for me on desk:\n    env_reset, use_pty\n\n    (ALL : ALL) ALL\n", false},
		"with a password":     {"    (ALL) PASSWD: ALL\n", false},
		"no rights at all":    {"User me is not allowed to run sudo on desk.\n", false},
		"nothing was printed": {"", false},
	} {
		if isFree := asksForNoPassword(test.rights); isFree != test.isFree {
			t.Errorf("%s: %t", name, isFree)
		}
	}
}

func TestAnAccountSeesWhatItMayWrite(t *testing.T) {
	t.Parallel()
	me, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	if me.Uid == "0" {
		return
	}
	account, err := AccountNamed(me.Username)
	if err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(t.TempDir(), "with a space")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	for path, isWritable := range map[string]bool{folder: true, "/": false, "/etc": false} {
		if found, err := account.See(path); err != nil || found.Writable != isWritable {
			t.Errorf("%s: %+v, %v", path, found, err)
		}
	}
	if _, err := account.See(filepath.Join(folder, "missing")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a file that is not there: %v", err)
	}
	if names, err := account.groupNames(); err != nil || len(names) == 0 {
		t.Errorf("%v, %v", names, err)
	}
}

func TestTheUserOfTheNodeIsKnown(t *testing.T) {
	for _, test := range []struct {
		putBySudo, name string
		want            error
	}{
		{"", "", ErrWhichUser}, {"0", "", ErrIsRoot}, {"", "root", ErrIsRoot}, {"", "nobody has this name", ErrWhichUser},
	} {
		t.Setenv(sudoPutsHere, test.putBySudo)
		if _, err := AccountNamed(test.name); !errors.Is(err, test.want) {
			t.Errorf("%+v: %v", test, err)
		}
	}
	t.Setenv(sudoPutsHere, "0")
	me, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(sudoPutsHere, me.Uid)
	if found, err := AccountNamed(""); me.Uid != "0" && (err != nil || found.user.Uid != me.Uid) {
		t.Errorf("%+v, %v", found, err)
	}
}
