//go:build unix

package install

import (
	"fmt"
	"os"
	"os/user"
	"strings"
)

const runtimeFolder = "XDG_RUNTIME_DIR"

func currentAccount() (account, error) {
	current, err := user.Current()
	if err != nil {
		return account{}, fmt.Errorf("find this account: %w", err)
	}
	return account{ID: current.Uid, Name: current.Username, Privileged: os.Geteuid() == 0}, nil
}

func serviceEnvironment(inherited []string) []string {
	for _, entry := range inherited {
		if strings.HasPrefix(entry, runtimeFolder+"=") {
			return inherited
		}
	}
	return append(inherited, fmt.Sprintf("%s=/run/user/%d", runtimeFolder, os.Getuid()))
}

func removeAtRestart(path string) error {
	return fmt.Errorf("%s cannot be removed at the next start of this system", path)
}
