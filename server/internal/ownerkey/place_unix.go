//go:build unix

package ownerkey

import (
	"fmt"
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

func look(path string) (Found, error) {
	found, err := inspect(path)
	found.Writable = err == nil && unix.Access(path, unix.W_OK) == nil
	return found, err
}

func inspect(path string) (Found, error) {
	found, err := os.Lstat(path)
	if err != nil {
		return Found{}, err
	}
	details, isKnown := found.Sys().(*syscall.Stat_t)
	if !isKnown {
		return Found{}, fmt.Errorf("the owner of %s is not known", path)
	}
	return Found{Mode: found.Mode(), Owner: details.Uid}, nil
}
