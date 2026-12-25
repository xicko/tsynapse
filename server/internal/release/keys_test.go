package release_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/release"
	"github.com/xicko/tsynapse/server/internal/release/releasetest"
)

func listOf(t *testing.T, keys ...releasetest.Key) release.KeyList {
	t.Helper()
	names := make([]string, 0, len(keys))
	for _, key := range keys {
		names = append(names, key.Public)
	}
	list, err := release.ReadKeys(strings.Join(names, ","))
	if err != nil {
		t.Fatal(err)
	}
	return list
}

func TestAKnownKeyNamesTheNextOnes(t *testing.T) {
	t.Parallel()
	first, second, third, stranger := releasetest.NewKey(t), releasetest.NewKey(t), releasetest.NewKey(t), releasetest.NewKey(t)
	adds := first.SignKeys(t, 1, first, second)
	drops := second.SignKeys(t, 2, second)
	goesOn := second.SignKeys(t, 3, third)
	changed := adds
	changed.Statement = strings.Replace(changed.Statement, `"number":1`, `"number":9`, 1)
	asRelease := first.Sign(t, release.Release{Version: "2.0.0", BuiltAt: 1})
	for name, test := range map[string]struct {
		known  release.KeyList
		lists  []release.Signed
		number int64
		want   []releasetest.Key
	}{
		"no list":                              {listOf(t, first), nil, 0, []releasetest.Key{first}},
		"a second key":                         {listOf(t, first), []release.Signed{adds}, 1, []releasetest.Key{first, second}},
		"every list that was missed":           {listOf(t, first), []release.Signed{adds, drops, goesOn}, 3, []releasetest.Key{third}},
		"installed in the middle":              {listOf(t, second), []release.Signed{adds, drops, goesOn}, 3, []releasetest.Key{third}},
		"installed with the newest key":        {listOf(t, third), []release.Signed{adds, drops, goesOn}, 0, []releasetest.Key{third}},
		"a list is missing on the way":         {listOf(t, first), []release.Signed{drops, goesOn}, 0, []releasetest.Key{first}},
		"a list of a stranger":                 {listOf(t, first), []release.Signed{stranger.SignKeys(t, 1, stranger)}, 0, []releasetest.Key{first}},
		"a list of a key that was dropped":     {listOf(t, first), []release.Signed{adds, drops, first.SignKeys(t, 4, first)}, 2, []releasetest.Key{second}},
		"an older list":                        {listOf(t, first), []release.Signed{first.SignKeys(t, 5, first), first.SignKeys(t, 4, first, stranger)}, 5, []releasetest.Key{first}},
		"another list with the same number":    {listOf(t, first), []release.Signed{adds, first.SignKeys(t, 1, stranger)}, 1, []releasetest.Key{first, second}},
		"a list that was changed":              {listOf(t, first), []release.Signed{changed}, 0, []releasetest.Key{first}},
		"a list without a key":                 {listOf(t, first), []release.Signed{first.SignKeys(t, 1)}, 0, []releasetest.Key{first}},
		"a list without a number":              {listOf(t, first), []release.Signed{first.SignKeys(t, 0, second)}, 0, []releasetest.Key{first}},
		"the signature of a release":           {listOf(t, first), []release.Signed{asRelease}, 0, []releasetest.Key{first}},
		"a list without a signature":           {listOf(t, first), []release.Signed{{Statement: adds.Statement}}, 0, []releasetest.Key{first}},
		"a bad list does not hold up the next": {listOf(t, first), []release.Signed{{}, stranger.SignKeys(t, 1, stranger), adds}, 1, []releasetest.Key{first, second}},
	} {
		got := test.known.Follow(test.lists)
		if want := listOf(t, test.want...); got.Number != test.number || got.String() != want.String() {
			t.Errorf("%s: list %d with %s, want list %d with %s", name, got.Number, got, test.number, want)
		}
	}
}

func TestEveryKeyOfTheListOpensARelease(t *testing.T) {
	t.Parallel()
	first, second, stranger := releasetest.NewKey(t), releasetest.NewKey(t), releasetest.NewKey(t)
	known := listOf(t, first, second)
	described := release.Release{Version: "2.0.0", BuiltAt: 1}
	for _, key := range []releasetest.Key{first, second} {
		if opened, err := key.Sign(t, described).Open(known.Keys...); err != nil || opened.Version != described.Version {
			t.Errorf("Open() = %+v, %v", opened, err)
		}
	}
	list := first.SignKeys(t, 1, first)
	for name, signed := range map[string]release.Signed{"a stranger": stranger.Sign(t, described), "a list of keys": list} {
		if _, err := signed.Open(known.Keys...); !errors.Is(err, release.ErrOtherKey) {
			t.Errorf("%s: Open() = %v", name, err)
		}
	}
}

func TestOnlyKeysAreRead(t *testing.T) {
	t.Parallel()
	key := releasetest.NewKey(t).Public
	for _, text := range []string{"", ",", key + ",", key + ", " + key, key + ",YWJj", strings.Join(slices.Repeat([]string{key}, 9), ",")} {
		if list, err := release.ReadKeys(text); err == nil {
			t.Errorf("ReadKeys(%q) = %v", text, list)
		}
	}
}
