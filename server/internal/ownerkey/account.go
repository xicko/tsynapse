package ownerkey

import (
	"errors"
	"os"
	"os/user"
	"slices"
	"strings"
)

const (
	sudoPutsHere   = "SUDO_UID"
	throughSudo    = "sudo asks this user for no password, at least for some commands"
	throughWindows = "in WSL every program becomes root with \"wsl.exe -u root\""
	throughGroup   = "this user is in the group %s, whose members can become root without a password"
)

var (
	ErrWhichUser = errors.New("say with --user which user runs tsynapse here")
	ErrIsRoot    = errors.New("tsynapse runs as root here, so no key can protect anything")

	groupsLikeRoot    = []string{"disk", "docker", "incus-admin", "lxd"}
	signsOfNoPassword = []string{"NOPASSWD:", "!authenticate", "exempt_group"}
)

type Account struct {
	user *user.User
}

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

func asksForNoPassword(rights string) bool {
	return slices.ContainsFunc(signsOfNoPassword, func(sign string) bool { return strings.Contains(rights, sign) })
}
