package servers

import (
	"errors"
	"io"
	"io/fs"
	"maps"
	"strings"
	"testing"
)

type neverReplaces struct {
	Session

	files   map[string]string
	refuses string
}

func (n neverReplaces) Rename(from, to string) error {
	if _, isTaken := n.files[to]; isTaken || from == n.refuses {
		return fs.ErrPermission
	}
	n.files[to] = n.files[from]
	delete(n.files, from)
	return nil
}

func (n neverReplaces) Remove(path string, _ bool) error {
	delete(n.files, path)
	return nil
}

func TestAServerThatNeverReplacesLosesNoFile(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		refuses string
		want    map[string]string
	}{
		"in two steps":          {"", map[string]string{"a": "new", "a.old": "of the owner"}},
		"the first step fails":  {"a", map[string]string{"part": "new", "a": "old", "a.old": "of the owner"}},
		"the second step fails": {"part", map[string]string{"part": "new", "a": "old", "a.old": "of the owner"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			server := neverReplaces{files: map[string]string{"part": "new", "a": "old", "a.old": "of the owner"}, refuses: test.refuses}
			err := replaceInSteps(server, "part", "a", "aside")
			if !maps.Equal(server.files, test.want) || (test.refuses == "") != (err == nil) || err != nil && !errors.Is(err, fs.ErrPermission) {
				t.Errorf("the server has %v after %v", server.files, err)
			}
		})
	}
}

func TestAPartThatEndsEarlyIsACut(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		length int64
		want   string
		isCut  bool
	}{{4, "0123", false}, {10, "0123456789", false}, {11, "0123456789", true}} {
		got, err := io.ReadAll(Whole(io.NopCloser(strings.NewReader("0123456789")), test.length))
		if string(got) != test.want || errors.Is(err, ErrUnreachable) != test.isCut || !test.isCut && err != nil {
			t.Errorf("%d bytes are %q, %v", test.length, got, err)
		}
	}
}
