//go:build darwin || linux

package ownerkey

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/user"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/xicko/tsynapse/server/internal/printed"
)

const (
	shell          = "/bin/sh"
	sudo           = "/usr/bin/sudo"
	kernelName     = "/proc/sys/kernel/osrelease"
	kernelOfWSL    = "microsoft"
	testsWriting   = `test -w "$1"`
	askingTime     = 10 * time.Second
	endingTime     = time.Second
	plainFolders   = "PATH=/usr/bin:/bin:/usr/sbin:/sbin"
	throughSudo    = "sudo asks this user for no password, at least for some commands"
	throughWindows = "in WSL every program becomes root with \"wsl.exe -u root\""
	throughGroup   = "this user is in the group %s, whose members can become root without a password"
)

var (
	groupsLikeRoot    = []string{"disk", "docker", "incus-admin", "lxd"}
	signsOfNoPassword = []string{"NOPASSWD:", "!authenticate", "exempt_group"}
)

func (a Account) See(path string) (Found, error) {
	found, err := inspect(path)
	if err != nil {
		return Found{}, err
	}
	found.Writable, err = a.mayWrite(path)
	return found, err
}

func (a Account) WaysToRoot() ([]string, error) {
	var ways []string
	groups, err := a.groupNames()
	if err != nil {
		return nil, err
	}
	for _, group := range groups {
		if slices.Contains(groupsLikeRoot, group) {
			ways = append(ways, fmt.Sprintf(throughGroup, group))
		}
	}
	isFree, err := a.isSudoFree()
	if err != nil {
		return nil, err
	}
	if isFree {
		ways = append(ways, throughSudo)
	}
	if kernel, err := os.ReadFile(kernelName); err == nil && strings.Contains(strings.ToLower(string(kernel)), kernelOfWSL) {
		ways = append(ways, throughWindows)
	}
	return ways, nil
}

func (a Account) isSudoFree() (bool, error) {
	if _, err := os.Stat(sudo); errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), askingTime)
	defer cancel()
	return a.isFreeBy(ctx, sudo)
}

func (a Account) isFreeBy(ctx context.Context, program string) (bool, error) {
	list := exec.CommandContext(ctx, program)
	list.Args = append(list.Args, "-n", "-l", "-U", a.user.Username)
	list.Env, list.WaitDelay = []string{plainFolders, "LC_ALL=C"}, endingTime
	rights, err := printed.Answer(list)
	if err != nil && !saidNo(err) {
		return false, fmt.Errorf("ask sudo about %s: %w", a.user.Username, err)
	}
	return asksForNoPassword(string(rights)), nil
}

func saidNo(err error) bool {
	var ended *exec.ExitError
	return errors.As(err, &ended) && ended.Exited()
}

func (a Account) groupNames() ([]string, error) {
	ids, err := a.user.GroupIds()
	if err != nil {
		return nil, fmt.Errorf("find the groups of %s: %w", a.user.Username, err)
	}
	var names []string
	for _, id := range ids {
		if group, err := user.LookupGroupId(id); err == nil {
			names = append(names, group.Name)
		}
	}
	return names, nil
}

func (a Account) mayWrite(path string) (bool, error) {
	credential, err := a.credential()
	if err != nil {
		return false, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), askingTime)
	defer cancel()
	command := exec.CommandContext(ctx, shell)
	command.Args = append(command.Args, "-c", testsWriting, "sh", path)
	command.Env, command.Dir = []string{plainFolders}, "/"
	command.SysProcAttr = &syscall.SysProcAttr{Credential: credential}
	err = command.Run()
	if saidNo(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("find out what %s may write: %w", a.user.Username, err)
	}
	return true, nil
}

func (a Account) credential() (*syscall.Credential, error) {
	uid, uidErr := strconv.ParseUint(a.user.Uid, 10, 32)
	gid, gidErr := strconv.ParseUint(a.user.Gid, 10, 32)
	ids, idsErr := a.user.GroupIds()
	if err := errors.Join(uidErr, gidErr, idsErr); err != nil {
		return nil, fmt.Errorf("find the rights of %s: %w", a.user.Username, err)
	}
	credential := &syscall.Credential{Uid: uint32(uid), Gid: uint32(gid), NoSetGroups: os.Geteuid() != 0}
	for _, id := range ids {
		group, err := strconv.ParseUint(id, 10, 32)
		if err != nil {
			return nil, fmt.Errorf("find the groups of %s: %w", a.user.Username, err)
		}
		credential.Groups = append(credential.Groups, uint32(group))
	}
	return credential, nil
}

func asksForNoPassword(rights string) bool {
	return slices.ContainsFunc(signsOfNoPassword, func(sign string) bool { return strings.Contains(rights, sign) })
}
