//go:build !linux && !windows

package notifications

import (
	"errors"

	"github.com/xicko/tsynapse/server/internal/config"
)

const (
	OnlyTheAppReads = false

	platform = "macos"
)

var errNotAllowed = errors.New("this system does not let a program read the notifications of other apps")

func findSource(config.Node) (source, error) {
	return nil, errNotAllowed
}
