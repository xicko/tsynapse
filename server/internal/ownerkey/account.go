package ownerkey

import (
	"errors"
	"os"
	"os/user"
)

const (
	sudoPutsHere = "SUDO_UID"
)

var (
	ErrWhichUser = errors.New("say with --user which user runs tsynapse here")
	ErrIsRoot    = errors.New("tsynapse runs as root here, so no key can protect anything")
)

type Account struct {
	user *user.User
}

func (a Account) Name() string { return a.user.Username }

func AccountNamed(name string) (Account, error) {
	var found *user.User
	var err error
	if putBySudo := os.Getenv(sudoPutsHere); name != "" {
		found, err = user.Lookup(name)
	} else if putBySudo != "" {
		found, err = user.LookupId(putBySudo)
	} else {
		return Account{}, ErrWhichUser
	}
	if err != nil {
		return Account{}, errors.Join(ErrWhichUser, err)
	}
	if found.Uid == "0" {
		return Account{}, ErrIsRoot
	}
	return Account{user: found}, nil
}
