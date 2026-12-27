package github

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	host       = "github.com"
	hostForSSH = "ssh.github.com"

	needsLogin = 4
	pipeGrace  = time.Second
)

var (
	ErrSignedOut   = errors.New("nobody is signed in to the GitHub CLI")
	ErrNoAccess    = errors.New("the login of the GitHub CLI cannot see the repository")
	ErrUnreachable = errors.New("GitHub did not answer")
)

//go:embed pull_request.graphql
var branchQuestion string

var quiet = []string{
	"GH_DEBUG=",
	"GH_FORCE_TTY=",
	"GH_NO_UPDATE_NOTIFIER=1",
	"GH_PROMPT_DISABLED=1",
	"GH_TELEMETRY=false",
	"NO_COLOR=1",
}

type Program struct {
	path        string
	environment []string
}

func New(path string, environment []string) Program {
	own := slices.DeleteFunc(slices.Clone(environment), func(entry string) bool {
		return strings.HasPrefix(strings.ToUpper(entry), "TSYN_")
	})
	return Program{path: path, environment: append(own, quiet...)}
}

type Repository struct {
	Owner string
	Name  string
}

func RepositoryAt(address string) (Repository, bool) {
	at, path, _ := strings.Cut(address, "/")
	owner, name, isWhole := strings.Cut(path, "/")
	if at != host && at != hostForSSH || !isWhole || owner == "" || name == "" || strings.Contains(name, "/") {
		return Repository{}, false
	}
	return Repository{Owner: owner, Name: name}, true
}

type request struct {
	Query     string `json:"query"`
	Variables any    `json:"variables"`
}

type branchVariables struct {
	Owner  string `json:"owner"`
	Name   string `json:"name"`
	Branch string `json:"branch"`
}

func asking(ctx context.Context, path string) *exec.Cmd {
	command := exec.CommandContext(ctx, path)
	command.Args = append(command.Args, "api", "graphql", "--hostname", host, "--input", "-")
	command.Dir = filepath.Dir(path)
	return command
}

func (p Program) Look(ctx context.Context, repository Repository, branch string) (Found, error) {
	found, err := ask[repositoryNode](ctx, p, branchQuestion, branchVariables{Owner: repository.Owner, Name: repository.Name, Branch: branch})
	if err != nil {
		return Found{}, err
	}
	return found.found(), nil
}

func ask[T any](ctx context.Context, program Program, question string, variables any) (*T, error) {
	body, err := json.Marshal(request{Query: question, Variables: variables})
	if err != nil {
		return nil, fmt.Errorf("write a question for GitHub: %w", err)
	}
	var output bytes.Buffer
	command := asking(ctx, program.path)
	command.Env = program.environment
	command.Stdin = bytes.NewReader(body)
	command.Stdout = &output
	command.WaitDelay = pipeGrace
	failure := command.Run()
	var exited *exec.ExitError
	if ctx.Err() != nil || failure != nil && !errors.As(failure, &exited) {
		return nil, errors.Join(ErrUnreachable, ctx.Err(), failure)
	}
	if exited != nil && exited.ExitCode() == needsLogin {
		return nil, ErrSignedOut
	}
	return read[T](output.Bytes())
}
