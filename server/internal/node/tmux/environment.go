package tmux

import (
	"encoding/base64"
	"errors"
	"fmt"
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

var (
	errLargeEnvironment = errors.New("the environment of the shell is too large for tmux")
	errNoEnvironment    = errors.New("the environment of the shell did not arrive")
)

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

func unpacked(read func(name string) string) ([]string, error) {
	count, err := strconv.Atoi(read(countVariable))
	if err != nil || count < 0 || count > mostParts {
		return nil, errNoEnvironment
	}
	var whole strings.Builder
	for place := range count {
		whole.WriteString(read(partVariable + strconv.Itoa(place)))
	}
	environment, err := base64.StdEncoding.DecodeString(whole.String())
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errNoEnvironment, err)
	}
	return strings.Split(string(environment), "\x00"), nil
}
