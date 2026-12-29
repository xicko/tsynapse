package main

import (
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/ownerkey"
	"github.com/xicko/tsynapse/server/internal/ownerkey/ownerkeytest"
)

type madeUpAccount struct {
	ownerkey.Place
	ways []string
}

func (a madeUpAccount) See(path string) (ownerkey.Found, error) { return a.Look(path) }

func (madeUpAccount) Name() string { return "me" }

func (a madeUpAccount) WaysToRoot() ([]string, error) { return a.ways, nil }

func ownerKeyCommand(t *testing.T, folder string, user int, answer string, arguments ...string) (string, error) {
	t.Helper()
	return commandOnComputer(t, madeUpAccount{Place: ownerkeytest.Place(folder, user)}, answer, arguments...)
}

func commandOnComputer(t *testing.T, node madeUpAccount, answer string, arguments ...string) (string, error) {
	t.Helper()
	var said strings.Builder
	keys := ownerKeys{place: node.Place, accountOf: func(string) (account, error) { return node, nil }}
	err := keys.change(arguments, strings.NewReader(answer), &said)
	return said.String(), err
}

func givenKey(t *testing.T) (given string, key ownerkey.PublicKey) {
	t.Helper()
	key = ownerkeytest.NewPhone(t).Key
	return base64.StdEncoding.EncodeToString(key.Encoded()), key
}

