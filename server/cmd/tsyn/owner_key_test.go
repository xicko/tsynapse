package main

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/ownerkey"
	"github.com/xicko/tsynapse/server/internal/ownerkey/ownerkeytest"
)

func ownerKeyCommand(t *testing.T, folder string, user int, answer string, arguments ...string) (string, error) {
	t.Helper()
	var said strings.Builder
	err := changeOwnerKeys(ownerkeytest.Place(folder, user), arguments, strings.NewReader(answer), &said)
	return said.String(), err
}

func TestOnlyTheSameCodeAllowsAKey(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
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
	if err != nil || !strings.Contains(said, key.Code()) {
		t.Fatalf("%q, %v", said, err)
	}
	if listed, err := ownerKeyCommand(t, folder, ownerkeytest.SomeUser, ""); err != nil || listed != key.Code()+"\n" {
		t.Errorf("%q, %v", listed, err)
	}
}

func TestForgettingTakesEveryKeyAway(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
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
	said, err := ownerKeyCommand(t, t.TempDir(), ownerkeytest.SomeUser, "yes\n", "--allow", given)
	if !errors.Is(err, ownerkey.ErrNeedsAdministrator) || said != "" {
		t.Errorf("without sudo: %q, %v", said, err)
	}
	for name, wrong := range map[string]string{"no key": "a2V5", "no base64": "?"} {
		said, err := ownerKeyCommand(t, t.TempDir(), ownerkeytest.Administrator, "yes\n", "--allow", wrong)
		if !errors.Is(err, ownerkey.ErrNoKey) || said != "" {
			t.Errorf("%s: %q, %v", name, said, err)
		}
	}
}
