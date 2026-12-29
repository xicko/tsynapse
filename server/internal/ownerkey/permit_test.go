package ownerkey_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/xicko/tsynapse/server/internal/ownerkey"
	"github.com/xicko/tsynapse/server/internal/ownerkey/ownerkeytest"
)

func placeIn(folder string, user int) ownerkey.Place { return ownerkeytest.Place(folder, user) }

func changed(place ownerkey.Place, path string, change func(*ownerkey.Found)) ownerkey.Place {
	look := place.Look
	place.Look = func(asked string) (ownerkey.Found, error) {
		found, err := look(asked)
		if err == nil && asked == path {
			change(&found)
		}
		return found, err
	}
	return place
}

func allow(t *testing.T, folder string, key ownerkey.PublicKey, action string) {
	t.Helper()
	if err := placeIn(folder, ownerkeytest.Administrator).Allow(key, action); err != nil {
		t.Fatal(err)
	}
}

func TestOnlyWhatAnAdministratorWroteAllowsAKey(t *testing.T) {
	t.Parallel()
	folder := ownerkeytest.Folder(t)
	owner := ownerkeytest.NewPhone(t).Key
	allow(t, folder, owner, action)
	file := placeIn(folder, ownerkeytest.SomeUser).File
	keys, err := placeIn(folder, ownerkeytest.SomeUser).KeysFor(action)
	if err != nil || len(keys) != 1 || keys[0].Code() != owner.Code() {
		t.Fatalf("%v, %v", keys, err)
	}

	anybody := func(found *ownerkey.Found) { found.Mode |= 0o002 }
	group := func(found *ownerkey.Found) { found.Mode |= 0o020 }
	owned := func(found *ownerkey.Found) { found.Owner = ownerkeytest.SomeUser }
	listed := func(found *ownerkey.Found) { found.Writable = true }
	link := func(found *ownerkey.Found) { found.Mode = fs.ModeSymlink | 0o777 }
	for _, path := range []string{file, filepath.Dir(file), folder, filepath.Dir(folder), string(filepath.Separator)} {
		for name, change := range map[string]func(*ownerkey.Found){
			"everybody may write": anybody, "its group may write": group, "the node owns it": owned,
			"a list of rights lets the node write": listed, "it is a link": link,
		} {
			place := changed(placeIn(folder, ownerkeytest.SomeUser), path, change)
			if keys, err := place.KeysFor(action); !errors.Is(err, ownerkey.ErrWritable) || keys != nil {
				t.Errorf("%s: %s: %v, %v", path, name, keys, err)
			}
		}
	}
	if _, err := placeIn(folder, ownerkeytest.Administrator).KeysFor(action); !errors.Is(err, ownerkey.ErrAdministrator) {
		t.Errorf("a node that is an administrator: %v", err)
	}
}

func TestAKeyIsAllowedForOneActionAndNotForOthers(t *testing.T) {
	t.Parallel()
	folder := ownerkeytest.Folder(t)
	first, second := ownerkeytest.NewPhone(t).Key, ownerkeytest.NewPhone(t).Key
	place := placeIn(folder, ownerkeytest.SomeUser)
	if _, err := place.KeysFor(action); !errors.Is(err, ownerkey.ErrNotAllowed) {
		t.Errorf("without a file: %v", err)
	}
	allow(t, folder, first, action)
	allow(t, folder, first, action)
	allow(t, folder, first, "test.other")
	allow(t, folder, second, "test.other")
	for name, want := range map[string]int{action: 1, "test.other": 2} {
		if keys, err := place.KeysFor(name); err != nil || len(keys) != want {
			t.Errorf("%s: %v, %v", name, keys, err)
		}
	}
	if _, err := place.KeysFor("test.third"); !errors.Is(err, ownerkey.ErrNotAllowed) {
		t.Errorf("an action that nobody allowed: %v", err)
	}
	if err := placeIn(folder, ownerkeytest.Administrator).ForgetAll(); err != nil {
		t.Fatal(err)
	}
	if _, err := place.KeysFor(action); !errors.Is(err, ownerkey.ErrNotAllowed) {
		t.Errorf("after all were forgotten: %v", err)
	}
}

func TestTheNodeCannotChangeTheKeys(t *testing.T) {
	t.Parallel()
	folder := ownerkeytest.Folder(t)
	place := placeIn(folder, ownerkeytest.SomeUser)
	if err := place.Allow(ownerkeytest.NewPhone(t).Key, action); !errors.Is(err, ownerkey.ErrNeedsAdministrator) {
		t.Errorf("allow: %v", err)
	}
	if err := place.ForgetAll(); !errors.Is(err, ownerkey.ErrNeedsAdministrator) {
		t.Errorf("forget: %v", err)
	}
	if _, err := os.Stat(filepath.Dir(place.File)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("something was written: %v", err)
	}
}

func TestAFileThatCannotBeReadAllowsNothing(t *testing.T) {
	t.Parallel()
	folder := ownerkeytest.Folder(t)
	allow(t, folder, ownerkeytest.NewPhone(t).Key, action)
	place := placeIn(folder, ownerkeytest.SomeUser)
	for name, content := range map[string]string{
		"nothing": "", "a half": `{"keys":[{"key":`, "another key": `{"keys":[{"key":"a2V5","for":["test.action"]}]}`,
	} {
		if err := os.WriteFile(place.File, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if keys, err := place.KeysFor(action); err == nil || keys != nil {
			t.Errorf("%s: %v, %v", name, keys, err)
		}
	}
}

func TestTheRealOwnersAreRead(t *testing.T) {
	t.Parallel()
	place, err := ownerkey.ThisComputer()
	if errors.Is(err, ownerkey.ErrNoPlace) {
		return
	}
	folder := ownerkeytest.Folder(t)
	found, err := place.Look(folder)
	if err != nil || !found.Mode.IsDir() || !found.Writable || int(found.Owner) != os.Getuid() {
		t.Errorf("%+v, %v", found, err)
	}
	if _, err := place.Look(filepath.Join(folder, "missing")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a file that is not there: %v", err)
	}
}

func TestAnActionIsOnUntilItsLastKeyIsForgotten(t *testing.T) {
	t.Parallel()
	folder := ownerkeytest.Folder(t)
	owner, other := ownerkeytest.NewPhone(t).Key, ownerkeytest.NewPhone(t).Key
	node, administrator := placeIn(folder, ownerkeytest.SomeUser), placeIn(folder, ownerkeytest.Administrator)
	if err := administrator.Forget(action); err != nil || node.IsOn(action) {
		t.Fatalf("without a file: %v", err)
	}
	allow(t, folder, owner, "test.other")
	if node.IsOn(action) {
		t.Error("a key for something else turned it on")
	}
	allow(t, folder, owner, action)
	allow(t, folder, other, action)
	if !node.IsOn(action) || administrator.IsOn(action) {
		t.Error("it is not on, or it is on for an administrator")
	}
	if err := node.Forget(action); !errors.Is(err, ownerkey.ErrNeedsAdministrator) || !node.IsOn(action) {
		t.Errorf("without sudo: %v", err)
	}
	if err := administrator.Forget(action); err != nil || node.IsOn(action) {
		t.Errorf("after it was forgotten: %v", err)
	}
	if keys, err := node.KeysFor("test.other"); err != nil || len(keys) != 1 || keys[0].Code() != owner.Code() {
		t.Errorf("the key for something else: %v, %v", keys, err)
	}
	if err := os.WriteFile(node.File, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !node.IsOn(action) {
		t.Error("a file that cannot be read turned it off")
	}
}
