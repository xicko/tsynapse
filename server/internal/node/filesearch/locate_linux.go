package filesearch

import (
	"errors"
	"os/exec"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const exitNothing = 1

func systemList() list {
	for _, name := range []string{"plocate", "locate"} {
		if program, err := exec.LookPath(name); err == nil {
			return locate(program)
		}
	}
	return list{source: nodelink.SourceLocate}
}

func locate(program string) list {
	return list{
		source:  nodelink.SourceLocate,
		program: program,
		begin: func(command *exec.Cmd, words []string) {
			command.Args = append(command.Args, "-A", "-i", "-b", "-0", "--")
			command.Args = append(command.Args, globsFor(words)...)
			command.Env = append(command.Env, "LC_ALL=C.UTF-8")
		},
		nothing: func(err error, problem string) bool {
			var ended *exec.ExitError
			return errors.As(err, &ended) && ended.ExitCode() == exitNothing && problem == ""
		},
	}
}
