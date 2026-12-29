package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/processes"
	"github.com/xicko/tsynapse/server/internal/printed"
)

const (
	outputLimit = 64 << 20
	reasonLimit = 4 << 10
	pipeGrace   = 10 * time.Second

	emptyBlob       = "e69de29bb2d1d6434b8b29ae775ad8c2e48c5391"
	emptyLongerBlob = "473a0f4c3be8a93681a267e3b1e9a7dcda1185436fe141f7749120a303721813"
)

var (
	ErrNoRepository = errors.New("the folder is in no Git repository")
	ErrUnreadable   = errors.New("this version of Git cannot read the repository")

	errTooMuch = errors.New("git printed too much")
)

var harmless = []string{
	"core.fsmonitor=false",
	"core.hooksPath=/dev/null",
	"core.untrackedCache=false",
	"core.splitIndex=false",
	"core.editor=false",
	"core.pager=cat",
	"core.askPass=",
	"core.sshCommand=false",
	"credential.helper=",
	"gc.auto=0",
	"maintenance.auto=false",
	"protocol.allow=never",
	"safe.bareRepository=explicit",
	"submodule.recurse=false",
}

var calm = []string{
	"LC_ALL=C",
	"GIT_ASKPASS=",
	"GIT_ATTR_NOSYSTEM=1",
	"GIT_EDITOR=false",
	"GIT_LITERAL_PATHSPECS=1",
	"GIT_NO_LAZY_FETCH=1",
	"GIT_NO_REPLACE_OBJECTS=1",
	"GIT_OPTIONAL_LOCKS=0",
	"GIT_PAGER=cat",
	"GIT_TERMINAL_PROMPT=0",
	"SSH_ASKPASS=",
}

type Program struct {
	path           string
	environment    []string
	signInPatience time.Duration
}

func New(path string, environment []string) Program {
	return Program{path: path, environment: slices.DeleteFunc(slices.Clone(environment), isAboutGit), signInPatience: signInPatience}
}

func isAboutGit(entry string) bool {
	return strings.HasPrefix(strings.ToUpper(entry), "GIT_")
}

type call struct {
	folder    string
	leaves    bool
	variables []string
	arguments []string
	input     []byte
}

type failure struct {
	command string
	code    int
	reason  string
}

func (f *failure) Error() string {
	return fmt.Sprintf("git %s ended with %d", f.command, f.code)
}

func (f *failure) says(words string) bool {
	return strings.Contains(f.reason, words)
}

func program(ctx context.Context, path string, settings, arguments []string) *exec.Cmd {
	command := exec.CommandContext(ctx, path)
	for _, setting := range settings {
		command.Args = append(command.Args, "-c", setting)
	}
	command.Args = append(command.Args, arguments...)
	return command
}

func (p Program) read(ctx context.Context, asked call) ([]byte, error) {
	output := &limitedBuffer{limit: outputLimit}
	if err := p.run(ctx, asked, output); err != nil {
		return nil, err
	}
	return output.text.Bytes(), nil
}

func (p Program) run(ctx context.Context, asked call, output io.Writer) error {
	reason := &limitedBuffer{limit: reasonLimit, cuts: true}
	settings := harmless
	if asked.leaves {
		settings = outgoing
	}
	command := program(ctx, p.path, settings, asked.arguments)
	if asked.leaves {
		processes.EndTogether(command)
	}
	command.Dir = asked.folder
	command.Env = slices.Concat(p.environment, calm, asked.variables)
	command.Stdin = bytes.NewReader(asked.input)
	command.Stdout, command.Stderr = output, reason
	command.WaitDelay = pipeGrace
	err := printed.Ended(command.Run())
	var exited *exec.ExitError
	switch {
	case ctx.Err() != nil:
		return ctx.Err()
	case errors.Is(err, errTooMuch):
		return errTooMuch
	case errors.As(err, &exited):
		return &failure{command: asked.arguments[0], code: exited.ExitCode(), reason: reason.text.String()}
	case err != nil:
		return fmt.Errorf("run git %s: %w", asked.arguments[0], err)
	}
	return nil
}

type limitedBuffer struct {
	text  bytes.Buffer
	limit int
	cuts  bool
}

func (b *limitedBuffer) Write(received []byte) (int, error) {
	room := b.limit - b.text.Len()
	if len(received) <= room {
		return b.text.Write(received)
	}
	if !b.cuts {
		return 0, errTooMuch
	}
	b.text.Write(received[:max(room, 0)])
	return len(received), nil
}

var _ io.Writer = (*limitedBuffer)(nil)

func records(output []byte) []string {
	text := strings.TrimSuffix(string(output), "\x00")
	if text == "" {
		return nil
	}
	return strings.Split(text, "\x00")
}

func joined(records []string) []byte {
	var text strings.Builder
	for _, record := range records {
		text.WriteString(record)
		text.WriteByte(0)
	}
	return []byte(text.String())
}
