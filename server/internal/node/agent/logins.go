package agent

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/printed"
)

const (
	loginTimeout      = 30 * time.Second
	loginPatience     = 3 * time.Second
	loginLifetime     = 10 * time.Minute
	loggedOutLifetime = 20 * time.Second

	notLoggedIn = "not logged in"
	loginAdvice = "installed, but not logged in. Start it once on this computer and log in"

	claudeWithSafeStatus = "2.1.317"
)

func newLogins() *answers[string] {
	return newAnswers(func(problem string, failure error) time.Duration {
		if problem != "" || failure != nil {
			return loggedOutLifetime
		}
		return loginLifetime
	})
}

func (e *Executor) loginProblem(ctx context.Context, provider provider, program, version string) string {
	ctx, cancel := within(ctx, loginPatience)
	defer cancel()
	problem, err := e.logins.get(ctx, provider.name()+" "+version+" "+program, func(ctx context.Context) (string, error) {
		return provider.loginProblem(ctx, program, version)
	})
	if err != nil {
		return ""
	}
	return problem
}

func (claude) loginProblem(ctx context.Context, program, version string) (string, error) {
	if compareVersions(version, claudeWithSafeStatus) < 0 {
		return "", nil
	}
	said, err := loginStatus(ctx, program, "auth", "status")
	var status struct {
		Method string `json:"authMethod"`
	}
	if err != nil || json.Unmarshal(said.output, &status) != nil || status.Method != "none" {
		return "", err
	}
	return loginAdvice, nil
}

func (codex) loginProblem(ctx context.Context, program, _ string) (string, error) {
	said, err := loginStatus(ctx, program, "login", "status")
	if err != nil || !strings.Contains(strings.ToLower(string(said.errors)), notLoggedIn) {
		return "", err
	}
	return loginAdvice, nil
}

type refusal struct {
	output []byte
	errors []byte
}

func loginStatus(ctx context.Context, program string, arguments ...string) (refusal, error) {
	ctx, cancel := within(ctx, loginTimeout)
	defer cancel()
	command, err := commandFor(ctx, program, arguments)
	if err != nil {
		return refusal{}, err
	}
	output, problems := &printed.Whole{Limit: probeOutput}, &printed.Ends{}
	command.Env = environment(os.Environ(), program)
	command.Stdout, command.Stderr = output, problems
	command.WaitDelay = time.Second
	err = command.Run()
	var exited *exec.ExitError
	if errors.As(err, &exited) && exited.ExitCode() == 1 {
		return refusal{output: output.Bytes(), errors: []byte(problems.String())}, nil
	}
	return refusal{}, err
}
