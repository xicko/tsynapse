//go:build !windows

package idle

import (
	"fmt"
	"os/exec"
	"regexp"
	"time"
)

func ask(command *exec.Cmd, answer *regexp.Regexp, unit time.Duration) (time.Duration, error) {
	output, err := command.Output()
	if err != nil {
		return 0, fmt.Errorf("ask %s when the computer was last used: %w", command.Args[0], err)
	}
	return find(string(output), answer, unit)
}
