//go:build unix

package install

import (
	"fmt"
	"os"
	"os/user"
	"slices"
	"strings"
)

const (
	runtimeFolder  = "XDG_RUNTIME_DIR"
	runtimeFolders = "/run/user"
)

func currentAccount() (account, error) {
	current, err := user.Current()
	if err != nil {
		return account{}, fmt.Errorf("find this account: %w", err)
	}
	return account{ID: current.Uid, Name: current.Username, Privileged: os.Geteuid() == 0}, nil
}

func serviceEnvironment(inherited []string) []string {
	own := fmt.Sprintf("%s=%s/%d", runtimeFolder, runtimeFolders, os.Getuid())
	for _, entry := range inherited {
		if strings.HasPrefix(entry, runtimeFolder+"=") && !strings.HasPrefix(entry, runtimeFolder+"="+runtimeFolders+"/") {
			return inherited
		}
	}
	return append(slices.Clone(inherited), own)
}

func removeAtRestart(path string) error {
	return fmt.Errorf("%s cannot be removed at the next start of this system", path)
}
