package install

import (
	"fmt"
	"os"
	"os/user"
	"path/filepath"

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

func discardProgram(path string) error {
	if err := os.Remove(path); err == nil || os.IsNotExist(err) {
		return nil
	}
	for _, left := range []string{path, filepath.Dir(path)} {
		name, err := windows.UTF16PtrFromString(left)
		if err != nil {
			return err
		}
		if err := windows.MoveFileEx(name, nil, windows.MOVEFILE_DELAY_UNTIL_REBOOT); err != nil {
			return fmt.Errorf("remove %s at the next start of Windows: %w", left, err)
		}
	}
	return nil
}
