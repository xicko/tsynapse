package agent

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"regexp"
	"sync"
	"time"
)

const (
	versionTimeout  = 5 * time.Second
	versionLifetime = time.Minute
	failureLifetime = 5 * time.Second
)

var (
	versionPattern = regexp.MustCompile(`\d+\.\d+\.\d+[0-9A-Za-z.+-]*`)
	errNoVersion   = errors.New("the program did not tell its version")
)

type versions struct {
	mutex  sync.Mutex
	checks map[string]*versionCheck
}

type versionCheck struct {
	done    chan struct{}
	started time.Time
	version string
	failure error
}

func newVersions() *versions {
	return &versions{checks: map[string]*versionCheck{}}
}

func (v *versions) of(ctx context.Context, program string) (string, error) {
	check := v.check(ctx, program)
	select {
	case <-check.done:
		return check.version, check.failure
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func (v *versions) check(ctx context.Context, program string) *versionCheck {
	v.mutex.Lock()
	defer v.mutex.Unlock()
	if latest := v.checks[program]; latest != nil && latest.isCurrent() {
		return latest
	}
	check := &versionCheck{done: make(chan struct{}), started: time.Now()}
	v.checks[program] = check
	go func() {
		defer close(check.done)
		check.version, check.failure = programVersion(context.WithoutCancel(ctx), program)
	}()
	return check
}

func (c *versionCheck) isCurrent() bool {
	age := time.Since(c.started)
	select {
	case <-c.done:
		return age < failureLifetime || (c.failure == nil && age < versionLifetime)
	default:
		return true
	}
}

func programVersion(ctx context.Context, program string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, versionTimeout)
	defer cancel()
	command := exec.CommandContext(ctx, program, "--version")
	command.Env = environment(os.Environ(), program)
	command.WaitDelay = time.Second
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
