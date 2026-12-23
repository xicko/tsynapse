package idle

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"time"
)

const readTimeout = 5 * time.Second

func Time(ctx context.Context) (time.Duration, error) {
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	return read(ctx)
}

func ask(command *exec.Cmd, answer *regexp.Regexp, unit time.Duration) (time.Duration, error) {
	output, err := command.Output()
	if err != nil {
		return 0, fmt.Errorf("ask %s when the computer was last used: %w", command.Args[0], err)
	}
	return find(string(output), answer, unit)
}

func find(output string, answer *regexp.Regexp, unit time.Duration) (time.Duration, error) {
	found := answer.FindStringSubmatch(output)
	if found == nil {
		return 0, fmt.Errorf("the system does not say when the computer was last used")
	}
	count, err := strconv.ParseInt(found[1], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("read when the computer was last used: %w", err)
	}
	return time.Duration(count) * unit, nil
}
