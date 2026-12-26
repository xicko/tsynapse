package tmux

import (
	"encoding/base64"
	"errors"
	"slices"
	"strconv"
	"strings"
)

const (
	countVariable = "TSYN_SHELL_PARTS"
	partVariable  = "TSYN_SHELL_PART_"
	partSize      = 8000
	mostParts     = 64

	LauncherCommand = "terminal-shell"
)

var errLargeEnvironment = errors.New("the environment of the shell is too large for tmux")

func packed(environment []string) (names, values []string, err error) {
	whole := base64.StdEncoding.EncodeToString([]byte(strings.Join(environment, "\x00")))
	parts := slices.Collect(slices.Chunk([]byte(whole), partSize))
	if len(parts) > mostParts {
		return nil, nil, errLargeEnvironment
	}
	names = []string{countVariable}
	values = []string{countVariable + "=" + strconv.Itoa(len(parts))}
	for place, part := range parts {
		name := partVariable + strconv.Itoa(place)
		names = append(names, name)
		values = append(values, name+"="+string(part))
	}
	return names, values, nil
}