func TestOnlyTheSameCodeAllowsAKey(t *testing.T) {
	t.Parallel()
	folder := ownerkeytest.Folder(t)
	key := ownerkeytest.NewPhone(t).Key
	given := base64.StdEncoding.EncodeToString(key.Encoded())
	for name, answer := range map[string]string{"no": "no\n", "only enter": "\n", "nobody": "", "a letter": "y\n"} {
		if _, err := ownerKeyCommand(t, folder, ownerkeytest.Administrator, answer, "--allow", given); !errors.Is(err, errOtherCode) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := ownerKeyCommand(t, folder, ownerkeytest.SomeUser, ""); !errors.Is(err, ownerkey.ErrNotAllowed) {
		t.Errorf("a no allowed something: %v", err)
	}
	said, err := ownerKeyCommand(t, folder, ownerkeytest.Administrator, "yes\n", "--allow", given)
	if err != nil || !strings.Contains(said, key.Code()) || !strings.Contains(said, "The user me runs tsynapse here.") {
		t.Fatalf("%q, %v", said, err)
	}
	if listed, err := ownerKeyCommand(t, folder, ownerkeytest.SomeUser, ""); err != nil || listed != key.Code()+"\n" {
		t.Errorf("%q, %v", listed, err)
	}
}

func TestForgettingTakesEveryKeyAway(t *testing.T) {
	t.Parallel()
	folder := ownerkeytest.Folder(t)
	given := base64.StdEncoding.EncodeToString(ownerkeytest.NewPhone(t).Key.Encoded())
	if _, err := ownerKeyCommand(t, folder, ownerkeytest.Administrator, "yes\n", "--allow", given); err != nil {
		t.Fatal(err)
	}
	if _, err := ownerKeyCommand(t, folder, ownerkeytest.SomeUser, "", "--forget"); !errors.Is(err, ownerkey.ErrNeedsAdministrator) {
		t.Errorf("without sudo: %v", err)
	}
	if _, err := ownerKeyCommand(t, folder, ownerkeytest.Administrator, "", "--forget"); err != nil {
		t.Fatal(err)
	}
	if _, err := ownerKeyCommand(t, folder, ownerkeytest.SomeUser, ""); !errors.Is(err, ownerkey.ErrNotAllowed) {
		t.Errorf("a key is still allowed: %v", err)
	}
}

func TestAKeyIsAskedAboutOnlyWhenItCanBeAllowed(t *testing.T) {
	t.Parallel()
	given := base64.StdEncoding.EncodeToString(ownerkeytest.NewPhone(t).Key.Encoded())
	said, err := ownerKeyCommand(t, ownerkeytest.Folder(t), ownerkeytest.SomeUser, "yes\n", "--allow", given)
	if !errors.Is(err, ownerkey.ErrNeedsAdministrator) || said != "" {
		t.Errorf("without sudo: %q, %v", said, err)
	}
	for name, wrong := range map[string]string{"no key": "a2V5", "no base64": "?"} {
		said, err := ownerKeyCommand(t, ownerkeytest.Folder(t), ownerkeytest.Administrator, "yes\n", "--allow", wrong)
		if !errors.Is(err, ownerkey.ErrNoKey) || said != "" {
			t.Errorf("%s: %q, %v", name, said, err)
		}
	}
}

func TestEveryKeyThatWillCountIsShown(t *testing.T) {
	t.Parallel()
	folder := ownerkeytest.Folder(t)
	first, firstKey := givenKey(t)
	second, secondKey := givenKey(t)
	if _, err := ownerKeyCommand(t, folder, ownerkeytest.Administrator, "yes\n", "--allow", first); err != nil {
		t.Fatal(err)
	}
	said, err := ownerKeyCommand(t, folder, ownerkeytest.Administrator, "no\n", "--allow", second)
	if !errors.Is(err, errOtherCode) || !strings.Contains(said, secondKey.Code()+"  this key") || !strings.Contains(said, firstKey.Code()+"  allowed before") {
		t.Errorf("%q, %v", said, err)
	}
	said, err = ownerKeyCommand(t, folder, ownerkeytest.Administrator, "yes\n", "--allow", first)
	if err != nil || strings.Count(said, firstKey.Code()) != 1 {
		t.Errorf("%q, %v", said, err)
	}
}

func TestAKeyThatAnAgentPutThereIsNotKept(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(folder string) error{
		"the folder is open for others": func(folder string) error { return os.Chmod(folder, 0o777) },
		"the file is open for others":   func(folder string) error { return os.Chmod(filepath.Join(folder, "owner-keys.json"), 0o666) },
		"only an open folder is left": func(folder string) error {
			return errors.Join(os.Remove(filepath.Join(folder, "owner-keys.json")), os.Chmod(folder, 0o777))
		},
	} {
		folder := ownerkeytest.Folder(t)
		ofAgent, _ := givenKey(t)
		if _, err := ownerKeyCommand(t, folder, ownerkeytest.Administrator, "yes\n", "--allow", ofAgent); err != nil {
			t.Fatal(err)
		}
		if err := change(filepath.Join(folder, "tsynapse")); err != nil {
			t.Fatal(err)
		}
		ofOwner, _ := givenKey(t)
		said, err := ownerKeyCommand(t, folder, ownerkeytest.Administrator, "yes\n", "--allow", ofOwner)
		if !errors.Is(err, ownerkey.ErrWritable) || said != "" || strings.Count(err.Error(), "--forget") != 2 {
			t.Errorf("%s: %q, %v", name, said, err)
		}
		written, err := os.ReadFile(filepath.Join(folder, "tsynapse", "owner-keys.json"))
		if err != nil && !errors.Is(err, os.ErrNotExist) || strings.Contains(string(written), ofOwner) {
			t.Errorf("%s: the key was added: %v", name, err)
		}
	}
}

func TestNoKeyIsAllowedWhereAnAgentCanBecomeRoot(t *testing.T) {
	t.Parallel()
	node := madeUpAccount{Place: ownerkeytest.Place(ownerkeytest.Folder(t), ownerkeytest.Administrator), ways: []string{"first way", "second way"}}
	given, _ := givenKey(t)
	said, err := commandOnComputer(t, node, "yes\n", "--allow", given)
	if !errors.Is(err, errOpenRoot) || said != "" || !strings.Contains(err.Error(), "first way") || !strings.Contains(err.Error(), "second way") {
		t.Errorf("%q, %v", said, err)
	}
	if _, err := commandOnComputer(t, node, "yes\n", "--accept-risk", "--allow", given); err != nil {
		t.Errorf("the owner accepted it: %v", err)
	}
}

func TestAKeyForStepsSaysWhatItGuardsAndEndsAlone(t *testing.T) {
	t.Parallel()
	folder := ownerkeytest.Folder(t)
	given, _ := givenKey(t)
	run := func(answer string, arguments ...string) (string, error) {
		return ownerKeyCommand(t, folder, ownerkeytest.Administrator, answer, arguments...)
	}
	if _, err := run("yes\n", "--allow", given, "--for", "nothing"); !errors.Is(err, errPurpose) {
		t.Fatalf("another purpose: %v", err)
	}
	if said, err := run("yes\n", "--allow", given); err != nil || strings.Contains(said, "mistakes") {
		t.Fatalf("%q, %v", said, err)
	}
	said, err := run("yes\n", "--allow", given, "--for", "steps")
	if err != nil || !strings.Contains(said, "guards against mistakes") || !strings.Contains(said, `Codex works in "edit"`) {
		t.Fatalf("%q, %v", said, err)
	}
	if _, err := run("", "--forget", "--for", "steps"); err != nil {
		t.Fatal(err)
	}
	node := ownerkeytest.Place(folder, ownerkeytest.SomeUser)
	if _, err := node.KeysFor(ownerkey.WithoutChecks); err != nil || node.IsOn(ownerkey.DangerousStep) {
		t.Errorf("the other permission is gone, or the protection is still on: %v", err)
	}
}
