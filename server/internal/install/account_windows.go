package install

import (
	"fmt"
	"os/user"

	"golang.org/x/sys/windows"
)

func currentAccount() (account, error) {
	current, err := user.Current()
	if err != nil {
		return account{}, fmt.Errorf("find this account: %w", err)
	}
	return account{ID: current.Uid, Name: current.Username, Privileged: windows.GetCurrentProcessToken().IsElevated()}, nil
}

func serviceEnvironment(inherited []string) []string {
	return inherited
}

func removeAtRestart(path string) error {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	return windows.MoveFileEx(name, nil, windows.MOVEFILE_DELAY_UNTIL_REBOOT)
}
