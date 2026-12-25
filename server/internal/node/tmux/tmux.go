package tmux

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/tools"
)

const (
	ClosesWithin = 4 * time.Second

	patience    = 8 * time.Second
	outputLimit = 4 << 20
)

var (
	ErrNotRunning = errors.New("no tmux server is running")
	ErrGone       = errors.New("the tmux session is gone")
	errTooLong    = errors.New("tmux prints too much")
)

type Server struct {
	find  func(ctx context.Context) (string, error)
	where func() []string
}

func OfTheOwner() Server {
	return Server{find: findProgram, where: func() []string {
		for _, socket := range usualSockets() {
			if details, err := os.Stat(socket); err == nil && details.Mode()&fs.ModeSocket != 0 {
				return []string{"-S", socket}
			}
		}
		return nil
	}}
}

func Named(name string) Server {
	return Server{find: findProgram, where: func() []string { return []string{"-L", name} }}
}

func findProgram(ctx context.Context) (string, error) {
	return tools.Find(ctx, "tmux")
}

func usualSockets() []string {
	account := os.Getuid()
	if account < 0 {
		return nil
	}
	var sockets []string
	for _, folder := range []string{os.Getenv("TMUX_TMPDIR"), os.Getenv("XDG_RUNTIME_DIR"), fmt.Sprintf("/run/user/%d", account), "/tmp"} {
		if filepath.IsAbs(folder) {
			sockets = append(sockets, filepath.Join(folder, "tmux-"+strconv.Itoa(account), "default"))
		}
	}
	return sockets
}

func (s Server) command(ctx context.Context, arguments ...string) (program string, all []string, err error) {
	where := s.where()
	if where == nil {
		return "", nil, ErrNotRunning
	}
	program, err = s.find(ctx)
	if err != nil {
		return "", nil, fmt.Errorf("%w: %w", ErrNotRunning, err)
	}
	return program, slices.Concat([]string{"tmux", "-u"}, where, arguments), nil
}

func (s Server) run(ctx context.Context, arguments ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	program, all, err := s.command(ctx, arguments...)
	if err != nil {
		return "", err
	}
	return ask(ctx, program, all)
}

func ask(ctx context.Context, program string, arguments []string) (string, error) {
	output := &limitedOutput{}
	asked := exec.CommandContext(ctx, program)
	asked.Args = arguments
	asked.Env = Environment(os.Environ())
	asked.Stdout = output
	asked.WaitDelay = ClosesWithin
	if err := asked.Run(); err != nil {
		var exit *exec.ExitError
		if ctx.Err() == nil && errors.As(err, &exit) && exit.Exited() {
			return "", ErrNotRunning
		}
		return "", fmt.Errorf("ask tmux: %w", err)
	}
	return output.text.String(), nil
}

func Environment(inherited []string) []string {
	return slices.DeleteFunc(slices.Clone(inherited), func(entry string) bool {
		name, _, _ := strings.Cut(entry, "=")
		return name == "TMUX" || name == "TMUX_PANE" || strings.HasPrefix(name, "TSYN_")
	})
}

type limitedOutput struct {
	text bytes.Buffer
}

func (o *limitedOutput) Write(data []byte) (int, error) {
	if o.text.Len()+len(data) > outputLimit {
		return 0, errTooLong
	}
	return o.text.Write(data)
}
