package agent

import (
	"context"
	"errors"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	versionPatience = 5 * time.Second
	versionLifetime = time.Minute
	failureLifetime = 5 * time.Second
)

var (
	versionPattern = regexp.MustCompile(`\d+\.\d+\.\d+[0-9A-Za-z.+-]*`)
	errNoVersion   = errors.New("the program did not tell its version")
)

type versions struct{ *answers[string] }

func newVersions() versions {
	return versions{newAnswers(func(_ string, failure error) time.Duration {
		if failure != nil {
			return failureLifetime
		}
		return versionLifetime
	})}
}

func (v versions) of(ctx context.Context, program string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, versionPatience)
	defer cancel()
	return v.whenTold(ctx, program)
}

func (v versions) whenTold(ctx context.Context, program string) (string, error) {
	return v.get(ctx, program, func(ctx context.Context) (string, error) { return programVersion(ctx, program) })
}

func programVersion(ctx context.Context, program string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	command, err := commandFor(ctx, program, []string{"--version"})
	if err != nil {
		return "", err
	}
	command.Env = environment(os.Environ(), program)
	command.WaitDelay = outputGrace
	output, err := command.Output()
	if err != nil {
		return "", errNoVersion
	}
	version := versionPattern.FindString(string(output))
	if version == "" {
		return "", errNoVersion
	}
	return version, nil
}

func compareVersions(left, right string) int {
	return slices.Compare(versionParts(left), versionParts(right))
}

func versionParts(version string) []int {
	version, _, _ = strings.Cut(version, "+")
	version, _, isEarly := strings.Cut(version, "-")
	var parts []int
	for part := range strings.SplitSeq(version, ".") {
		number, err := strconv.Atoi(part)
		if err != nil {
			return parts
		}
		parts = append(parts, number)
	}
	if isEarly {
		return append(parts, 0)
	}
	return append(parts, 1)
}
